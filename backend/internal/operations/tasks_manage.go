package operations

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"geotemu/backend/internal/platform"
)

// registerTaskManagement memasang rute ubah dan batalkan tugas milik koordinator.
// Dipanggil dari Routes setelah coord.POST("/tasks", ...):
//
//	PATCH /coordinator/tasks/:id         ubah sebagian (judul, deskripsi, jumlah,
//	                                     tujuan, catatan rute, garis rute)
//	POST  /coordinator/tasks/:id/cancel  batalkan tugas dan lepas relawannya
//
// posko selalu berasal dari token. Tugas milik posko lain dianggap tidak ada (404).
func (h *Handler) registerTaskManagement(coord *gin.RouterGroup) {
	coord.PATCH("/tasks/:id", h.updateTask)
	coord.POST("/tasks/:id/cancel", h.cancelTask)
}

var errTaskNotEditable = errors.New("task is already done or cancelled")

// neededBelowAssignedError dikembalikan bila needed_count baru lebih kecil
// dari jumlah relawan yang masih terikat ke tugas.
type neededBelowAssignedError struct{ assigned int64 }

func (e *neededBelowAssignedError) Error() string {
	return fmt.Sprintf("needed_count below %d assigned volunteers", e.assigned)
}

// taskPatchRequest adalah perubahan parsial. Aturan "tidak dikirim / null":
//   - title, description, needed_count, route_note: tidak dikirim atau null = tidak diubah.
//   - route_note "" mengosongkan catatan rute.
//   - dest_lat + dest_lng: harus dikirim bersamaan; keduanya null = hapus tujuan.
//   - route_geometry: tidak dikirim = tidak diubah; null = hapus garis rute.
//
// Status, incident_id, posko_id, dan daftar relawan sengaja tidak bisa diubah
// lewat sini; DecodeJSON menolak field yang tidak dikenal.
type taskPatchRequest struct {
	Title         *string         `json:"title"`
	Description   *string         `json:"description"`
	NeededCount   *int            `json:"needed_count"`
	DestLat       json.RawMessage `json:"dest_lat"`
	DestLng       json.RawMessage `json:"dest_lng"`
	RouteNote     *string         `json:"route_note"`
	RouteGeometry json.RawMessage `json:"route_geometry"`
}

// taskPatch adalah hasil validasi: potongan SET dan argumennya, siap dieksekusi.
type taskPatch struct {
	sets        []string
	args        []any
	neededCount *int
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

// buildTaskPatch memvalidasi permintaan tanpa menyentuh database.
// Mengembalikan pesan galat (untuk 400) atau patch yang valid.
func buildTaskPatch(req taskPatchRequest) (*taskPatch, string) {
	p := &taskPatch{}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" || utf8.RuneCountInString(title) > 200 {
			return nil, "Judul tugas wajib diisi dan maksimal 200 karakter."
		}
		p.sets, p.args = append(p.sets, "title = ?"), append(p.args, title)
	}
	if req.Description != nil {
		p.sets, p.args = append(p.sets, "description = ?"), append(p.args, strings.TrimSpace(*req.Description))
	}
	if req.NeededCount != nil {
		if *req.NeededCount < 1 || *req.NeededCount > 500 {
			return nil, "Jumlah relawan harus antara 1 dan 500."
		}
		n := *req.NeededCount
		p.neededCount = &n
		p.sets, p.args = append(p.sets, "needed_count = ?"), append(p.args, n)
	}
	if req.RouteNote != nil {
		p.sets, p.args = append(p.sets, "route_note = ?"), append(p.args, strings.TrimSpace(*req.RouteNote))
	}

	// Tujuan: lintang dan bujur selalu berpasangan.
	if (len(req.DestLat) > 0) != (len(req.DestLng) > 0) {
		return nil, "dest_lat dan dest_lng harus dikirim bersamaan."
	}
	if len(req.DestLat) > 0 {
		latNull, lngNull := isJSONNull(req.DestLat), isJSONNull(req.DestLng)
		switch {
		case latNull && lngNull:
			p.sets = append(p.sets, "dest_lat = NULL", "dest_lng = NULL")
		case latNull != lngNull:
			return nil, "dest_lat dan dest_lng harus sama-sama berisi angka atau sama-sama null."
		default:
			var lat, lng float64
			if json.Unmarshal(req.DestLat, &lat) != nil || json.Unmarshal(req.DestLng, &lng) != nil || !validLatLng(lat, lng) {
				return nil, "Koordinat tujuan tidak valid."
			}
			p.sets, p.args = append(p.sets, "dest_lat = ?", "dest_lng = ?"), append(p.args, lat, lng)
		}
	}

	if len(req.RouteGeometry) > 0 {
		if isJSONNull(req.RouteGeometry) {
			p.sets = append(p.sets, "route_geometry = NULL")
		} else if !validLine(req.RouteGeometry) {
			return nil, "Geometri rute harus berupa GeoJSON LineString yang valid."
		} else {
			p.sets, p.args = append(p.sets, "route_geometry = ?::jsonb"), append(p.args, string(req.RouteGeometry))
		}
	}

	if len(p.sets) == 0 {
		return nil, "Tidak ada field yang diubah."
	}
	return p, ""
}

func (h *Handler) updateTask(c *gin.Context) {
	claims, id, ok := coordinatorTarget(c)
	if !ok {
		return
	}
	var req taskPatchRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	patch, msg := buildTaskPatch(req)
	if msg != "" {
		platform.BadRequest(c, msg)
		return
	}

	var out taskDTO
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		// Kunci barisnya supaya perubahan dan pembaruan status dari relawan
		// tidak saling menimpa.
		var cur struct{ Status string }
		res := tx.Raw(`SELECT status FROM tasks WHERE id = ? AND posko_id = ? FOR UPDATE`, id, claims.PoskoID).Scan(&cur)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if cur.Status != "open" && cur.Status != "in_progress" {
			return errTaskNotEditable
		}

		if patch.neededCount != nil {
			var assigned int64
			if err := tx.Raw(`
				SELECT count(*) FROM task_assignments
				WHERE task_id = ? AND status IN ('invited', 'accepted', 'in_progress', 'done')
			`, id).Scan(&assigned).Error; err != nil {
				return err
			}
			if int64(*patch.neededCount) < assigned {
				return &neededBelowAssignedError{assigned: assigned}
			}
		}

		args := append(append([]any{}, patch.args...), id, claims.PoskoID)
		if err := tx.Exec(
			`UPDATE tasks SET `+strings.Join(patch.sets, ", ")+`, updated_at = now() WHERE id = ? AND posko_id = ?`,
			args...,
		).Error; err != nil {
			return err
		}

		return tx.Raw(`
			SELECT t.id, t.incident_id, t.title, t.description, t.needed_count,
				t.dest_lat, t.dest_lng, t.route_note, t.route_geometry, t.status,
				t.created_at, count(a.id)::int AS assigned_count
			FROM tasks t LEFT JOIN task_assignments a ON a.task_id = t.id
			WHERE t.id = ? AND t.posko_id = ? GROUP BY t.id
		`, id, claims.PoskoID).Scan(&out).Error
	})

	var below *neededBelowAssignedError
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		platform.NotFound(c, "Tugas tidak ditemukan.")
	case errors.Is(err, errTaskNotEditable):
		platform.Conflict(c, "Tugas yang sudah selesai atau dibatalkan tidak dapat diubah.")
	case errors.As(err, &below):
		platform.BadRequest(c, fmt.Sprintf("Jumlah relawan dibutuhkan tidak boleh kurang dari relawan yang sudah ditugaskan (%d).", below.assigned))
	case err != nil:
		log.Printf("operations update task: %v", err)
		platform.Internal(c)
	default:
		platform.OK(c, http.StatusOK, out)
	}
}

func (h *Handler) cancelTask(c *gin.Context) {
	claims, id, ok := coordinatorTarget(c)
	if !ok {
		return
	}

	var released int64
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE tasks SET status = 'cancelled', updated_at = now()
			WHERE id = ? AND posko_id = ? AND status IN ('open', 'in_progress')
		`, id, claims.PoskoID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			// Bedakan "tidak ada / milik posko lain" dari "sudah selesai / dibatalkan".
			var exists int64
			if err := tx.Raw(`SELECT count(*) FROM tasks WHERE id = ? AND posko_id = ?`, id, claims.PoskoID).Scan(&exists).Error; err != nil {
				return err
			}
			if exists == 0 {
				return gorm.ErrRecordNotFound
			}
			return errTaskNotEditable
		}

		// Sama seperti menutup incident: relawan yang masih terikat dilepas.
		// Yang sudah selesai (done) atau menolak (declined) dibiarkan sebagai riwayat.
		rel := tx.Exec(`
			UPDATE task_assignments SET status = 'released', updated_at = now()
			WHERE task_id = ? AND status IN ('invited', 'accepted', 'in_progress')
		`, id)
		released = rel.RowsAffected
		return rel.Error
	})

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		platform.NotFound(c, "Tugas tidak ditemukan.")
	case errors.Is(err, errTaskNotEditable):
		platform.Conflict(c, "Tugas sudah selesai atau sudah dibatalkan.")
	case err != nil:
		log.Printf("operations cancel task: %v", err)
		platform.Internal(c)
	default:
		platform.OK(c, http.StatusOK, gin.H{"cancelled": true, "released_assignments": released})
	}
}

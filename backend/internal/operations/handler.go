package operations

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"geotemu/backend/internal/platform"
)

const defaultMaxPhotoBytes = 2 << 20

var errSelectedVolunteerInvalid = errors.New("selected volunteers are not verified members of coordinator posko")
var errInvalidTaskTransition = errors.New("invalid task assignment status transition")

type MagmaSnapshots interface {
	IncidentSnapshot(areaSlug, ref string) (json.RawMessage, time.Time, bool)
}

type Handler struct {
	db            *gorm.DB
	uploadDir     string
	maxPhotoBytes int64
	magma         MagmaSnapshots
}

func NewHandler(db *gorm.DB, uploadDir string, maxPhotoBytes int64) *Handler {
	if maxPhotoBytes <= 0 {
		maxPhotoBytes = defaultMaxPhotoBytes
	}
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	return &Handler{db: db, uploadDir: uploadDir, maxPhotoBytes: maxPhotoBytes}
}

func (h *Handler) WithMagma(src MagmaSnapshots) *Handler {
	h.magma = src
	return h
}

func (h *Handler) Routes(api *gin.RouterGroup, tokens *platform.TokenManager) {
	api.GET("/road-reports", h.listPublicRoadReports)

	coord := api.Group("/coordinator", privateNoStore(), platform.Auth(tokens), platform.RequireRole(platform.RoleCoordinator))
	coord.GET("/incidents", h.listIncidents)
	coord.POST("/incidents", h.createIncident)
	coord.POST("/incidents/:id/close", h.closeIncident)
	coord.GET("/tasks", h.listCoordinatorTasks)
	coord.POST("/tasks", h.createTask)
	h.registerTaskManagement(coord)
	coord.GET("/road-reports", h.listCoordinatorRoadReports)
	coord.POST("/road-reports/:id/verify", h.verifyRoadReport)
	coord.POST("/road-reports/:id/reject", h.rejectRoadReport)
	coord.PATCH("/road-reports/:id/repair-status", h.updateRoadRepairStatus)
	coord.GET("/road-reports/:id/photo", h.roadReportPhoto)

	volunteer := api.Group("/volunteer", privateNoStore(), platform.Auth(tokens), platform.RequireRole(platform.RoleVolunteer))
	volunteer.GET("/tasks", h.listVolunteerTasks)
	volunteer.GET("/access-routes", h.listVolunteerAccessRoutes)
	volunteer.PATCH("/tasks/:id", h.updateVolunteerTask)
	volunteer.POST("/road-reports", h.createRoadReport)
}

type incidentDTO struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Kind      string     `json:"kind"`
	Notes     string     `json:"notes"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	ClosedAt  *time.Time `json:"closed_at,omitempty"`
}

type incidentRequest struct {
	Title              string          `json:"title"`
	Kind               string          `json:"kind"`
	Notes              string          `json:"notes"`
	MagmaEventRef      string          `json:"magma_event_ref"`
	MagmaEventSnapshot json.RawMessage `json:"magma_event_snapshot"` // deprecated, diabaikan
	MagmaFetchedAt     *time.Time      `json:"magma_fetched_at"`     // deprecated, diabaikan
}

func (h *Handler) listIncidents(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	rows := make([]incidentDTO, 0)
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT id, title, kind, notes, status, created_at, closed_at
		FROM incidents WHERE posko_id = ? ORDER BY created_at DESC
	`, claims.PoskoID).Scan(&rows).Error; err != nil {
		log.Printf("operations list incidents: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, rows)
}

func (h *Handler) createIncident(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	var req incidentRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	req.Title, req.Kind = strings.TrimSpace(req.Title), strings.TrimSpace(req.Kind)
	req.Notes = strings.TrimSpace(req.Notes)
	if req.Title == "" || len(req.Title) > 150 || req.Kind == "" || len(req.Kind) > 30 {
		platform.BadRequest(c, "Judul dan jenis incident wajib diisi dengan panjang yang valid.")
		return
	}
	var areaSlug string
	if h.magma != nil && strings.TrimSpace(req.MagmaEventRef) != "" {
		if err := h.db.WithContext(c.Request.Context()).Raw(`
			SELECT a.slug FROM poskos p JOIN areas a ON a.id = p.area_id WHERE p.id = ?
		`, claims.PoskoID).Scan(&areaSlug).Error; err != nil {
			log.Printf("operations lookup posko area: %v", err)
		}
	}
	magmaRef, magmaSnapshot, magmaFetchedAt := resolveIncidentMagma(h.magma, areaSlug, req.MagmaEventRef)
	var row incidentDTO
	err := h.db.WithContext(c.Request.Context()).Raw(`
		INSERT INTO incidents (posko_id, title, kind, notes, magma_event_ref,
			magma_event_snapshot, magma_fetched_at, status, created_by)
		VALUES (?, ?, ?, ?, NULLIF(?, ''), NULLIF(?::jsonb, 'null'::jsonb), ?, 'open', ?)
		RETURNING id, title, kind, notes, status, created_at, closed_at
	`, claims.PoskoID, req.Title, req.Kind, req.Notes, magmaRef,
		jsonOrNull(magmaSnapshot), magmaFetchedAt, claims.UserID).Scan(&row).Error
	if err != nil {
		log.Printf("operations create incident: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusCreated, row)
}

func resolveIncidentMagma(src MagmaSnapshots, areaSlug, clientRef string) (string, json.RawMessage, *time.Time) {
	ref := strings.TrimSpace(clientRef)
	if src == nil || areaSlug == "" || ref == "" {
		return "", nil, nil
	}
	snap, at, ok := src.IncidentSnapshot(areaSlug, ref)
	if !ok || len(snap) == 0 || at.IsZero() {
		return "", nil, nil
	}
	t := at.UTC()
	return ref, snap, &t
}

func (h *Handler) closeIncident(c *gin.Context) {
	claims, id, ok := coordinatorTarget(c)
	if !ok {
		return
	}
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(`
			UPDATE incidents SET status = 'closed', closed_at = now()
			WHERE id = ? AND posko_id = ? AND status = 'open'
		`, id, claims.PoskoID)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Exec(`
			UPDATE tasks SET status = 'cancelled', updated_at = now()
			WHERE incident_id = ? AND posko_id = ? AND status IN ('open', 'in_progress')
		`, id, claims.PoskoID).Error; err != nil {
			return err
		}
		return tx.Exec(`
			UPDATE task_assignments SET status = 'released', updated_at = now()
			WHERE status IN ('invited', 'accepted', 'in_progress')
			AND task_id IN (SELECT id FROM tasks WHERE incident_id = ? AND posko_id = ?)
		`, id, claims.PoskoID).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		platform.NotFound(c, "Incident tidak ditemukan atau sudah ditutup.")
		return
	}
	if err != nil {
		log.Printf("operations close incident: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, gin.H{"closed": true})
}

type taskDTO struct {
	ID               int64           `json:"id"`
	IncidentID       *int64          `json:"incident_id,omitempty"`
	Title            string          `json:"title"`
	Description      string          `json:"description"`
	NeededCount      int             `json:"needed_count"`
	DestLat          *float64        `json:"dest_lat,omitempty"`
	DestLng          *float64        `json:"dest_lng,omitempty"`
	RouteNote        string          `json:"route_note"`
	RouteGeometry    json.RawMessage `json:"route_geometry,omitempty"`
	Status           string          `json:"status"`
	AssignmentStatus string          `json:"assignment_status,omitempty"`
	AssignedCount    int             `json:"assigned_count,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
}

type taskRequest struct {
	IncidentID    *int64          `json:"incident_id"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	NeededCount   int             `json:"needed_count"`
	VolunteerIDs  []int64         `json:"volunteer_ids"`
	DestLat       *float64        `json:"dest_lat"`
	DestLng       *float64        `json:"dest_lng"`
	RouteNote     string          `json:"route_note"`
	RouteGeometry json.RawMessage `json:"route_geometry"`
}

func (h *Handler) listCoordinatorTasks(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	rows := make([]taskDTO, 0)
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT t.id, t.incident_id, t.title, t.description, t.needed_count,
			t.dest_lat, t.dest_lng, t.route_note, t.route_geometry, t.status,
			t.created_at, count(a.id)::int AS assigned_count
		FROM tasks t LEFT JOIN task_assignments a ON a.task_id = t.id
		WHERE t.posko_id = ? GROUP BY t.id ORDER BY t.created_at DESC
	`, claims.PoskoID).Scan(&rows).Error; err != nil {
		log.Printf("operations list coordinator tasks: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, rows)
}

func (h *Handler) createTask(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	var req taskRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description, req.RouteNote = strings.TrimSpace(req.Description), strings.TrimSpace(req.RouteNote)
	if req.Title == "" || len(req.Title) > 200 || req.NeededCount < 1 || req.NeededCount > 500 {
		platform.BadRequest(c, "Judul tugas dan jumlah relawan harus valid.")
		return
	}
	if len(req.VolunteerIDs) > req.NeededCount {
		platform.BadRequest(c, "Jumlah relawan yang dipilih melebihi kebutuhan tugas.")
		return
	}
	seenVolunteers := make(map[int64]struct{}, len(req.VolunteerIDs))
	for _, volunteerID := range req.VolunteerIDs {
		if volunteerID <= 0 {
			platform.BadRequest(c, "ID relawan tidak valid.")
			return
		}
		if _, exists := seenVolunteers[volunteerID]; exists {
			platform.BadRequest(c, "Relawan yang sama tidak boleh dipilih lebih dari sekali.")
			return
		}
		seenVolunteers[volunteerID] = struct{}{}
	}
	if (req.DestLat == nil) != (req.DestLng == nil) ||
		(req.DestLat != nil && (!validLatLng(*req.DestLat, *req.DestLng))) {
		platform.BadRequest(c, "Koordinat tujuan tidak valid.")
		return
	}
	if len(req.RouteGeometry) > 0 && !validLine(req.RouteGeometry) {
		platform.BadRequest(c, "Geometri rute harus berupa GeoJSON LineString yang valid.")
		return
	}
	if req.IncidentID != nil {
		var count int64
		if err := h.db.WithContext(c.Request.Context()).Raw(`
			SELECT count(*) FROM incidents WHERE id = ? AND posko_id = ? AND status = 'open'
		`, *req.IncidentID, claims.PoskoID).Scan(&count).Error; err != nil {
			log.Printf("operations check task incident: %v", err)
			platform.Internal(c)
			return
		}
		if count == 0 {
			platform.BadRequest(c, "Incident tidak aktif atau bukan milik posko ini.")
			return
		}
	}

	var row taskDTO
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			INSERT INTO tasks (posko_id, incident_id, title, description, needed_count,
				dest_lat, dest_lng, route_note, route_geometry, created_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?::jsonb, 'null'::jsonb), ?)
			RETURNING id, incident_id, title, description, needed_count, dest_lat,
				dest_lng, route_note, route_geometry, status, created_at
		`, claims.PoskoID, req.IncidentID, req.Title, req.Description, req.NeededCount,
			req.DestLat, req.DestLng, req.RouteNote, jsonOrNull(req.RouteGeometry), claims.UserID).Scan(&row).Error; err != nil {
			return err
		}
		if len(req.VolunteerIDs) == 0 {
			return nil
		}
		var verifiedCount int64
		if err := tx.Table("users").
			Where("id IN ? AND posko_id = ? AND role = 'volunteer' AND status = 'verified'", req.VolunteerIDs, claims.PoskoID).
			Count(&verifiedCount).Error; err != nil {
			return err
		}
		if verifiedCount != int64(len(req.VolunteerIDs)) {
			return errSelectedVolunteerInvalid
		}
		for _, volunteerID := range req.VolunteerIDs {
			if err := tx.Exec(`
				INSERT INTO task_assignments (task_id, volunteer_id)
				VALUES (?, ?) ON CONFLICT (task_id, volunteer_id) DO NOTHING
			`, row.ID, volunteerID).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, errSelectedVolunteerInvalid) {
		platform.BadRequest(c, "Semua relawan terpilih harus terverifikasi dan berasal dari posko ini.")
		return
	}
	if err != nil {
		log.Printf("operations create task: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusCreated, row)
}

func (h *Handler) listVolunteerTasks(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	rows := make([]taskDTO, 0)
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT t.id, t.incident_id, t.title, t.description, t.needed_count,
			t.dest_lat, t.dest_lng, t.route_note, t.route_geometry, t.status,
			a.status AS assignment_status, t.created_at
		FROM task_assignments a JOIN tasks t ON t.id = a.task_id
		WHERE a.volunteer_id = ? AND a.status <> 'released'
		ORDER BY t.created_at DESC
	`, claims.UserID).Scan(&rows).Error; err != nil {
		log.Printf("operations list volunteer tasks: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, rows)
}

type volunteerAccessRouteDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func (h *Handler) listVolunteerAccessRoutes(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	rows := make([]volunteerAccessRouteDTO, 0)
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT id, name, kind
		FROM access_routes
		WHERE posko_id = ?
		ORDER BY id
	`, claims.PoskoID).Scan(&rows).Error; err != nil {
		log.Printf("operations list volunteer access routes: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, rows)
}

type taskUpdateRequest struct {
	Status string `json:"status"`
	Notes  string `json:"notes"`
}

func (h *Handler) updateVolunteerTask(c *gin.Context) {
	claims, id, ok := volunteerTarget(c)
	if !ok {
		return
	}
	var req taskUpdateRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	switch req.Status {
	case "accepted", "in_progress", "done", "declined":
	default:
		platform.BadRequest(c, "Status tugas tidak valid.")
		return
	}
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var currentStatus string
		current := tx.Raw(`
			SELECT status FROM task_assignments WHERE task_id = ? AND volunteer_id = ?
		`, id, claims.UserID).Scan(&currentStatus)
		if current.Error != nil {
			return current.Error
		}
		if current.RowsAffected == 0 || currentStatus == "released" {
			return gorm.ErrRecordNotFound
		}
		if !validTaskTransition(currentStatus, req.Status) {
			return errInvalidTaskTransition
		}
		result := tx.Exec(`
			UPDATE task_assignments SET status = ?, updated_at = now()
			WHERE task_id = ? AND volunteer_id = ? AND status = ?
		`, req.Status, id, claims.UserID, currentStatus)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if req.Status == "done" || req.Status == "declined" {
			resultStatus := "completed"
			if req.Status == "declined" {
				resultStatus = "failed"
			}
			if err := tx.Exec(`
				INSERT INTO task_reports (assignment_id, result_status, notes)
				SELECT id, ?, NULLIF(?, '') FROM task_assignments
				WHERE task_id = ? AND volunteer_id = ?
				ON CONFLICT (assignment_id) DO UPDATE SET
					result_status = EXCLUDED.result_status, notes = EXCLUDED.notes, created_at = now()
			`, resultStatus, strings.TrimSpace(req.Notes), id, claims.UserID).Error; err != nil {
				return err
			}
		}
		return tx.Exec(`
			UPDATE tasks SET status = CASE
				WHEN EXISTS (SELECT 1 FROM task_assignments WHERE task_id = ? AND status = 'in_progress') THEN 'in_progress'
				WHEN NOT EXISTS (SELECT 1 FROM task_assignments WHERE task_id = ? AND status NOT IN ('done', 'declined', 'released')) THEN 'done'
				ELSE status END,
				updated_at = now()
			WHERE id = ?
		`, id, id, id).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		platform.NotFound(c, "Tugas tidak ditemukan atau sudah dilepas.")
		return
	}
	if errors.Is(err, errInvalidTaskTransition) {
		platform.Conflict(c, "Perubahan status tugas tidak sesuai urutan alur.")
		return
	}
	if err != nil {
		log.Printf("operations update volunteer task: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, gin.H{"updated": true})
}

type roadReportDTO struct {
	ID                int64     `json:"id"`
	LocationName      string    `json:"location_name"`
	Lat               float64   `json:"lat"`
	Lng               float64   `json:"lng"`
	Severity          string    `json:"severity"`
	Description       string    `json:"description"`
	Status            string    `json:"status"`
	RepairStatus      string    `json:"repair_status"`
	ReporterName      string    `json:"reporter_name,omitempty"`
	ReporterLat       *float64  `json:"reporter_lat,omitempty"`
	ReporterLng       *float64  `json:"reporter_lng,omitempty"`
	ReporterAccuracyM *float64  `json:"reporter_accuracy_m,omitempty"`
	PhotoAvailable    bool      `json:"photo_available"`
	CreatedAt         time.Time `json:"created_at"`
	StatusUpdatedAt   time.Time `json:"status_updated_at"`
}

func (h *Handler) listPublicRoadReports(c *gin.Context) {
	area := c.Query("area")
	if !validArea(area) {
		platform.BadRequest(c, "Parameter area tidak valid.")
		return
	}
	rows := make([]roadReportDTO, 0)
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT r.id, r.location_name, r.lat, r.lng, r.severity, r.description,
			r.status, r.repair_status, r.photo_path IS NOT NULL AS photo_available,
			r.created_at, r.status_updated_at
		FROM road_reports r JOIN poskos p ON p.id = r.posko_id
		JOIN areas a ON a.id = p.area_id
		WHERE a.slug = ? AND r.status = 'verified'
		ORDER BY r.status_updated_at DESC
	`, area).Scan(&rows).Error; err != nil {
		log.Printf("operations list public road reports: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, rows)
}

func (h *Handler) listCoordinatorRoadReports(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	status := c.DefaultQuery("status", "pending")
	if status != "pending" && status != "verified" && status != "rejected" && status != "all" {
		platform.BadRequest(c, "Parameter status tidak valid.")
		return
	}
	rows := make([]roadReportDTO, 0)
	query := `
		SELECT r.id, r.location_name, r.lat, r.lng, r.severity, r.description,
			r.status, r.repair_status, u.name AS reporter_name,
			r.reporter_lat, r.reporter_lng, r.reporter_accuracy_m,
			r.photo_path IS NOT NULL AS photo_available, r.created_at, r.status_updated_at
		FROM road_reports r JOIN users u ON u.id = r.reporter_id
		WHERE r.posko_id = ? AND (? = 'all' OR r.status = ?)
		ORDER BY r.created_at DESC
	`
	if err := h.db.WithContext(c.Request.Context()).Raw(query, claims.PoskoID, status, status).Scan(&rows).Error; err != nil {
		log.Printf("operations list coordinator road reports: %v", err)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusOK, rows)
}

func (h *Handler) createRoadReport(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxPhotoBytes+(64<<10))
	if err := c.Request.ParseMultipartForm(1 << 20); err != nil {
		platform.BadRequest(c, "Form laporan tidak valid atau ukurannya terlalu besar.")
		return
	}
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	location := strings.TrimSpace(c.PostForm("location_name"))
	description := strings.TrimSpace(c.PostForm("description"))
	severity := strings.TrimSpace(c.PostForm("severity"))
	lat, errLat := strconv.ParseFloat(c.PostForm("lat"), 64)
	lng, errLng := strconv.ParseFloat(c.PostForm("lng"), 64)
	if location == "" || len(location) > 200 || len(description) > 4000 ||
		errLat != nil || errLng != nil || !validLatLng(lat, lng) {
		platform.BadRequest(c, "Lokasi, koordinat, atau deskripsi laporan tidak valid.")
		return
	}
	reporterLat, reporterLng, reporterAccuracyM, err := parseReporterLocation(
		c.PostForm("reporter_lat"),
		c.PostForm("reporter_lng"),
		c.PostForm("reporter_accuracy_m"),
	)
	if err != nil {
		platform.BadRequest(c, "Koordinat GPS relawan tidak valid.")
		return
	}
	switch severity {
	case "light", "moderate", "severed":
	default:
		platform.BadRequest(c, "Tingkat kerusakan tidak valid.")
		return
	}
	incidentID, err := optionalPositiveInt(c.PostForm("incident_id"))
	if err != nil {
		platform.BadRequest(c, "Incident tidak valid.")
		return
	}
	routeID, err := optionalPositiveInt(c.PostForm("access_route_id"))
	if err != nil {
		platform.BadRequest(c, "Jalur akses tidak valid.")
		return
	}
	if incidentID != nil {
		var count int64
		if err := h.db.WithContext(c.Request.Context()).Raw(
			"SELECT count(*) FROM incidents WHERE id = ? AND posko_id = ? AND status = 'open'",
			*incidentID, claims.PoskoID,
		).Scan(&count).Error; err != nil {
			log.Printf("operations validate report incident: %v", err)
			platform.Internal(c)
			return
		}
		if count == 0 {
			platform.BadRequest(c, "Incident tidak aktif atau bukan milik posko ini.")
			return
		}
	}
	if routeID != nil {
		var count int64
		if err := h.db.WithContext(c.Request.Context()).Raw(
			"SELECT count(*) FROM access_routes WHERE id = ? AND posko_id = ?",
			*routeID, claims.PoskoID,
		).Scan(&count).Error; err != nil {
			log.Printf("operations validate report route: %v", err)
			platform.Internal(c)
			return
		}
		if count == 0 {
			platform.BadRequest(c, "Jalur akses tidak ditemukan di posko ini.")
			return
		}
	}

	photoPath := ""
	fileHeader, err := c.FormFile("photo")
	if err == nil {
		if fileHeader.Size <= 0 || fileHeader.Size > h.maxPhotoBytes {
			platform.BadRequest(c, fmt.Sprintf("Foto harus berukuran maksimal %d MB.", h.maxPhotoBytes>>20))
			return
		}
		file, openErr := fileHeader.Open()
		if openErr != nil {
			log.Printf("operations open road photo: %v", openErr)
			platform.Internal(c)
			return
		}
		data, readErr := io.ReadAll(io.LimitReader(file, h.maxPhotoBytes+1))
		closeErr := file.Close()
		if readErr != nil || closeErr != nil {
			log.Printf("operations read road photo: read=%v close=%v", readErr, closeErr)
			platform.Internal(c)
			return
		}
		if int64(len(data)) > h.maxPhotoBytes {
			platform.BadRequest(c, fmt.Sprintf("Foto harus berukuran maksimal %d MB.", h.maxPhotoBytes>>20))
			return
		}
		contentType := http.DetectContentType(data)
		extension := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[contentType]
		if extension == "" {
			platform.BadRequest(c, "Format foto yang didukung: JPG, PNG, atau WEBP.")
			return
		}
		name, randomErr := platform.RandomHex(16)
		if randomErr != nil {
			log.Printf("operations generate road photo name: %v", randomErr)
			platform.Internal(c)
			return
		}
		if err := os.MkdirAll(h.uploadDir, 0700); err != nil {
			log.Printf("operations create upload directory: %v", err)
			platform.Internal(c)
			return
		}
		photoPath = name + extension
		if err := os.WriteFile(filepath.Join(h.uploadDir, photoPath), data, 0600); err != nil {
			log.Printf("operations save road photo: %v", err)
			platform.Internal(c)
			return
		}
	} else if !errors.Is(err, http.ErrMissingFile) {
		platform.BadRequest(c, "Lampiran foto tidak valid.")
		return
	}

	var row roadReportDTO
	queryErr := h.db.WithContext(c.Request.Context()).Raw(`
		INSERT INTO road_reports (posko_id, incident_id, access_route_id, reporter_id,
			location_name, lat, lng, reporter_lat, reporter_lng, reporter_accuracy_m,
			severity, description, photo_path)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''))
		RETURNING id, location_name, lat, lng, reporter_lat, reporter_lng,
			reporter_accuracy_m, severity, description, status,
			repair_status, (photo_path IS NOT NULL) AS photo_available, created_at, status_updated_at
	`, claims.PoskoID, incidentID, routeID, claims.UserID, location, lat, lng,
		reporterLat, reporterLng, reporterAccuracyM, severity, description, photoPath).Scan(&row).Error
	if queryErr != nil {
		if photoPath != "" {
			if removeErr := os.Remove(filepath.Join(h.uploadDir, photoPath)); removeErr != nil {
				log.Printf("operations remove orphan road photo %q: %v", photoPath, removeErr)
			}
		}
		log.Printf("operations create road report: %v", queryErr)
		platform.Internal(c)
		return
	}
	platform.OK(c, http.StatusCreated, row)
}

func (h *Handler) verifyRoadReport(c *gin.Context) {
	h.decideRoadReport(c, "verified")
}

func (h *Handler) rejectRoadReport(c *gin.Context) {
	h.decideRoadReport(c, "rejected")
}

func (h *Handler) decideRoadReport(c *gin.Context, status string) {
	claims, id, ok := coordinatorTarget(c)
	if !ok {
		return
	}
	result := h.db.WithContext(c.Request.Context()).Exec(`
		UPDATE road_reports SET status = ?, verified_by = ?, verified_at = now(), status_updated_at = now()
		WHERE id = ? AND posko_id = ? AND status = 'pending'
	`, status, claims.UserID, id, claims.PoskoID)
	if result.Error != nil {
		log.Printf("operations decide road report: %v", result.Error)
		platform.Internal(c)
		return
	}
	if result.RowsAffected == 0 {
		platform.Conflict(c, "Laporan tidak ditemukan atau sudah diproses.")
		return
	}
	platform.OK(c, http.StatusOK, gin.H{"status": status})
}

type repairStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) updateRoadRepairStatus(c *gin.Context) {
	claims, id, ok := coordinatorTarget(c)
	if !ok {
		return
	}
	var req repairStatusRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	switch req.Status {
	case "damaged", "under_repair", "passable":
	default:
		platform.BadRequest(c, "Status jalan tidak valid.")
		return
	}
	result := h.db.WithContext(c.Request.Context()).Exec(`
		UPDATE road_reports SET repair_status = ?, status_updated_at = now()
		WHERE id = ? AND posko_id = ? AND status = 'verified'
	`, req.Status, id, claims.PoskoID)
	if result.Error != nil {
		log.Printf("operations update repair status: %v", result.Error)
		platform.Internal(c)
		return
	}
	if result.RowsAffected == 0 {
		platform.NotFound(c, "Laporan terverifikasi tidak ditemukan.")
		return
	}
	platform.OK(c, http.StatusOK, gin.H{"status": req.Status})
}

func (h *Handler) roadReportPhoto(c *gin.Context) {
	claims, id, ok := coordinatorTarget(c)
	if !ok {
		return
	}
	var photoPath string
	err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT photo_path FROM road_reports WHERE id = ? AND posko_id = ? AND photo_path IS NOT NULL
	`, id, claims.PoskoID).Scan(&photoPath).Error
	if err != nil {
		log.Printf("operations road report photo: %v", err)
		platform.Internal(c)
		return
	}
	if photoPath == "" {
		platform.NotFound(c, "Foto laporan tidak ditemukan.")
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.File(filepath.Join(h.uploadDir, filepath.Base(photoPath)))
}

func coordinatorTarget(c *gin.Context) (*platform.Claims, int64, bool) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return nil, 0, false
	}
	id, valid := parseID(c)
	return claims, id, valid
}

func volunteerTarget(c *gin.Context) (*platform.Claims, int64, bool) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return nil, 0, false
	}
	id, valid := parseID(c)
	return claims, id, valid
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		platform.BadRequest(c, "ID tidak valid.")
		return 0, false
	}
	return id, true
}

func optionalPositiveInt(raw string) (*int64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return nil, fmt.Errorf("invalid positive id")
	}
	return &value, nil
}

func validLatLng(lat, lng float64) bool {
	return !math.IsNaN(lat) && !math.IsInf(lat, 0) && !math.IsNaN(lng) && !math.IsInf(lng, 0) &&
		lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

func parseReporterLocation(latRaw, lngRaw, accuracyRaw string) (*float64, *float64, *float64, error) {
	latRaw = strings.TrimSpace(latRaw)
	lngRaw = strings.TrimSpace(lngRaw)
	accuracyRaw = strings.TrimSpace(accuracyRaw)
	if (latRaw == "") != (lngRaw == "") || (latRaw == "" && accuracyRaw != "") {
		return nil, nil, nil, errors.New("incomplete reporter location")
	}
	if latRaw == "" {
		return nil, nil, nil, nil
	}

	lat, err := strconv.ParseFloat(latRaw, 64)
	if err != nil {
		return nil, nil, nil, errors.New("invalid reporter latitude")
	}
	lng, err := strconv.ParseFloat(lngRaw, 64)
	if err != nil || !validLatLng(lat, lng) {
		return nil, nil, nil, errors.New("invalid reporter coordinates")
	}

	if accuracyRaw == "" {
		return &lat, &lng, nil, nil
	}
	accuracy, err := strconv.ParseFloat(accuracyRaw, 64)
	if err != nil || math.IsNaN(accuracy) || math.IsInf(accuracy, 0) || accuracy < 0 {
		return nil, nil, nil, errors.New("invalid reporter location accuracy")
	}
	return &lat, &lng, &accuracy, nil
}

func validLine(raw json.RawMessage) bool {
	var line struct {
		Type        string      `json:"type"`
		Coordinates [][]float64 `json:"coordinates"`
	}
	if json.Unmarshal(raw, &line) != nil || line.Type != "LineString" || len(line.Coordinates) < 2 {
		return false
	}
	for _, xy := range line.Coordinates {
		if len(xy) != 2 || !validLatLng(xy[1], xy[0]) {
			return false
		}
	}
	return true
}

func jsonOrNull(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "null"
	}
	return string(raw)
}

func validTaskTransition(current, next string) bool {
	switch current {
	case "invited":
		return next == "accepted" || next == "declined"
	case "accepted":
		return next == "in_progress" || next == "declined"
	case "in_progress":
		return next == "done" || next == "declined"
	default:
		return false
	}
}

func validArea(area string) bool {
	if area == "" {
		return false
	}
	for _, char := range area {
		if !(char >= 'a' && char <= 'z') && !(char >= '0' && char <= '9') && char != '-' {
			return false
		}
	}
	return len(area) <= 50
}

func privateNoStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

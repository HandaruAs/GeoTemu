package operations

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"geotemu/backend/internal/platform"
)

// ---- tes tanpa database: validasi harus menolak SEBELUM menyentuh database ----

func doJSON(router *gin.Engine, method, path, body, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestTaskManagementRequiresCoordinatorRole(t *testing.T) {
	router, tokens := testRouter(t)
	volunteerToken := issueTestToken(t, tokens, platform.RoleVolunteer)

	for _, route := range []struct{ method, path string }{
		{http.MethodPatch, "/api/coordinator/tasks/1"},
		{http.MethodPost, "/api/coordinator/tasks/1/cancel"},
	} {
		if w := doJSON(router, route.method, route.path, `{"title":"x"}`, ""); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s tanpa token: status = %d, want 401", route.method, route.path, w.Code)
		}
		w := doJSON(router, route.method, route.path, `{"title":"x"}`, volunteerToken)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s sebagai relawan: status = %d, want 403", route.method, route.path, w.Code)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s: respons privat harus no-store", route.method, route.path)
		}
	}
}

func TestUpdateTaskRejectsInvalidInputBeforeDatabase(t *testing.T) {
	router, tokens := testRouter(t) // db nil: menyentuh database = panic
	token := issueTestToken(t, tokens, platform.RoleCoordinator)

	cases := map[string]string{
		"body kosong":               `{}`,
		"semua null":                `{"title":null,"description":null}`,
		"judul kosong":              `{"title":"   "}`,
		"judul kepanjangan":         `{"title":"` + strings.Repeat("a", 201) + `"}`,
		"jumlah nol":                `{"needed_count":0}`,
		"jumlah terlalu besar":      `{"needed_count":501}`,
		"jumlah pecahan":            `{"needed_count":2.5}`,
		"hanya dest_lat":            `{"dest_lat":-8.1}`,
		"hanya dest_lng":            `{"dest_lng":113.9}`,
		"dest campur null":          `{"dest_lat":null,"dest_lng":113.9}`,
		"dest di luar jangkauan":    `{"dest_lat":-91,"dest_lng":113.9}`,
		"dest berupa string":        `{"dest_lat":"-8.1","dest_lng":"113.9"}`,
		"geometri bukan LineString": `{"route_geometry":{"type":"Point","coordinates":[113.9,-8.1]}}`,
		"geometri kurang titik":     `{"route_geometry":{"type":"LineString","coordinates":[[113.9,-8.1]]}}`,
		"geometri string":           `{"route_geometry":"garis"}`,
		"route_note salah tipe":     `{"route_note":123}`,
		"suntik status":             `{"title":"x","status":"done"}`,
		"suntik posko_id":           `{"title":"x","posko_id":2}`,
		"suntik incident_id":        `{"title":"x","incident_id":2}`,
		"suntik volunteer_ids":      `{"title":"x","volunteer_ids":[1]}`,
		"bukan JSON":                `bukan json`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			w := doJSON(router, http.MethodPatch, "/api/coordinator/tasks/1", body, token)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", w.Code, w.Body)
			}
		})
	}
}

func TestTaskManagementRejectsBadID(t *testing.T) {
	router, tokens := testRouter(t)
	token := issueTestToken(t, tokens, platform.RoleCoordinator)
	for _, path := range []string{"/api/coordinator/tasks/abc", "/api/coordinator/tasks/0", "/api/coordinator/tasks/-3"} {
		if w := doJSON(router, http.MethodPatch, path, `{"title":"x"}`, token); w.Code != http.StatusBadRequest {
			t.Errorf("PATCH %s: status = %d, want 400", path, w.Code)
		}
		if w := doJSON(router, http.MethodPost, path+"/cancel", ``, token); w.Code != http.StatusBadRequest {
			t.Errorf("POST %s/cancel: status = %d, want 400", path, w.Code)
		}
	}
}

func TestBuildTaskPatch(t *testing.T) {
	var req taskPatchRequest
	if err := json.Unmarshal([]byte(`{
		"title":"  Antar beras ",
		"description":"",
		"needed_count":3,
		"dest_lat":-8.1,"dest_lng":113.9,
		"route_note":"  lewat jembatan ",
		"route_geometry":{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}
	}`), &req); err != nil {
		t.Fatal(err)
	}
	p, msg := buildTaskPatch(req)
	if msg != "" {
		t.Fatalf("seharusnya valid: %s", msg)
	}
	if len(p.sets) != 7 || len(p.args) != 7 {
		t.Fatalf("sets/args tak terduga: %v %v", p.sets, p.args)
	}
	if p.args[0] != "Antar beras" {
		t.Errorf("judul harus di-trim, dapat %q", p.args[0])
	}
	if p.neededCount == nil || *p.neededCount != 3 {
		t.Errorf("neededCount tidak terbawa: %v", p.neededCount)
	}

	// menghapus tujuan dan garis rute lewat null: tanpa argumen
	var clear taskPatchRequest
	if err := json.Unmarshal([]byte(`{"dest_lat":null,"dest_lng":null,"route_geometry":null}`), &clear); err != nil {
		t.Fatal(err)
	}
	p, msg = buildTaskPatch(clear)
	if msg != "" || len(p.args) != 0 || len(p.sets) != 3 {
		t.Errorf("hapus lewat null: msg=%q sets=%v args=%v", msg, p.sets, p.args)
	}
}

// ---- tes dengan database sungguhan (butuh TEST_DATABASE_URL) ----

type taskEnv struct {
	db     *gorm.DB
	router *gin.Engine
	tokens *platform.TokenManager
	coordA string // token koordinator posko A
	coordB string // token koordinator posko B
	volA1  int64
	volA2  int64
	volA3  int64
	tokA1  string // token relawan A1
}

func newTaskEnv(t *testing.T) *taskEnv {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL belum diisi")
	}
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("koneksi database: %v", err)
	}
	gin.SetMode(gin.TestMode)
	tokens, err := platform.NewTokenManager(strings.Repeat("k", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	NewHandler(db, t.TempDir(), 2<<20).Routes(router.Group("/api"), tokens)

	suffix, _ := platform.RandomHex(4)
	mkPosko := func(label string) int64 {
		var id int64
		err := db.Raw(`INSERT INTO poskos (area_id, name, address, phone, lat, lng, join_token)
			VALUES ((SELECT id FROM areas WHERE slug = 'raung'), ?, 'Jl. Tes', '0812', -8.1, 113.9, ?)
			RETURNING id`, "Posko "+label+" "+suffix, "tok-"+label+"-"+suffix).Scan(&id).Error
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Exec(`DELETE FROM poskos WHERE id = ?`, id) })
		return id
	}
	mkUser := func(poskoID int64, role, label string) int64 {
		var id int64
		status := "verified"
		err := db.Raw(`INSERT INTO users (posko_id, name, email, password_hash, role, status)
			VALUES (?, ?, ?, 'x', ?, ?) RETURNING id`,
			poskoID, label, label+"-"+suffix+"@example.com", role, status).Scan(&id).Error
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	issue := func(uid, poskoID int64, role string) string {
		tok, _, err := tokens.Issue(uid, poskoID, role)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	a, b := mkPosko("A"), mkPosko("B")
	coordA, coordB := mkUser(a, "coordinator", "koordA"), mkUser(b, "coordinator", "koordB")
	e := &taskEnv{db: db, router: router, tokens: tokens}
	e.volA1, e.volA2, e.volA3 = mkUser(a, "volunteer", "relA1"), mkUser(a, "volunteer", "relA2"), mkUser(a, "volunteer", "relA3")
	e.coordA, e.coordB = issue(coordA, a, platform.RoleCoordinator), issue(coordB, b, platform.RoleCoordinator)
	e.tokA1 = issue(e.volA1, a, platform.RoleVolunteer)
	return e
}

func (e *taskEnv) call(method, path, body, token string) (int, map[string]any) {
	w := doJSON(e.router, method, path, body, token)
	var resp struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp.Data
}

// createTask membuat tugas lewat API dengan relawan A1 dan A2.
func (e *taskEnv) createTask(t *testing.T) int64 {
	t.Helper()
	body := `{"title":"Antar logistik","description":"beras 50 kg","needed_count":3,
		"volunteer_ids":[` + strconv.FormatInt(e.volA1, 10) + `,` + strconv.FormatInt(e.volA2, 10) + `],
		"dest_lat":-8.12,"dest_lng":113.95,"route_note":"via jalur utara",
		"route_geometry":{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}}`
	code, data := e.call(http.MethodPost, "/api/coordinator/tasks", body, e.coordA)
	if code != http.StatusCreated {
		t.Fatalf("buat tugas: status %d", code)
	}
	return int64(data["id"].(float64))
}

type taskRow struct {
	Title, Description, RouteNote, Status string
	NeededCount                           int
	DestLat, DestLng                      *float64
	HasGeometry                           bool
}

func (e *taskEnv) row(t *testing.T, id int64) taskRow {
	t.Helper()
	var r taskRow
	err := e.db.Raw(`SELECT title, description, route_note, status, needed_count, dest_lat, dest_lng,
		route_geometry IS NOT NULL AS has_geometry FROM tasks WHERE id = ?`, id).Scan(&r).Error
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (e *taskEnv) assignmentStatuses(t *testing.T, taskID int64) map[int64]string {
	t.Helper()
	var rows []struct {
		VolunteerID int64
		Status      string
	}
	if err := e.db.Raw(`SELECT volunteer_id, status FROM task_assignments WHERE task_id = ?`, taskID).Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	out := map[int64]string{}
	for _, r := range rows {
		out[r.VolunteerID] = r.Status
	}
	return out
}

func taskPath(id int64) string { return "/api/coordinator/tasks/" + strconv.FormatInt(id, 10) }

func TestIntegration_UpdateTask(t *testing.T) {
	e := newTaskEnv(t)
	id := e.createTask(t)

	// ubah sebagian: field lain tidak boleh berubah
	code, data := e.call(http.MethodPatch, taskPath(id), `{"title":"  Antar logistik (revisi) ","route_note":"lewat jembatan baru"}`, e.coordA)
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if data["title"] != "Antar logistik (revisi)" || data["route_note"] != "lewat jembatan baru" {
		t.Errorf("respons tak terduga: %v", data)
	}
	if data["assigned_count"] != float64(2) || data["status"] != "open" {
		t.Errorf("assigned_count/status tak terduga: %v", data)
	}
	r := e.row(t, id)
	if r.Description != "beras 50 kg" || r.NeededCount != 3 || r.DestLat == nil || *r.DestLat != -8.12 || !r.HasGeometry {
		t.Errorf("field lain tidak boleh berubah: %+v", r)
	}

	// ganti tujuan dan garis rute
	code, _ = e.call(http.MethodPatch, taskPath(id), `{"dest_lat":-8.2,"dest_lng":113.8,
		"route_geometry":{"type":"LineString","coordinates":[[113.9,-8.1],[113.85,-8.15],[113.8,-8.2]]}}`, e.coordA)
	if code != http.StatusOK {
		t.Fatalf("ganti tujuan/rute: status %d", code)
	}
	r = e.row(t, id)
	if r.DestLat == nil || *r.DestLat != -8.2 || r.DestLng == nil || *r.DestLng != 113.8 {
		t.Errorf("tujuan tidak berubah: %+v", r)
	}

	// kosongkan lewat null dan ""
	code, data = e.call(http.MethodPatch, taskPath(id), `{"dest_lat":null,"dest_lng":null,"route_geometry":null,"route_note":"","description":""}`, e.coordA)
	if code != http.StatusOK {
		t.Fatalf("kosongkan: status %d", code)
	}
	r = e.row(t, id)
	if r.DestLat != nil || r.DestLng != nil || r.HasGeometry || r.RouteNote != "" || r.Description != "" {
		t.Errorf("seharusnya dikosongkan: %+v", r)
	}
	if _, has := data["route_geometry"]; has {
		t.Errorf("respons tidak boleh memuat route_geometry setelah dihapus: %v", data)
	}
	if r.Title != "Antar logistik (revisi)" {
		t.Errorf("judul tidak boleh ikut berubah: %q", r.Title)
	}
}

func TestIntegration_UpdateTask_NeededCountTidakBolehDiBawahRelawanTerpilih(t *testing.T) {
	e := newTaskEnv(t)
	id := e.createTask(t) // 2 relawan, needed_count 3

	if code, _ := e.call(http.MethodPatch, taskPath(id), `{"needed_count":1}`, e.coordA); code != http.StatusBadRequest {
		t.Errorf("needed_count 1 < 2 relawan: status = %d, want 400", code)
	}
	if r := e.row(t, id); r.NeededCount != 3 {
		t.Errorf("needed_count tidak boleh berubah saat ditolak: %d", r.NeededCount)
	}
	if code, _ := e.call(http.MethodPatch, taskPath(id), `{"needed_count":2}`, e.coordA); code != http.StatusOK {
		t.Errorf("needed_count 2 = jumlah relawan: status = %d, want 200", code)
	}

	// relawan yang menolak tidak lagi dihitung
	e.db.Exec(`UPDATE task_assignments SET status = 'declined' WHERE task_id = ? AND volunteer_id = ?`, id, e.volA2)
	if code, _ := e.call(http.MethodPatch, taskPath(id), `{"needed_count":1}`, e.coordA); code != http.StatusOK {
		t.Errorf("setelah satu relawan menolak, needed_count 1 harus boleh: status = %d", code)
	}
}

func TestIntegration_TugasPoskoLainDianggapTidakAda(t *testing.T) {
	e := newTaskEnv(t)
	id := e.createTask(t)
	before := e.row(t, id)

	if code, _ := e.call(http.MethodPatch, taskPath(id), `{"title":"dibajak"}`, e.coordB); code != http.StatusNotFound {
		t.Errorf("PATCH lintas posko: status = %d, want 404", code)
	}
	if code, _ := e.call(http.MethodPost, taskPath(id)+"/cancel", ``, e.coordB); code != http.StatusNotFound {
		t.Errorf("cancel lintas posko: status = %d, want 404", code)
	}
	if after := e.row(t, id); after.Title != before.Title || after.Status != "open" {
		t.Errorf("tugas posko A harus utuh: %+v", after)
	}
	for _, s := range e.assignmentStatuses(t, id) {
		if s != "invited" {
			t.Errorf("penugasan tidak boleh berubah: %s", s)
		}
	}
	if code, _ := e.call(http.MethodPatch, taskPath(99999999), `{"title":"x"}`, e.coordA); code != http.StatusNotFound {
		t.Errorf("id tidak ada: status = %d, want 404", code)
	}
}

func TestIntegration_CancelTask(t *testing.T) {
	e := newTaskEnv(t)
	id := e.createTask(t)
	// tambahkan relawan ketiga dengan status campuran
	e.db.Exec(`INSERT INTO task_assignments (task_id, volunteer_id, status) VALUES (?, ?, 'done')`, id, e.volA3)
	e.db.Exec(`UPDATE task_assignments SET status = 'in_progress' WHERE task_id = ? AND volunteer_id = ?`, id, e.volA2)
	e.db.Exec(`UPDATE tasks SET status = 'in_progress' WHERE id = ?`, id)

	code, data := e.call(http.MethodPost, taskPath(id)+"/cancel", ``, e.coordA)
	if code != http.StatusOK || data["cancelled"] != true {
		t.Fatalf("cancel: status %d, data %v", code, data)
	}
	if data["released_assignments"] != float64(2) {
		t.Errorf("harus melepas 2 penugasan (invited + in_progress), dapat %v", data["released_assignments"])
	}
	if r := e.row(t, id); r.Status != "cancelled" {
		t.Errorf("status tugas = %q, want cancelled", r.Status)
	}
	st := e.assignmentStatuses(t, id)
	if st[e.volA1] != "released" || st[e.volA2] != "released" {
		t.Errorf("relawan aktif harus released: %v", st)
	}
	if st[e.volA3] != "done" {
		t.Errorf("penugasan yang sudah done tidak boleh diubah: %v", st)
	}

	// relawan tidak lagi melihat tugas itu dan tidak bisa mengubah statusnya
	_, _ = e.call(http.MethodGet, "/api/volunteer/tasks", ``, e.tokA1)
	w := doJSON(e.router, http.MethodGet, "/api/volunteer/tasks", ``, e.tokA1)
	var list struct {
		Data []map[string]any `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &list)
	for _, task := range list.Data {
		if int64(task["id"].(float64)) == id {
			t.Errorf("tugas dibatalkan tidak boleh muncul di daftar relawan: %v", task)
		}
	}
	if code, _ := e.call(http.MethodPatch, "/api/volunteer/tasks/"+strconv.FormatInt(id, 10), `{"status":"accepted"}`, e.tokA1); code != http.StatusNotFound {
		t.Errorf("relawan mengubah tugas yang dibatalkan: status = %d, want 404", code)
	}

	// batalkan lagi dan ubah setelah dibatalkan: konflik
	if code, _ := e.call(http.MethodPost, taskPath(id)+"/cancel", ``, e.coordA); code != http.StatusConflict {
		t.Errorf("cancel dua kali: status = %d, want 409", code)
	}
	if code, _ := e.call(http.MethodPatch, taskPath(id), `{"title":"x"}`, e.coordA); code != http.StatusConflict {
		t.Errorf("ubah tugas dibatalkan: status = %d, want 409", code)
	}
}

func TestIntegration_TugasSelesaiTidakBisaDiubahAtauDibatalkan(t *testing.T) {
	e := newTaskEnv(t)
	id := e.createTask(t)
	e.db.Exec(`UPDATE tasks SET status = 'done' WHERE id = ?`, id)

	if code, _ := e.call(http.MethodPatch, taskPath(id), `{"title":"x"}`, e.coordA); code != http.StatusConflict {
		t.Errorf("ubah tugas selesai: status = %d, want 409", code)
	}
	if code, _ := e.call(http.MethodPost, taskPath(id)+"/cancel", ``, e.coordA); code != http.StatusConflict {
		t.Errorf("batalkan tugas selesai: status = %d, want 409", code)
	}
	if r := e.row(t, id); r.Status != "done" {
		t.Errorf("status harus tetap done: %q", r.Status)
	}
}

func TestIntegration_RelawanTidakBisaMengelolaTugas(t *testing.T) {
	e := newTaskEnv(t)
	id := e.createTask(t)
	if code, _ := e.call(http.MethodPatch, taskPath(id), `{"title":"x"}`, e.tokA1); code != http.StatusForbidden {
		t.Errorf("relawan PATCH: status = %d, want 403", code)
	}
	if code, _ := e.call(http.MethodPost, taskPath(id)+"/cancel", ``, e.tokA1); code != http.StatusForbidden {
		t.Errorf("relawan cancel: status = %d, want 403", code)
	}
}

var _ = context.Background

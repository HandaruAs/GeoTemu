package access

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
)

const (
	lineA = `{"type":"LineString","coordinates":[[113.90,-8.10],[113.92,-8.11],[113.95,-8.12]]}`
	lineB = `{"type":"LineString","coordinates":[[112.90,-8.10],[112.95,-8.12]]}`
)

type testEnv struct {
	r      *gin.Engine
	tokens *platform.TokenManager
	repo   *fakeRepo
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens, err := platform.NewTokenManager(strings.Repeat("s", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	repo := newFakeRepo()
	r := gin.New()
	NewHandler(NewService(repo)).Routes(r.Group("/api"), tokens)
	return &testEnv{r: r, tokens: tokens, repo: repo}
}

func (e *testEnv) token(t *testing.T, poskoID int64, role string) string {
	t.Helper()
	tok, _, err := e.tokens.Issue(poskoID*10, poskoID, role)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (e *testEnv) do(method, path, body, bearer string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	return w
}

func obj(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var resp struct {
		Data  map[string]any `json:"data"`
		Error map[string]any `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("respons bukan JSON objek: %v: %s", err, w.Body)
	}
	if resp.Data == nil {
		return resp.Error
	}
	return resp.Data
}

func list(t *testing.T, w *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	var resp struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("respons bukan JSON array: %v: %s", err, w.Body)
	}
	return resp.Data
}

func routeBody(name, geometry string) string {
	return fmt.Sprintf(`{"name":%q,"geometry":%s}`, name, geometry)
}

// seed membuat satu jalur di posko 1 dan satu di posko 2 lewat API.
func seed(t *testing.T, e *testEnv) (idA, idB int64) {
	t.Helper()
	wa := e.do("POST", "/api/coordinator/access-routes", routeBody("Jalur A", lineA), e.token(t, 1, platform.RoleCoordinator))
	wb := e.do("POST", "/api/coordinator/access-routes", routeBody("Jalur B", lineB), e.token(t, 2, platform.RoleCoordinator))
	if wa.Code != http.StatusCreated || wb.Code != http.StatusCreated {
		t.Fatalf("seed gagal: %d %s / %d %s", wa.Code, wa.Body, wb.Code, wb.Body)
	}
	return int64(obj(t, wa)["id"].(float64)), int64(obj(t, wb)["id"].(float64))
}

func TestPublicRoutes_NoLoginWithStatusLabel(t *testing.T) {
	e := newEnv(t)
	seed(t, e)

	w := e.do("GET", "/api/access-routes", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	got := list(t, w)
	if len(got) != 2 {
		t.Fatalf("harus 2 jalur, dapat %d: %s", len(got), w.Body)
	}
	for _, r := range got {
		if r["status"] != "no_report" || r["status_label"] != "belum ada laporan kerusakan" {
			t.Errorf("status/label salah: %v", r)
		}
		if r["updated_at"] == "" || r["updated_at"] == nil {
			t.Errorf("updated_at wajib ada: %v", r)
		}
		g, ok := r["geometry"].(map[string]any)
		if !ok || g["type"] != "LineString" {
			t.Errorf("geometry harus objek GeoJSON LineString: %v", r["geometry"])
		}
	}

	w = e.do("GET", "/api/access-routes?area=semeru", "", "")
	got = list(t, w)
	if len(got) != 1 || got[0]["name"] != "Jalur B" {
		t.Errorf("filter area semeru harus hanya Jalur B: %s", w.Body)
	}
	if w = e.do("GET", "/api/access-routes?area=Bad_Area!", "", ""); w.Code != http.StatusBadRequest {
		t.Errorf("area tidak valid harus 400, dapat %d", w.Code)
	}
}

func TestCoordinatorRoutes_AuthRequired(t *testing.T) {
	e := newEnv(t)
	if w := e.do("GET", "/api/coordinator/access-routes", "", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("tanpa token harus 401, dapat %d", w.Code)
	}
	vol := e.token(t, 1, platform.RoleVolunteer)
	for _, c := range []struct{ m, p, b string }{
		{"GET", "/api/coordinator/access-routes", ""},
		{"POST", "/api/coordinator/access-routes", routeBody("x", lineA)},
		{"PATCH", "/api/coordinator/access-routes/101", `{"name":"x"}`},
		{"DELETE", "/api/coordinator/access-routes/101", ""},
		{"POST", "/api/coordinator/target-locations", `{"name":"x","lat":-8.1,"lng":113.9}`},
		{"DELETE", "/api/coordinator/target-locations/101", ""},
	} {
		if w := e.do(c.m, c.p, c.b, vol); w.Code != http.StatusForbidden {
			t.Errorf("%s %s dengan token relawan harus 403, dapat %d", c.m, c.p, w.Code)
		}
	}
}

func TestCreateRoute_PoskoComesFromToken(t *testing.T) {
	e := newEnv(t)
	tok := e.token(t, 2, platform.RoleCoordinator)

	w := e.do("POST", "/api/coordinator/access-routes", routeBody("Jalur Baru", lineA), tok)
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	d := obj(t, w)
	if d["posko_id"].(float64) != 2 || d["kind"] != "alternative" || d["status"] != "no_report" {
		t.Errorf("posko dari token, kind default alternative: %v", d)
	}

	// posko_id di body tidak dikenal -> ditolak, tidak diam-diam diabaikan
	w = e.do("POST", "/api/coordinator/access-routes",
		fmt.Sprintf(`{"name":"x","posko_id":1,"geometry":%s}`, lineA), tok)
	if w.Code != http.StatusBadRequest {
		t.Errorf("posko_id di body harus 400, dapat %d: %s", w.Code, w.Body)
	}
	if n := len(e.repo.routes); n != 1 {
		t.Errorf("hanya 1 jalur yang boleh tersimpan, dapat %d", n)
	}
}

func TestCreateRoute_InvalidGeometryRejected(t *testing.T) {
	e := newEnv(t)
	tok := e.token(t, 1, platform.RoleCoordinator)
	bad := map[string]string{
		"titik tunggal":  `{"type":"LineString","coordinates":[[113.9,-8.1]]}`,
		"tertukar":       `{"type":"LineString","coordinates":[[-8.1,113.9],[-8.2,113.95]]}`,
		"feature":        `{"type":"Feature","geometry":{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}}`,
		"geometry null":  `null`,
		"geometry angka": `42`,
	}
	for name, g := range bad {
		w := e.do("POST", "/api/coordinator/access-routes", routeBody("x", g), tok)
		if w.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: harus 422, dapat %d: %s", name, w.Code, w.Body)
			continue
		}
		fields, _ := obj(t, w)["fields"].(map[string]any)
		if fields["geometry"] == nil {
			t.Errorf("%s: error harus menunjuk field geometry: %s", name, w.Body)
		}
	}
	// geometry tidak dikirim sama sekali
	w := e.do("POST", "/api/coordinator/access-routes", `{"name":"x"}`, tok)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("tanpa geometry harus 422, dapat %d", w.Code)
	}
	if len(e.repo.routes) != 0 {
		t.Error("tidak boleh ada jalur tersimpan dari permintaan yang ditolak")
	}
}

func TestRoutes_OtherCoordinatorCannotChange(t *testing.T) {
	e := newEnv(t)
	idA, _ := seed(t, e)
	other := e.token(t, 2, platform.RoleCoordinator)
	path := fmt.Sprintf("/api/coordinator/access-routes/%d", idA)

	if w := e.do("PATCH", path, `{"name":"dibajak"}`, other); w.Code != http.StatusNotFound {
		t.Errorf("PATCH jalur posko lain harus 404, dapat %d: %s", w.Code, w.Body)
	}
	if w := e.do("DELETE", path, "", other); w.Code != http.StatusNotFound {
		t.Errorf("DELETE jalur posko lain harus 404, dapat %d", w.Code)
	}
	r := e.repo.routes[idA]
	if r == nil || r.Name != "Jalur A" {
		t.Errorf("jalur posko 1 harus tetap utuh, dapat %+v", r)
	}

	// koordinator posko lain hanya melihat jalurnya sendiri di daftar "milik saya"
	w := e.do("GET", "/api/coordinator/access-routes", "", other)
	got := list(t, w)
	if len(got) != 1 || got[0]["name"] != "Jalur B" {
		t.Errorf("daftar milik saya harus hanya Jalur B: %s", w.Body)
	}
}

func TestUpdateRoute_Partial(t *testing.T) {
	e := newEnv(t)
	idA, _ := seed(t, e)
	tok := e.token(t, 1, platform.RoleCoordinator)
	path := fmt.Sprintf("/api/coordinator/access-routes/%d", idA)

	w := e.do("PATCH", path, `{"name":"  Jalur Utama Baru ","kind":"main","description":"lewat jembatan"}`, tok)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	d := obj(t, w)
	if d["name"] != "Jalur Utama Baru" || d["kind"] != "main" || d["description"] != "lewat jembatan" {
		t.Errorf("perubahan tidak tercermin: %v", d)
	}
	if g := d["geometry"].(map[string]any); len(g["coordinates"].([]any)) != 3 {
		t.Errorf("geometri tidak boleh berubah bila tidak dikirim: %v", g)
	}

	// deskripsi dikosongkan
	w = e.do("PATCH", path, `{"description":""}`, tok)
	if obj(t, w)["description"] != "" {
		t.Errorf("deskripsi harus kosong: %s", w.Body)
	}
	// ganti geometri
	w = e.do("PATCH", path, `{"geometry":`+lineB+`}`, tok)
	if w.Code != http.StatusOK || len(obj(t, w)["geometry"].(map[string]any)["coordinates"].([]any)) != 2 {
		t.Errorf("geometri harus berganti: %d %s", w.Code, w.Body)
	}
	// body kosong, kind salah, geometri salah
	for name, body := range map[string]string{
		"kosong":         `{}`,
		"kind salah":     `{"kind":"primary"}`,
		"geometri salah": `{"geometry":{"type":"Point","coordinates":[113.9,-8.1]}}`,
	} {
		if w := e.do("PATCH", path, body, tok); w.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: harus 422, dapat %d: %s", name, w.Code, w.Body)
		}
	}
}

func TestDeleteRoute_OwnAndBadID(t *testing.T) {
	e := newEnv(t)
	idA, _ := seed(t, e)
	tok := e.token(t, 1, platform.RoleCoordinator)

	if w := e.do("DELETE", fmt.Sprintf("/api/coordinator/access-routes/%d", idA), "", tok); w.Code != http.StatusOK {
		t.Fatalf("hapus jalur sendiri harus 200, dapat %d: %s", w.Code, w.Body)
	}
	if _, ok := e.repo.routes[idA]; ok {
		t.Error("jalur harus terhapus")
	}
	if w := e.do("DELETE", fmt.Sprintf("/api/coordinator/access-routes/%d", idA), "", tok); w.Code != http.StatusNotFound {
		t.Errorf("hapus dua kali harus 404, dapat %d", w.Code)
	}
	for _, id := range []string{"abc", "0", "-5", "1.5"} {
		if w := e.do("PATCH", "/api/coordinator/access-routes/"+id, `{"name":"x"}`, tok); w.Code != http.StatusNotFound {
			t.Errorf("id %q harus 404, dapat %d", id, w.Code)
		}
	}
}

func TestTargets_CRUDAndOwnership(t *testing.T) {
	e := newEnv(t)
	tok1 := e.token(t, 1, platform.RoleCoordinator)
	tok2 := e.token(t, 2, platform.RoleCoordinator)

	w := e.do("POST", "/api/coordinator/target-locations",
		`{"name":" Dusun Krajan ","notes":"akses lewat jembatan","lat":-8.15,"lng":113.93}`, tok1)
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	d := obj(t, w)
	id := int64(d["id"].(float64))
	if d["name"] != "Dusun Krajan" || d["posko_id"].(float64) != 1 || d["lat"].(float64) != -8.15 {
		t.Errorf("data sasaran salah: %v", d)
	}

	// publik tanpa login
	w = e.do("GET", "/api/target-locations?area=raung", "", "")
	if got := list(t, w); w.Code != http.StatusOK || len(got) != 1 || got[0]["name"] != "Dusun Krajan" {
		t.Errorf("daftar publik sasaran: %d %s", w.Code, w.Body)
	}
	if w = e.do("GET", "/api/target-locations?area=semeru", "", ""); len(list(t, w)) != 0 {
		t.Errorf("filter area semeru harus kosong: %s", w.Body)
	}

	path := fmt.Sprintf("/api/coordinator/target-locations/%d", id)
	// posko lain: 404 dan data utuh
	if w := e.do("PATCH", path, `{"name":"dibajak"}`, tok2); w.Code != http.StatusNotFound {
		t.Errorf("PATCH sasaran posko lain harus 404, dapat %d", w.Code)
	}
	if w := e.do("DELETE", path, "", tok2); w.Code != http.StatusNotFound {
		t.Errorf("DELETE sasaran posko lain harus 404, dapat %d", w.Code)
	}
	if e.repo.targets[id].Name != "Dusun Krajan" {
		t.Error("sasaran posko 1 harus tetap utuh")
	}

	// ubah sebagian, koordinat harus berpasangan
	if w := e.do("PATCH", path, `{"notes":""}`, tok1); w.Code != http.StatusOK || obj(t, w)["notes"] != "" {
		t.Errorf("catatan harus bisa dikosongkan: %d %s", w.Code, w.Body)
	}
	if w := e.do("PATCH", path, `{"lat":-8.2}`, tok1); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("lat tanpa lng harus 422, dapat %d", w.Code)
	}
	if w := e.do("PATCH", path, `{"lat":-8.2,"lng":113.99}`, tok1); w.Code != http.StatusOK {
		t.Errorf("lat+lng harus 200, dapat %d: %s", w.Code, w.Body)
	}
	if w := e.do("PATCH", path, `{}`, tok1); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("body kosong harus 422, dapat %d", w.Code)
	}

	// validasi buat baru
	for name, body := range map[string]string{
		"tanpa nama":      `{"lat":-8.1,"lng":113.9}`,
		"tanpa koordinat": `{"name":"x"}`,
		"tertukar":        `{"name":"x","lat":113.9,"lng":-8.1}`,
		"luar Indonesia":  `{"name":"x","lat":48.85,"lng":2.35}`,
		"posko_id":        `{"name":"x","lat":-8.1,"lng":113.9,"posko_id":2}`,
	} {
		w := e.do("POST", "/api/coordinator/target-locations", body, tok1)
		if w.Code != http.StatusUnprocessableEntity && !(name == "posko_id" && w.Code == http.StatusBadRequest) {
			t.Errorf("%s: harus ditolak, dapat %d: %s", name, w.Code, w.Body)
		}
	}

	if w := e.do("DELETE", path, "", tok1); w.Code != http.StatusOK {
		t.Errorf("hapus sasaran sendiri harus 200, dapat %d", w.Code)
	}
	if len(e.repo.targets) != 0 {
		t.Error("sasaran harus terhapus")
	}
}

// Langkah 10: label jalur berubah setelah ada titik terverifikasi di dekat geometrinya.
func TestRouteStatus_FollowsVerifiedPointNearGeometry(t *testing.T) {
	e := newEnv(t)
	seed(t, e)

	statusOf := func(w *httptest.ResponseRecorder, name string) (string, string) {
		t.Helper()
		for _, r := range list(t, w) {
			if r["name"] == name {
				return r["status"].(string), r["status_label"].(string)
			}
		}
		t.Fatalf("jalur %q tidak ada: %s", name, w.Body)
		return "", ""
	}
	public := func() *httptest.ResponseRecorder { return e.do("GET", "/api/access-routes", "", "") }
	mine := func() *httptest.ResponseRecorder {
		return e.do("GET", "/api/coordinator/access-routes", "", e.token(t, 1, platform.RoleCoordinator))
	}

	if s, l := statusOf(public(), "Jalur A"); s != "no_report" || l != "belum ada laporan kerusakan" {
		t.Fatalf("awal: harus belum ada laporan, dapat %q / %q", s, l)
	}

	// Titik terverifikasi jauh dari jalur: label tidak berubah.
	e.repo.points["raung"] = []RoadPoint{{Lat: -8.30, Lng: 113.92, RepairStatus: "damaged", UpdatedAt: time.Now()}}
	if s, _ := statusOf(public(), "Jalur A"); s != "no_report" {
		t.Fatalf("titik jauh tidak boleh mengubah label, dapat %q", s)
	}

	// Titik terverifikasi 10 m dari titik sudut Jalur A: label berubah di publik dan di koordinator.
	near := RoadPoint{Lat: -8.11 + 10/metersPerDegreeLat, Lng: 113.92, RepairStatus: "damaged", UpdatedAt: time.Now()}
	e.repo.points["raung"] = append(e.repo.points["raung"], near)
	for name, w := range map[string]*httptest.ResponseRecorder{"publik": public(), "koordinator": mine()} {
		if s, l := statusOf(w, "Jalur A"); s != "reported_issue" || l != "terdapat kerusakan terverifikasi" {
			t.Errorf("%s: harus terdapat kerusakan terverifikasi, dapat %q / %q", name, s, l)
		}
	}

	// Jalur di wilayah lain tidak ikut berubah.
	if s, _ := statusOf(public(), "Jalur B"); s != "no_report" {
		t.Errorf("Jalur B (semeru) tidak boleh berubah, dapat %q", s)
	}

	// Jalur yang baru dibuat di dekat titik rusak langsung berlabel rusak.
	w := e.do("POST", "/api/coordinator/access-routes",
		routeBody("Jalur C", `{"type":"LineString","coordinates":[[113.9199,-8.1100],[113.9201,-8.1100]]}`),
		e.token(t, 1, platform.RoleCoordinator))
	if w.Code != http.StatusCreated || obj(t, w)["status"] != "reported_issue" {
		t.Errorf("jalur baru dekat titik rusak harus berlabel rusak: %d %s", w.Code, w.Body)
	}
}

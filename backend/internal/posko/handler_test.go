package posko

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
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

func (e *testEnv) token(t *testing.T, uid, poskoID int64, role string) string {
	t.Helper()
	tok, _, err := e.tokens.Issue(uid, poskoID, role)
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

func dataOf(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var resp struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("respons bukan JSON objek: %v: %s", err, w.Body)
	}
	return resp.Data
}

func TestHTTP_PublicList(t *testing.T) {
	e := newEnv(t)

	w := e.do("GET", "/api/poskos", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	body := w.Body.String()
	if !strings.Contains(body, "Posko A") || !strings.Contains(body, "Posko B") {
		t.Errorf("kedua posko harus tampil: %s", body)
	}
	if strings.Contains(body, "join_token") || strings.Contains(body, "rahasia") {
		t.Errorf("daftar publik tidak boleh memuat join_token: %s", body)
	}

	w = e.do("GET", "/api/poskos?area=raung", "", "")
	if strings.Contains(w.Body.String(), "Posko B") || !strings.Contains(w.Body.String(), "Posko A") {
		t.Errorf("filter area salah: %s", w.Body)
	}

	if w = e.do("GET", "/api/poskos?area=../etc", "", ""); w.Code != http.StatusBadRequest {
		t.Errorf("area tidak valid: diharapkan 400, dapat %d", w.Code)
	}

	// wilayah tanpa posko -> daftar kosong, bukan null
	w = e.do("GET", "/api/poskos?area=tidak-ada", "", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"data":[]`) {
		t.Errorf("wilayah kosong harus []: %d %s", w.Code, w.Body)
	}
}

func TestHTTP_HanyaKoordinator(t *testing.T) {
	e := newEnv(t)
	volunteer := e.token(t, 3, 1, platform.RoleVolunteer)

	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/api/coordinator/posko", ""},
		{"PATCH", "/api/coordinator/posko", `{"name":"X"}`},
		{"POST", "/api/coordinator/posko/join-token", ""},
	} {
		if w := e.do(tc.method, tc.path, tc.body, ""); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s tanpa token: diharapkan 401, dapat %d", tc.method, tc.path, w.Code)
		}
		if w := e.do(tc.method, tc.path, tc.body, volunteer); w.Code != http.StatusForbidden {
			t.Errorf("%s %s sebagai relawan: diharapkan 403, dapat %d", tc.method, tc.path, w.Code)
		}
	}
	if e.repo.poskos[1].Name != "Posko A" {
		t.Error("data tidak boleh berubah oleh permintaan yang ditolak")
	}
}

// Kriteria "selesai kalau" langkah 4.
func TestHTTP_KoordinatorATidakBisaMengubahPoskoB(t *testing.T) {
	e := newEnv(t)
	tokB := e.token(t, 2, 2, platform.RoleCoordinator)

	// B mengubah posko miliknya: hanya posko 2 yang berubah.
	w := e.do("PATCH", "/api/coordinator/posko", `{"name":"Posko B Baru","operational_status":"closed"}`, tokB)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if e.repo.poskos[2].Name != "Posko B Baru" || e.repo.poskos[2].OperationalStatus != "closed" {
		t.Error("posko B harus berubah")
	}
	if e.repo.poskos[1].Name != "Posko A" || e.repo.poskos[1].OperationalStatus != "open" {
		t.Error("posko A tidak boleh berubah")
	}

	// B mencoba menunjuk posko A lewat isi permintaan: ditolak (field tak dikenal).
	for _, body := range []string{`{"id":1,"name":"Dibajak"}`, `{"posko_id":1,"name":"Dibajak"}`} {
		if w = e.do("PATCH", "/api/coordinator/posko", body, tokB); w.Code != http.StatusBadRequest {
			t.Errorf("%s: diharapkan 400, dapat %d", body, w.Code)
		}
	}
	if e.repo.poskos[1].Name != "Posko A" {
		t.Error("posko A tidak boleh berubah")
	}

	// GET milik B hanya mengembalikan posko B, lengkap dengan join_token-nya sendiri.
	w = e.do("GET", "/api/coordinator/posko", "", tokB)
	d := dataOf(t, w)
	if d["name"] != "Posko B Baru" || d["join_token"] != "tokenB-rahasia" {
		t.Errorf("GET milik B salah: %v", d)
	}
}

func TestHTTP_RegenerateJoinToken(t *testing.T) {
	e := newEnv(t)
	tokA := e.token(t, 1, 1, platform.RoleCoordinator)

	w := e.do("POST", "/api/coordinator/posko/join-token", "", tokA)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control harus no-store, dapat %q", got)
	}
	newTok, _ := dataOf(t, w)["join_token"].(string)
	if len(newTok) != 48 || newTok == "tokenA-rahasia" {
		t.Fatalf("token baru tidak valid: %q", newTok)
	}
	if e.repo.poskos[2].JoinToken != "tokenB-rahasia" {
		t.Error("token posko B tidak boleh berubah")
	}

	w = e.do("GET", "/api/coordinator/posko", "", tokA)
	if dataOf(t, w)["join_token"] != newTok {
		t.Error("GET harus menampilkan token terbaru")
	}
}

func TestHTTP_UpdateValidation(t *testing.T) {
	e := newEnv(t)
	tokA := e.token(t, 1, 1, platform.RoleCoordinator)

	w := e.do("PATCH", "/api/coordinator/posko", `{}`, tokA)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"body"`) {
		t.Errorf("body kosong: diharapkan 422 memuat body, dapat %d %s", w.Code, w.Body)
	}
	w = e.do("PATCH", "/api/coordinator/posko", `{"operational_status":"terbuka"}`, tokA)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"operational_status"`) {
		t.Errorf("status salah: diharapkan 422 memuat operational_status, dapat %d %s", w.Code, w.Body)
	}
	if w = e.do("PATCH", "/api/coordinator/posko", `{`, tokA); w.Code != http.StatusBadRequest {
		t.Errorf("JSON rusak: diharapkan 400, dapat %d", w.Code)
	}
}

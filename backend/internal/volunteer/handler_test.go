package volunteer

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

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
	NewHandler(NewService(repo, Options{BcryptCost: bcrypt.MinCost})).Routes(r.Group("/api"), tokens)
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

func regBody(token, email string) string {
	b, _ := json.Marshal(map[string]string{
		"join_token": token, "name": "Siti Aminah", "email": email,
		"phone": "081234567890", "password": "rahasia-123", "skill": "logistics",
	})
	return string(b)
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

func errCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var resp struct {
		Error struct {
			Code   string            `json:"code"`
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("respons bukan JSON: %v: %s", err, w.Body)
	}
	return resp.Error.Code
}

func path(id int64, action string) string {
	return "/api/coordinator/volunteers/" + strconv.FormatInt(id, 10) + "/" + action
}

// ---- pendaftaran ----

func TestHTTP_Register(t *testing.T) {
	e := newEnv(t)
	w := e.do("POST", "/api/auth/register/volunteer", regBody(tokA, "siti@example.com"), "")
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	d := dataOf(t, w)
	if d["status"] != "pending" {
		t.Errorf("status harus pending: %v", d)
	}
	if posko, _ := d["posko"].(map[string]any); posko["name"] != "Posko A" {
		t.Errorf("respons harus memuat nama posko: %v", d)
	}
	body := w.Body.String()
	for _, bad := range []string{"token", "password", "hash", "rahasia-123", "siti@example.com"} {
		if strings.Contains(strings.ToLower(body), bad) {
			t.Errorf("respons pendaftaran tidak boleh memuat %q: %s", bad, body)
		}
	}
	if len(e.repo.vols) != 1 {
		t.Errorf("harus ada 1 relawan tersimpan, dapat %d", len(e.repo.vols))
	}
}

func TestHTTP_Register_TidakBisaMenyuntikRoleAtauStatus(t *testing.T) {
	e := newEnv(t)
	for _, extra := range []string{`"role":"coordinator"`, `"status":"verified"`, `"posko_id":2`, `"assigned_role":"medical"`} {
		body := strings.TrimSuffix(regBody(tokA, "x@example.com"), "}") + "," + extra + "}"
		if w := e.do("POST", "/api/auth/register/volunteer", body, ""); w.Code != http.StatusBadRequest {
			t.Errorf("%s: diharapkan 400, dapat %d", extra, w.Code)
		}
	}
	if len(e.repo.vols) != 0 {
		t.Error("tidak boleh ada akun yang dibuat")
	}
}

func TestHTTP_Register_Galat(t *testing.T) {
	e := newEnv(t)

	w := e.do("POST", "/api/auth/register/volunteer", regBody(strings.Repeat("c3", 24), "a@example.com"), "")
	if w.Code != http.StatusForbidden || errCode(t, w) != "invalid_join_token" {
		t.Errorf("token tidak terdaftar: %d %s", w.Code, w.Body)
	}

	w = e.do("POST", "/api/auth/register/volunteer", regBody(tokA, "bukan-email"), "")
	if w.Code != http.StatusUnprocessableEntity || errCode(t, w) != "validation_failed" || !strings.Contains(w.Body.String(), `"email"`) {
		t.Errorf("validasi: %d %s", w.Code, w.Body)
	}

	e.do("POST", "/api/auth/register/volunteer", regBody(tokA, "dobel@example.com"), "")
	w = e.do("POST", "/api/auth/register/volunteer", regBody(tokA, "dobel@example.com"), "")
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "sudah terdaftar") {
		t.Errorf("email dobel: %d %s", w.Code, w.Body)
	}

	// env baru: limiter pendaftaran per IP (burst 5) sudah terpakai di atas
	e = newEnv(t)
	for _, body := range []string{"", "{", "[]", regBody(tokA, "z@example.com") + `{}`} {
		if w := e.do("POST", "/api/auth/register/volunteer", body, ""); w.Code != http.StatusBadRequest {
			t.Errorf("body %q: diharapkan 400, dapat %d", body, w.Code)
		}
	}
}

func TestHTTP_Register_RateLimit(t *testing.T) {
	e := newEnv(t)
	var limited bool
	for i := 0; i < 10; i++ {
		email := "spam" + strconv.Itoa(i) + "@example.com"
		if w := e.do("POST", "/api/auth/register/volunteer", regBody(tokA, email), ""); w.Code == http.StatusTooManyRequests {
			limited = true
			if w.Header().Get("Retry-After") == "" {
				t.Error("429 harus menyertakan Retry-After")
			}
			break
		}
	}
	if !limited {
		t.Error("pendaftaran beruntun dari satu IP harus kena rate limit")
	}
	if n := len(e.repo.vols); n > 5 {
		t.Errorf("paling banyak 5 pendaftaran lolos (burst), dapat %d", n)
	}
}

// ---- hanya koordinator ----

func TestHTTP_HanyaKoordinator(t *testing.T) {
	e := newEnv(t)
	relawan := e.token(t, 3, 1, platform.RoleVolunteer)

	for _, tc := range []struct{ method, path string }{
		{"GET", "/api/coordinator/volunteers"},
		{"POST", path(1, "approve")},
		{"POST", path(1, "reject")},
	} {
		if w := e.do(tc.method, tc.path, "", ""); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s tanpa token: diharapkan 401, dapat %d", tc.method, tc.path, w.Code)
		}
		if w := e.do(tc.method, tc.path, "", "token-ngawur"); w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s token ngawur: diharapkan 401, dapat %d", tc.method, tc.path, w.Code)
		}
		if w := e.do(tc.method, tc.path, "", relawan); w.Code != http.StatusForbidden {
			t.Errorf("%s %s role relawan: diharapkan 403, dapat %d", tc.method, tc.path, w.Code)
		}
	}
}

// ---- daftar, setujui, tolak ----

func TestHTTP_ListApproveReject(t *testing.T) {
	e := newEnv(t)
	coordA := e.token(t, 1, 1, platform.RoleCoordinator)
	coordB := e.token(t, 2, 2, platform.RoleCoordinator)

	// daftar kosong harus [] (bukan null)
	w := e.do("GET", "/api/coordinator/volunteers", "", coordA)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"data":[]`) {
		t.Fatalf("daftar kosong harus []: %d %s", w.Code, w.Body)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("daftar relawan harus no-store")
	}

	e.do("POST", "/api/auth/register/volunteer", regBody(tokA, "a@example.com"), "")
	e.do("POST", "/api/auth/register/volunteer", regBody(tokA, "b@example.com"), "")
	e.do("POST", "/api/auth/register/volunteer", regBody(tokB, "c@example.com"), "")
	var idA1, idA2, idB int64
	for id, v := range e.repo.vols {
		switch v.Email {
		case "a@example.com":
			idA1 = id
		case "b@example.com":
			idA2 = id
		case "c@example.com":
			idB = id
		}
	}

	// koordinator A hanya melihat pendaftar posko A
	w = e.do("GET", "/api/coordinator/volunteers?status=pending", "", coordA)
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "a@example.com") || !strings.Contains(body, "b@example.com") || strings.Contains(body, "c@example.com") {
		t.Fatalf("daftar posko A salah: %d %s", w.Code, body)
	}
	for _, bad := range []string{"password", "hash"} {
		if strings.Contains(body, bad) {
			t.Errorf("daftar tidak boleh memuat %q", bad)
		}
	}
	if w := e.do("GET", "/api/coordinator/volunteers?status=hacker", "", coordA); w.Code != http.StatusBadRequest {
		t.Errorf("status tidak valid: diharapkan 400, dapat %d", w.Code)
	}

	// koordinator A tidak bisa menyentuh relawan posko B (404, bukan 403/409)
	for _, action := range []string{"approve", "reject"} {
		if w := e.do("POST", path(idB, action), "", coordA); w.Code != http.StatusNotFound {
			t.Errorf("%s lintas posko: diharapkan 404, dapat %d", action, w.Code)
		}
	}
	if e.repo.vols[idB].Status != StatusPending {
		t.Fatal("relawan posko B tidak boleh berubah")
	}
	// koordinator B memang berhak atas relawan posko B
	if w := e.do("POST", path(idB, "approve"), "", coordB); w.Code != http.StatusOK {
		t.Fatalf("koordinator B approve relawan posko B: %d %s", w.Code, w.Body)
	}

	// approve tanpa body: peran = keahlian
	w = e.do("POST", path(idA1, "approve"), "", coordA)
	if w.Code != http.StatusOK || dataOf(t, w)["status"] != "verified" || dataOf(t, w)["assigned_role"] != "logistics" {
		t.Fatalf("approve: %d %s", w.Code, w.Body)
	}
	// approve kedua kali -> 409
	if w := e.do("POST", path(idA1, "approve"), "", coordA); w.Code != http.StatusConflict {
		t.Errorf("approve ulang: diharapkan 409, dapat %d", w.Code)
	}
	// tolak
	w = e.do("POST", path(idA2, "reject"), "", coordA)
	if w.Code != http.StatusOK || dataOf(t, w)["status"] != "rejected" {
		t.Fatalf("reject: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", path(idA2, "approve"), "", coordA); w.Code != http.StatusConflict {
		t.Errorf("approve setelah ditolak: diharapkan 409, dapat %d", w.Code)
	}
	if w := e.do("GET", "/api/coordinator/volunteers?status=pending", "", coordA); !strings.Contains(w.Body.String(), `"data":[]`) {
		t.Errorf("tidak ada lagi yang pending: %s", w.Body)
	}
}

func TestHTTP_Approve_DenganPeran(t *testing.T) {
	e := newEnv(t)
	coordA := e.token(t, 1, 1, platform.RoleCoordinator)
	e.do("POST", "/api/auth/register/volunteer", regBody(tokA, "a@example.com"), "")
	var id int64
	for i := range e.repo.vols {
		id = i
	}

	w := e.do("POST", path(id, "approve"), `{"assigned_role":"admin"}`, coordA)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("peran tidak valid: diharapkan 422, dapat %d: %s", w.Code, w.Body)
	}
	if w := e.do("POST", path(id, "approve"), `{"assigned_role":"medical","status":"verified"}`, coordA); w.Code != http.StatusBadRequest {
		t.Errorf("field tambahan: diharapkan 400, dapat %d", w.Code)
	}
	w = e.do("POST", path(id, "approve"), `{"assigned_role":"medical"}`, coordA)
	if w.Code != http.StatusOK || dataOf(t, w)["assigned_role"] != "medical" {
		t.Errorf("approve dengan peran: %d %s", w.Code, w.Body)
	}
}

func TestHTTP_IdTidakValid(t *testing.T) {
	e := newEnv(t)
	coordA := e.token(t, 1, 1, platform.RoleCoordinator)
	for _, id := range []string{"abc", "0", "-1", "1.5", "99999999999999999999"} {
		for _, action := range []string{"approve", "reject"} {
			if w := e.do("POST", "/api/coordinator/volunteers/"+id+"/"+action, "", coordA); w.Code != http.StatusBadRequest {
				t.Errorf("id %q %s: diharapkan 400, dapat %d", id, action, w.Code)
			}
		}
	}
	if w := e.do("POST", path(999, "approve"), "", coordA); w.Code != http.StatusNotFound {
		t.Errorf("id tidak ada: diharapkan 404, dapat %d", w.Code)
	}
}

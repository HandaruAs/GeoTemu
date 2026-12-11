package user

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"geotemu/backend/internal/platform"
)

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	tokens, err := platform.NewTokenManager(strings.Repeat("s", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(newFakeRepo(), tokens, Options{BcryptCost: bcrypt.MinCost})
	if err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	NewHandler(svc).Routes(r.Group("/api"), tokens)
	return r
}

func doJSON(r *gin.Engine, method, path, body, bearer string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

const registerBody = `{
  "name": "Budi Santoso", "email": "budi@example.com", "phone": "081234567890",
  "password": "rahasia-123", "area": "raung",
  "posko": {"name": "Posko Utama", "address": "Jl. Raya No. 1", "lat": -8.1195, "lng": 113.972}
}`

type sessionResp struct {
	Data struct {
		Token string `json:"token"`
		User  struct {
			Role   string `json:"role"`
			Status string `json:"status"`
		} `json:"user"`
		Posko struct {
			Area string `json:"area"`
		} `json:"posko"`
	} `json:"data"`
}

func TestHTTP_RegisterLoginMe(t *testing.T) {
	r := newTestRouter(t)

	w := doJSON(r, "POST", "/api/auth/register/coordinator", registerBody, "")
	if w.Code != http.StatusCreated {
		t.Fatalf("register: status %d, body %s", w.Code, w.Body)
	}
	var reg sessionResp
	if err := json.Unmarshal(w.Body.Bytes(), &reg); err != nil || reg.Data.Token == "" {
		t.Fatalf("register: token kosong (%v): %s", err, w.Body)
	}
	if reg.Data.User.Role != "coordinator" || reg.Data.Posko.Area != "raung" {
		t.Errorf("isi respons register salah: %s", w.Body)
	}
	if strings.Contains(w.Body.String(), "password") || strings.Contains(w.Body.String(), "join_token") {
		t.Errorf("respons tidak boleh memuat hash/kata sandi/join_token: %s", w.Body)
	}

	w = doJSON(r, "POST", "/api/auth/login", `{"email":"BUDI@example.com","password":"rahasia-123"}`, "")
	if w.Code != http.StatusOK {
		t.Fatalf("login: status %d, body %s", w.Code, w.Body)
	}
	var login sessionResp
	_ = json.Unmarshal(w.Body.Bytes(), &login)

	if w = doJSON(r, "GET", "/api/me", "", login.Data.Token); w.Code != http.StatusOK {
		t.Fatalf("me dengan token: status %d, body %s", w.Code, w.Body)
	}
}

func TestHTTP_MeTanpaTokenDitolak(t *testing.T) {
	r := newTestRouter(t)
	if w := doJSON(r, "GET", "/api/me", "", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("tanpa token: diharapkan 401, dapat %d", w.Code)
	}
	if w := doJSON(r, "GET", "/api/me", "", "token-ngawur"); w.Code != http.StatusUnauthorized {
		t.Errorf("token ngawur: diharapkan 401, dapat %d", w.Code)
	}
}

func TestHTTP_LoginSalah(t *testing.T) {
	r := newTestRouter(t)
	doJSON(r, "POST", "/api/auth/register/coordinator", registerBody, "")
	w := doJSON(r, "POST", "/api/auth/login", `{"email":"budi@example.com","password":"salah-salah"}`, "")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("sandi salah: diharapkan 401, dapat %d", w.Code)
	}
}

func TestHTTP_RegisterValidasi(t *testing.T) {
	r := newTestRouter(t)

	// field tidak dikenal ditolak (mencegah mass-assignment seperti "role")
	w := doJSON(r, "POST", "/api/auth/register/coordinator",
		strings.Replace(registerBody, `"area"`, `"role": "admin", "area"`, 1), "")
	if w.Code != http.StatusBadRequest {
		t.Errorf("field tak dikenal: diharapkan 400, dapat %d", w.Code)
	}

	// JSON rusak
	if w = doJSON(r, "POST", "/api/auth/register/coordinator", `{`, ""); w.Code != http.StatusBadRequest {
		t.Errorf("JSON rusak: diharapkan 400, dapat %d", w.Code)
	}

	// validasi per kolom -> 422 dengan "fields"
	w = doJSON(r, "POST", "/api/auth/register/coordinator", strings.Replace(registerBody, "081234567890", "123", 1), "")
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"phone"`) {
		t.Errorf("telepon salah: diharapkan 422 memuat phone, dapat %d %s", w.Code, w.Body)
	}
}

func TestHTTP_EmailGanda(t *testing.T) {
	r := newTestRouter(t)
	doJSON(r, "POST", "/api/auth/register/coordinator", registerBody, "")
	w := doJSON(r, "POST", "/api/auth/register/coordinator", registerBody, "")
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"email"`) {
		t.Errorf("email ganda: diharapkan 422 memuat email, dapat %d %s", w.Code, w.Body)
	}
}

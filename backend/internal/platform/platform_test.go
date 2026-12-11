package platform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newManager(t *testing.T) *TokenManager {
	t.Helper()
	m, err := NewTokenManager(testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestNewTokenManagerRejectsWeakSecret(t *testing.T) {
	if _, err := NewTokenManager("pendek", time.Hour); err == nil {
		t.Fatal("secret pendek seharusnya ditolak")
	}
	if _, err := NewTokenManager(testSecret, 0); err == nil {
		t.Fatal("ttl 0 seharusnya ditolak")
	}
}

func TestIssueAndParse(t *testing.T) {
	m := newManager(t)
	tok, _, err := m.Issue(7, 3, RoleCoordinator)
	if err != nil {
		t.Fatal(err)
	}
	c, err := m.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != 7 || c.PoskoID != 3 || c.Role != RoleCoordinator {
		t.Fatalf("claims tidak sesuai: %+v", c)
	}
}

func TestParseRejectsBadTokens(t *testing.T) {
	m := newManager(t)

	// kedaluwarsa
	past := newManager(t)
	past.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, _, _ := past.Issue(1, 1, RoleVolunteer)
	if _, err := m.Parse(expired); err == nil {
		t.Error("token kedaluwarsa seharusnya ditolak")
	}

	// tanda tangan dari secret lain
	other, _ := NewTokenManager("ffffffffffffffffffffffffffffffff", time.Hour)
	forged, _, _ := other.Issue(1, 1, RoleCoordinator)
	if _, err := m.Parse(forged); err == nil {
		t.Error("token dengan secret lain seharusnya ditolak")
	}

	// algoritma "none"
	none := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
		UserID: 1, PoskoID: 1, Role: RoleCoordinator,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    jwtIssuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	noneStr, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := m.Parse(noneStr); err == nil {
		t.Error("token alg=none seharusnya ditolak")
	}

	// role tidak dikenal
	bad, _, _ := m.Issue(1, 1, "admin")
	if _, err := m.Parse(bad); err == nil {
		t.Error("role tidak dikenal seharusnya ditolak")
	}

	if _, err := m.Parse("bukan.token.sama-sekali"); err == nil {
		t.Error("token asal-asalan seharusnya ditolak")
	}
}

func testRouter(m *TokenManager) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/koordinator", Auth(m), RequireRole(RoleCoordinator), func(c *gin.Context) {
		u, _ := CurrentUser(c)
		OK(c, http.StatusOK, gin.H{"posko_id": u.PoskoID})
	})
	r.GET("/login", RateLimit(PerMinute(60), 2), func(c *gin.Context) {
		OK(c, http.StatusOK, "ok")
	})
	return r
}

func do(r *gin.Engine, path, auth, remote string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	if remote != "" {
		req.RemoteAddr = remote
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRoleMiddleware(t *testing.T) {
	m := newManager(t)
	r := testRouter(m)
	coord, _, _ := m.Issue(1, 5, RoleCoordinator)
	vol, _, _ := m.Issue(2, 5, RoleVolunteer)

	cases := []struct {
		name, auth string
		want       int
	}{
		{"tanpa header", "", http.StatusUnauthorized},
		{"skema salah", "Basic abc", http.StatusUnauthorized},
		{"token kosong", "Bearer ", http.StatusUnauthorized},
		{"token rusak", "Bearer xxx", http.StatusUnauthorized},
		{"relawan ke rute koordinator", "Bearer " + vol, http.StatusForbidden},
		{"koordinator", "Bearer " + coord, http.StatusOK},
		{"skema huruf kecil", "bearer " + coord, http.StatusOK},
	}
	for _, tc := range cases {
		if got := do(r, "/koordinator", tc.auth, "").Code; got != tc.want {
			t.Errorf("%s: dapat %d, harusnya %d", tc.name, got, tc.want)
		}
	}
}

func TestErrorBodyFormat(t *testing.T) {
	r := testRouter(newManager(t))
	w := do(r, "/koordinator", "", "")
	if !strings.Contains(w.Body.String(), `"error":{"code":"unauthorized"`) {
		t.Errorf("format error tidak sesuai: %s", w.Body.String())
	}
}

func TestRateLimit(t *testing.T) {
	r := testRouter(newManager(t))
	for i := 0; i < 2; i++ {
		if got := do(r, "/login", "", "1.2.3.4:1000").Code; got != http.StatusOK {
			t.Fatalf("permintaan %d harusnya lolos, dapat %d", i+1, got)
		}
	}
	w := do(r, "/login", "", "1.2.3.4:1000")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("permintaan ke-3 harusnya 429, dapat %d", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Error("header Retry-After kosong")
	}
	if got := do(r, "/login", "", "5.6.7.8:1000").Code; got != http.StatusOK {
		t.Errorf("IP lain tidak boleh ikut terblokir, dapat %d", got)
	}
}

package magma

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type httpEnv struct {
	r     *gin.Engine
	svc   *Service
	fc    *fakeClient
	clock *fakeClock
}

func newHTTPEnv(t *testing.T, refresh bool) *httpEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	svc, fc, clock := newTestService(t)
	if refresh {
		svc.Refresh(context.Background())
	}
	r := gin.New()
	NewHandler(svc).Routes(r.Group("/api"))
	return &httpEnv{r: r, svc: svc, fc: fc, clock: clock}
}

func (e *httpEnv) get(path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func TestHTTP_BelumAdaData503(t *testing.T) {
	e := newHTTPEnv(t, false)
	for _, p := range []string{"/api/magma/latest", "/api/magma/levels", "/api/magma/areas/raung"} {
		w := e.get(p)
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "magma_unavailable") {
			t.Errorf("%s: diharapkan 503 magma_unavailable, dapat %d %s", p, w.Code, w.Body)
		}
	}
}

func TestHTTP_LatestMemuatSumberWaktuDanKeterangan(t *testing.T) {
	e := newHTTPEnv(t, true)
	w := e.get("/api/magma/latest")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	body := w.Body.String()
	for _, want := range []string{
		"MAGMA Indonesia, PVMBG", "bukan kanal peringatan resmi PVMBG",
		`"fetched_at"`, `"stale":false`, "Level III (Siaga)", "Gempa Bumi Tektonik",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("respons harus memuat %q: %s", want, body)
		}
	}
	for _, bad := range []string{"<p", "<b>", "<i>", "javascript:", "style="} {
		if strings.Contains(body, bad) {
			t.Errorf("respons tidak boleh memuat %q", bad)
		}
	}
	if regexp.MustCompile(`(?i)\baman\b`).MatchString(body) {
		t.Error("teks buatan tidak boleh menyatakan area aman")
	}
}

func TestHTTP_LevelsDanArea(t *testing.T) {
	e := newHTTPEnv(t, true)

	if w := e.get("/api/magma/levels"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Level III (Siaga)") {
		t.Errorf("levels: %d %s", w.Code, w.Body)
	}

	w := e.get("/api/magma/areas/raung")
	if w.Code != http.StatusOK {
		t.Fatalf("area raung: %d %s", w.Code, w.Body)
	}
	for _, want := range []string{"Level I (Normal)", "ven-rau-baru", `"code":"RAU"`, "MAGMA Indonesia, PVMBG"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("area raung harus memuat %q: %s", want, w.Body)
		}
	}

	if w := e.get("/api/magma/areas/tidak-ada"); w.Code != http.StatusNotFound {
		t.Errorf("slug tak dikenal: diharapkan 404, dapat %d", w.Code)
	}
}

func TestHTTP_DataLamaBertandaKedaluwarsa(t *testing.T) {
	e := newHTTPEnv(t, true)
	e.clock.Advance(20 * time.Minute)

	w := e.get("/api/magma/areas/semeru")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"stale":true`) || strings.Contains(w.Body.String(), `"stale":false`) {
		t.Errorf("data 20 menit harus stale semua: %d %s", w.Code, w.Body)
	}
}

// Skenario "MAGMA mati": data lama tetap dilayani, bertanda stale, dengan waktu ambil lama.
func TestHTTP_MagmaMatiDataLamaTetapTampilBerstale(t *testing.T) {
	e := newHTTPEnv(t, true)
	first, _ := e.svc.LatestEruption()

	e.clock.Advance(30 * time.Minute)
	for k := range e.fc.resp {
		e.fc.err[k] = errors.New("MAGMA mati")
	}
	e.svc.Refresh(context.Background())

	w := e.get("/api/magma/latest")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	body := w.Body.String()
	if !strings.Contains(body, `"stale":true`) || strings.Contains(body, `"stale":false`) {
		t.Errorf("semua dataset harus stale: %s", body)
	}
	if !strings.Contains(body, first.FetchedAt.UTC().Format(time.RFC3339)) {
		t.Errorf("waktu ambil lama harus tetap tampil: %s", body)
	}
}

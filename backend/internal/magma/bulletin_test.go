package magma

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

const statusDateJSON = `{"latest":[{"level":3,"status":"Level III (Siaga) · teks asli MAGMA","jumlah":1,` +
	`"daftar_gunungapi":[{"name":"Semeru","date":"2026-12-01"}]}]}`

const varJSON = `{"data":[{"gunung_api":{"code":"SMR","status":3,` +
	`"koordinat":{"latitude":-8.1077,"longitude":112.9223}},` +
	`"laporan_terakhir":{"noticenumber":"UJI/1","tanggal":"2026-12-12",` +
	`"rekomendasi":"<p>Rekomendasi</p><ul><li>Jangan mendekat</li></ul>"}}]}`

const zoneJSON = `{"data":{"volcano":{"namobj":"Semeru","remark":"<p>Zona bahaya</p>","indga":3}}}`

type bulletinBody struct {
	Data struct {
		Kind        string `json:"kind"`
		Status      string `json:"status"`
		Rekomendasi string `json:"rekomendasi"`
		ReportDate  string `json:"reportDate"`
		FetchedAt   string `json:"fetchedAt"`
		Stale       bool   `json:"stale"`
	} `json:"data"`
	Meta Meta `json:"meta"`
}

func bulletinRouter(baseURL, token, tokenFile string) *gin.Engine {
	h := &handler{
		baseURL: baseURL, token: token, tokenFile: tokenFile,
		refresh: time.Minute, staleAfter: 15 * time.Minute,
		http:  http.DefaultClient,
		cache: make(map[string]entry),
	}
	r := gin.New()
	r.Group("/api").GET("/magma/bulletin/:area", h.get)
	return r
}

func getBulletin(t *testing.T, r *gin.Engine, area string) (int, bulletinBody) {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/magma/bulletin/"+area, nil)
	r.ServeHTTP(w, req)
	var body bulletinBody
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("respons tidak terbaca: %v", err)
		}
	}
	return w.Code, body
}

func TestBulletinUsesVerbatimStatusAndMeta(t *testing.T) {
	magma := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/status-date"):
			_, _ = w.Write([]byte(statusDateJSON))
		case strings.HasSuffix(r.URL.Path, "/var/SMR"):
			_, _ = w.Write([]byte(varJSON))
		default:
			t.Errorf("jalur MAGMA tak terduga: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer magma.Close()

	code, body := getBulletin(t, bulletinRouter(magma.URL, "token-uji", ""), "semeru")
	if code != http.StatusOK {
		t.Fatalf("status HTTP: %d", code)
	}
	if body.Data.Kind != "report" {
		t.Errorf("kind: %q", body.Data.Kind)
	}
	if want := "Level III (Siaga) · teks asli MAGMA"; body.Data.Status != want {
		t.Errorf("status harus persis dari MAGMA, dapat %q", body.Data.Status)
	}
	if strings.Contains(body.Data.Rekomendasi, "<") || !strings.Contains(body.Data.Rekomendasi, "Jangan mendekat") {
		t.Errorf("rekomendasi harus teks biasa: %q", body.Data.Rekomendasi)
	}
	if body.Meta.Source != SourceLabel || body.Meta.Disclaimer != Disclaimer {
		t.Errorf("meta sumber/disclaimer hilang: %+v", body.Meta)
	}
	if _, err := time.Parse(time.RFC3339, body.Data.FetchedAt); err != nil {
		t.Errorf("fetchedAt bukan RFC3339: %q", body.Data.FetchedAt)
	}
	if strings.Contains(body.Data.FetchedAt, ".") {
		t.Errorf("fetchedAt masih berpecahan detik: %q", body.Data.FetchedAt)
	}
}

func TestBulletinZoneFallbackIsPlainText(t *testing.T) {
	magma := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/public/geohazard/my-location") {
			t.Errorf("jalur MAGMA tak terduga: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(zoneJSON))
	}))
	defer magma.Close()

	code, body := getBulletin(t, bulletinRouter(magma.URL, "", "berkas-token-tidak-ada"), "semeru")
	if code != http.StatusOK {
		t.Fatalf("status HTTP: %d", code)
	}
	if body.Data.Kind != "zone" || !strings.Contains(body.Data.Status, "KRB III") {
		t.Errorf("fallback zona salah: kind=%q status=%q", body.Data.Kind, body.Data.Status)
	}
	if strings.Contains(body.Data.Rekomendasi, "<") || !strings.Contains(body.Data.Rekomendasi, "Zona bahaya") {
		t.Errorf("keterangan zona harus teks biasa: %q", body.Data.Rekomendasi)
	}
	if body.Meta.Source != SourceLabel || body.Meta.Disclaimer != Disclaimer {
		t.Errorf("meta sumber/disclaimer hilang: %+v", body.Meta)
	}
}

func TestBulletinUnknownArea(t *testing.T) {
	code, _ := getBulletin(t, bulletinRouter("http://127.0.0.1:1", "", ""), "merapi")
	if code != http.StatusNotFound {
		t.Fatalf("status HTTP: %d", code)
	}
}

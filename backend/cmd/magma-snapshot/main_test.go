package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testToken = "token-rahasia-1234567890"

var fixedNow = time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)

type env struct {
	srv  *httptest.Server
	cfg  config
	dir  string
	hits *int32
}

// newEnv membuat server MAGMA palsu. override boleh mengganti jawaban per path
// (path lengkap dengan query) dengan status dan isi tertentu.
func newEnv(t *testing.T, override func(path string) (int, string, bool)) *env {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if r.Header.Get("Authorization") != "Bearer "+testToken {
			http.Error(w, `{"message":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		full := r.URL.RequestURI()
		if override != nil {
			if code, body, ok := override(full); ok {
				w.WriteHeader(code)
				_, _ = w.Write([]byte(body))
				return
			}
		}
		_, _ = w.Write([]byte(`{"path":"` + r.URL.Path + `","ok":true}`))
	}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "token")
	if err := os.WriteFile(tokenFile, []byte(testToken+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snapDir := filepath.Join(dir, "snapshots")
	return &env{
		srv: srv, dir: snapDir, hits: &hits,
		cfg: config{
			baseURL: srv.URL, tokenFile: tokenFile, dir: snapDir,
			codes: []string{"RAU", "SMR"}, now: func() time.Time { return fixedNow },
		},
	}
}

func TestPlan(t *testing.T) {
	eps, err := plan([]string{"RAU", "SMR"}, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 4+3*2 {
		t.Fatalf("diharapkan 10 permintaan, dapat %d", len(eps))
	}
	names := map[string]endpoint{}
	for _, e := range eps {
		if !strings.HasPrefix(e.Path, "/v2/") {
			t.Errorf("path %q harus diawali /v2/", e.Path)
		}
		if strings.Contains(e.Path, "latest") {
			t.Errorf("endpoint /latest (punya efek samping) tidak boleh dipakai: %s", e.Path)
		}
		names[e.Name] = e
	}
	ven := names["ven-RAU"].Path
	if !strings.Contains(ven, "code=RAU") || !strings.Contains(ven, "start_date=2026-06-12") || !strings.Contains(ven, "end_date=2026-12-12") {
		t.Errorf("rentang tanggal ven salah: %s", ven)
	}

	for _, bad := range []string{"rau", "RA/U", "RAU?x=1", "", "TOOLONGCODE"} {
		if _, err := plan([]string{bad}, fixedNow); err == nil {
			t.Errorf("kode %q seharusnya ditolak", bad)
		}
	}
}

func TestCheckBase(t *testing.T) {
	for _, ok := range []string{"https://vsi.esdm.go.id/data/api", "https://x.id/", "http://127.0.0.1:8080", "http://localhost:9"} {
		if _, err := checkBase(ok); err != nil {
			t.Errorf("%q seharusnya diterima: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "ftp://x.id", "http://vsi.esdm.go.id", "https://", "bukan url"} {
		if _, err := checkBase(bad); err == nil {
			t.Errorf("%q seharusnya ditolak", bad)
		}
	}
}

func TestRun_SimpanSemuaDenganMetadata(t *testing.T) {
	e := newEnv(t, nil)
	var out bytes.Buffer
	if err := run(context.Background(), e.cfg, &out); err != nil {
		t.Fatalf("run: %v\n%s", err, out.String())
	}

	files, _ := filepath.Glob(filepath.Join(e.dir, "*.json"))
	if len(files) != 10 {
		t.Fatalf("diharapkan 10 berkas, dapat %d", len(files))
	}
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		if strings.Contains(string(raw), testToken) {
			t.Errorf("%s memuat token", f)
		}
		var s snapshot
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatalf("%s bukan JSON valid: %v", f, err)
		}
		if s.Name+".json" != filepath.Base(f) || s.Source == "" || s.Status != 200 || !json.Valid(s.Body) {
			t.Errorf("%s: metadata tidak lengkap: %+v", f, s)
		}
		if _, err := time.Parse(time.RFC3339, s.FetchedAt); err != nil || s.FetchedAt != "2026-12-12T15:00:00Z" {
			t.Errorf("%s: fetched_at salah: %q", f, s.FetchedAt)
		}
		if strings.Contains(s.Path, "token") || strings.Contains(s.Path, "secret") {
			t.Errorf("%s: path tidak boleh memuat kredensial: %s", f, s.Path)
		}
	}
	if strings.Contains(out.String(), testToken) {
		t.Error("keluaran layar tidak boleh memuat token")
	}
	if tmp, _ := filepath.Glob(filepath.Join(e.dir, "*.tmp")); len(tmp) != 0 {
		t.Errorf("berkas sementara tersisa: %v", tmp)
	}
}

func TestRun_TokenDitolakBerhentiDanBerkasLamaAman(t *testing.T) {
	e := newEnv(t, func(string) (int, string, bool) { return 401, `{"message":"expired"}`, true })
	if err := os.MkdirAll(e.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(e.dir, "volcano-list.json")
	if err := os.WriteFile(old, []byte(`{"lama":true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	err := run(context.Background(), e.cfg, &out)
	if !errors.Is(err, errAuth) {
		t.Fatalf("diharapkan errAuth, dapat %v", err)
	}
	if n := atomic.LoadInt32(e.hits); n != 1 {
		t.Errorf("harus berhenti setelah permintaan pertama, tetapi ada %d permintaan", n)
	}
	if b, _ := os.ReadFile(old); string(b) != `{"lama":true}` {
		t.Errorf("snapshot lama tidak boleh berubah: %s", b)
	}
}

func TestRun_429Berhenti(t *testing.T) {
	e := newEnv(t, func(string) (int, string, bool) { return 429, `{}`, true })
	if err := run(context.Background(), e.cfg, &bytes.Buffer{}); !errors.Is(err, errRateLimit) {
		t.Fatalf("diharapkan errRateLimit, dapat %v", err)
	}
	if n := atomic.LoadInt32(e.hits); n != 1 {
		t.Errorf("harus berhenti setelah 429, ada %d permintaan", n)
	}
}

func TestRun_SatuEndpointGagalYangLainTetapTersimpan(t *testing.T) {
	e := newEnv(t, func(p string) (int, string, bool) {
		if strings.HasPrefix(p, "/v2/volcano/var/RAU") {
			return 500, `oops`, true
		}
		if strings.HasPrefix(p, "/v2/ground-movement") {
			return 200, `<html>bukan json</html>`, true
		}
		return 0, "", false
	})
	if err := os.MkdirAll(e.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(e.dir, "var-RAU.json")
	if err := os.WriteFile(old, []byte(`{"lama":true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	err := run(context.Background(), e.cfg, &out)
	if err == nil || !strings.Contains(err.Error(), "2 berkas gagal") {
		t.Fatalf("diharapkan error ringkasan 2 berkas gagal, dapat %v", err)
	}
	if b, _ := os.ReadFile(old); string(b) != `{"lama":true}` {
		t.Errorf("snapshot lama harus dipertahankan saat gagal: %s", b)
	}
	if _, statErr := os.Stat(filepath.Join(e.dir, "ground-movement-list.json")); statErr == nil {
		t.Error("jawaban non-JSON tidak boleh disimpan")
	}
	// 8 berkas baru yang berhasil + var-RAU.json lama yang dipertahankan
	files, _ := filepath.Glob(filepath.Join(e.dir, "*.json"))
	if len(files) != 9 {
		t.Errorf("diharapkan 9 berkas, dapat %d", len(files))
	}
}

func TestRun_DryRunTidakMenghubungiMagma(t *testing.T) {
	e := newEnv(t, nil)
	e.cfg.dryRun = true
	e.cfg.tokenFile = filepath.Join(e.dir, "tidak-ada") // dry-run tidak boleh butuh token
	var out bytes.Buffer
	if err := run(context.Background(), e.cfg, &out); err != nil {
		t.Fatal(err)
	}
	if n := atomic.LoadInt32(e.hits); n != 0 {
		t.Errorf("dry-run tidak boleh mengirim permintaan, ada %d", n)
	}
	if !strings.Contains(out.String(), "10 permintaan") {
		t.Errorf("rencana tidak tercetak: %s", out.String())
	}
	if _, err := os.Stat(e.dir); err == nil {
		t.Error("dry-run tidak boleh membuat folder")
	}
}

func TestRun_TokenHilang(t *testing.T) {
	e := newEnv(t, nil)
	e.cfg.tokenFile = filepath.Join(t.TempDir(), "tidak-ada")
	err := run(context.Background(), e.cfg, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "magma-login") {
		t.Fatalf("pesan harus mengarahkan ke magma-login: %v", err)
	}
}

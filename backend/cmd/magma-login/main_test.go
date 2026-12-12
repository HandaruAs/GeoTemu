package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testSecret = "SECRET-RAHASIA-JANGAN-BOCOR"
	testToken  = "tok_0123456789abcdefghijklmnopqrstuvwxyz"
)

func testCfg(t *testing.T, base string) config {
	t.Helper()
	dir := t.TempDir()
	gitIgnoreCheck = func(string) error { return nil }
	return config{
		baseURL:     base,
		appID:       "app-123",
		secret:      testSecret,
		tokenFile:   filepath.Join(dir, ".magma_token"),
		stateFile:   filepath.Join(dir, ".magma_login.json"),
		minInterval: time.Hour,
	}
}

func fakeMagma(t *testing.T, status int, body string, hits *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			atomic.AddInt32(hits, 1)
		}
		if r.Method != http.MethodPost || r.URL.Path != "/login/stakeholder" {
			t.Errorf("permintaan salah: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("app_id") != "app-123" || q.Get("secret_key") != testSecret {
			t.Errorf("query kredensial salah: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func doLogin(cfg config, now time.Time, force bool) (string, error) {
	var out bytes.Buffer
	client := &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	err := login(context.Background(), &out, cfg, client, func() time.Time { return now }, force)
	return out.String(), err
}

func TestLoginBerbagaiBentukResponsMenyimpanToken(t *testing.T) {
	bodies := map[string]string{
		"datar":        `{"token":"` + testToken + `","days_remaining":3}`,
		"dalam data":   `{"data":{"token":"` + testToken + `","expired_at":"2026-12-14"}}`,
		"access_token": `{"status":"ok","result":{"access_token":"` + testToken + `"}}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			srv := fakeMagma(t, 200, body, nil)
			defer srv.Close()
			cfg := testCfg(t, srv.URL)

			out, err := doLogin(cfg, time.Now(), false)
			if err != nil {
				t.Fatalf("login gagal: %v\n%s", err, out)
			}
			got, _ := os.ReadFile(cfg.tokenFile)
			if string(got) != testToken {
				t.Fatalf("isi file token salah: %q", got)
			}
			if strings.Contains(out, testToken) || strings.Contains(out, testSecret) {
				t.Fatalf("token/secret bocor ke output:\n%s", out)
			}
			// Windows uses ACLs rather than POSIX permission bits.
			if fi, _ := os.Stat(cfg.tokenFile); runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
				t.Errorf("izin file token terlalu longgar: %v", fi.Mode())
			}
		})
	}
}

func TestOutputMenampilkanSisaMasaBerlakuTanpaTokenBocor(t *testing.T) {
	srv := fakeMagma(t, 200, `{"data":{"token":"`+testToken+`","days_remaining":3,"expired_at":"2026-12-14T00:00:00"}}`, nil)
	defer srv.Close()
	out, err := doLogin(testCfg(t, srv.URL), time.Now(), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"days_remaining: 3", "expired_at:", "token: teks ("} {
		if !strings.Contains(out, want) {
			t.Errorf("output tidak memuat %q:\n%s", want, out)
		}
	}
}

func TestTokenSudahAdaTidakLoginLagi(t *testing.T) {
	var hits int32
	srv := fakeMagma(t, 200, `{"token":"`+testToken+`"}`, &hits)
	defer srv.Close()
	cfg := testCfg(t, srv.URL)
	now := time.Now()

	if _, err := doLogin(cfg, now, false); err != nil {
		t.Fatal(err)
	}
	if _, err := doLogin(cfg, now.Add(2*time.Hour), false); err == nil {
		t.Fatal("harusnya menolak karena token sudah tersimpan")
	}
	if hits != 1 {
		t.Fatalf("server dipanggil %d kali, harusnya 1", hits)
	}
}

func TestBatasSatuKaliPerJamBerlakuJugaUntukForce(t *testing.T) {
	var hits int32
	srv := fakeMagma(t, 200, `{"token":"`+testToken+`"}`, &hits)
	defer srv.Close()
	cfg := testCfg(t, srv.URL)
	now := time.Now()

	if _, err := doLogin(cfg, now, false); err != nil {
		t.Fatal(err)
	}
	if _, err := doLogin(cfg, now.Add(10*time.Minute), true); err == nil || !strings.Contains(err.Error(), "1x per jam") {
		t.Fatalf("harusnya kena batas 1x per jam, dapat: %v", err)
	}
	if _, err := doLogin(cfg, now.Add(61*time.Minute), true); err != nil {
		t.Fatalf("setelah 61 menit dengan -force harusnya boleh: %v", err)
	}
	if hits != 2 {
		t.Fatalf("server dipanggil %d kali, harusnya 2", hits)
	}
}

func TestPercobaanGagalTetapDicatat(t *testing.T) {
	var hits int32
	srv := fakeMagma(t, 403, `{"message":"kredensial kedaluwarsa"}`, &hits)
	defer srv.Close()
	cfg := testCfg(t, srv.URL)
	now := time.Now()

	out, err := doLogin(cfg, now, false)
	if err == nil {
		t.Fatal("403 harusnya error")
	}
	if _, statErr := os.Stat(cfg.tokenFile); statErr == nil {
		t.Error("token tidak boleh tersimpan saat login gagal")
	}
	if !strings.Contains(out, "kredensial kedaluwarsa") {
		t.Errorf("pesan dari MAGMA tidak ditampilkan:\n%s", out)
	}
	if _, err := doLogin(cfg, now.Add(5*time.Minute), false); err == nil || hits != 1 {
		t.Fatalf("percobaan gagal harus tetap menghitung batas 1x/jam (hits=%d, err=%v)", hits, err)
	}
}

func TestTokenTidakDitemukanTapiResponsTersimpanLaluReparse(t *testing.T) {
	var hits int32
	srv := fakeMagma(t, 200, `{"hasil":{"kunci_aneh":"`+testToken+`"}}`, &hits)
	defer srv.Close()
	cfg := testCfg(t, srv.URL)

	if _, err := doLogin(cfg, time.Now(), false); err == nil {
		t.Fatal("harusnya error karena token tidak dikenali")
	}
	st, err := loadState(cfg.stateFile)
	if err != nil || !strings.Contains(string(st.Response), "kunci_aneh") {
		t.Fatalf("respons mentah harus tersimpan: %v", err)
	}

	// simulasi: kamus kunci diperluas, lalu -reparse tanpa login lagi
	tokenKeys = append(tokenKeys, "kunci_aneh")
	defer func() { tokenKeys = tokenKeys[:len(tokenKeys)-1] }()
	var out bytes.Buffer
	if err := reparseSaved(&out, cfg); err != nil {
		t.Fatalf("reparse gagal: %v", err)
	}
	if b, _ := os.ReadFile(cfg.tokenFile); string(b) != testToken {
		t.Fatalf("token hasil reparse salah: %q", b)
	}
	if hits != 1 {
		t.Fatalf("reparse tidak boleh menghubungi server (hits=%d)", hits)
	}
}

func TestErrorJaringanTidakMembocorkanSecret(t *testing.T) {
	srv := fakeMagma(t, 200, `{}`, nil)
	base := srv.URL
	srv.Close() // koneksi akan ditolak
	_, err := doLogin(testCfg(t, base), time.Now(), false)
	if err == nil {
		t.Fatal("harusnya error")
	}
	if strings.Contains(err.Error(), testSecret) || strings.Contains(err.Error(), "secret_key") {
		t.Fatalf("pesan error membocorkan kredensial: %v", err)
	}
}

func TestRedirectTidakDiikuti(t *testing.T) {
	var other int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&other, 1)
	}))
	defer target.Close()
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/curi?"+r.URL.RawQuery, http.StatusFound)
	}))
	defer redir.Close()

	if _, err := doLogin(testCfg(t, redir.URL), time.Now(), false); err == nil {
		t.Fatal("302 harusnya dianggap gagal")
	}
	if other != 0 {
		t.Fatal("redirect diikuti, kredensial terkirim ke host lain")
	}
}

func TestMenolakHTTPBukanLokal(t *testing.T) {
	cfg := testCfg(t, "http://vsi.esdm.go.id/data/api")
	if _, err := doLogin(cfg, time.Now(), false); err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("harusnya menolak http non-lokal: %v", err)
	}
}

func TestKredensialKosong(t *testing.T) {
	cfg := testCfg(t, "https://contoh.test")
	cfg.secret = ""
	if _, err := doLogin(cfg, time.Now(), false); err == nil || !strings.Contains(err.Error(), ".env") {
		t.Fatalf("harusnya meminta mengisi .env: %v", err)
	}
}

func TestMenolakBilaFileRahasiaBelumDiIgnore(t *testing.T) {
	srv := fakeMagma(t, 200, `{"token":"`+testToken+`"}`, nil)
	defer srv.Close()
	cfg := testCfg(t, srv.URL)
	gitIgnoreCheck = func(p string) error { return os.ErrPermission }
	if _, err := doLogin(cfg, time.Now(), false); err == nil {
		t.Fatal("harusnya menolak")
	}
	if _, err := loadState(cfg.stateFile); err == nil {
		t.Error("tidak boleh ada percobaan login yang dicatat bila pengecekan gitignore gagal")
	}
}

func TestStatusTanpaJaringan(t *testing.T) {
	cfg := testCfg(t, "https://contoh.test")
	var out bytes.Buffer
	if err := showStatus(&out, cfg, time.Now); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "belum ada") || !strings.Contains(out.String(), "belum pernah") {
		t.Errorf("status awal tidak sesuai:\n%s", out.String())
	}
	b, _ := json.Marshal(state{AttemptedAt: time.Now()})
	_ = os.WriteFile(cfg.stateFile, b, 0o600)
	out.Reset()
	_ = showStatus(&out, cfg, time.Now)
	if !strings.Contains(out.String(), "boleh dalam") {
		t.Errorf("harusnya menampilkan sisa waktu tunggu:\n%s", out.String())
	}
}

func TestKlienIPv4BisaMenjangkauServerLokal(t *testing.T) {
	var hits int32
	srv := fakeMagma(t, 200, `{"token":"`+testToken+`"}`, &hits)
	defer srv.Close()
	cfg := testCfg(t, srv.URL)

	var out bytes.Buffer
	err := login(context.Background(), &out, cfg, newClient(true), time.Now, false)
	if err != nil {
		t.Fatalf("login lewat klien IPv4 gagal: %v\n%s", err, out.String())
	}
	if hits != 1 {
		t.Fatalf("server dipanggil %d kali, harusnya 1", hits)
	}
}

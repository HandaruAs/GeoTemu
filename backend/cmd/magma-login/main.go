// Perintah magma-login: login ke API MAGMA SEKALI, lalu simpan token ke file
// yang di-gitignore. Token berlaku sampai kredensial dinonaktifkan, jadi cukup
// satu kali login; backend nanti hanya membaca file token itu.
//
// Pengaman:
//   - App ID dan Secret Key hanya dibaca dari .env / environment, tidak pernah dicetak.
//   - Login maksimal 1x per jam (aturan panitia). Waktu percobaan dicatat SEBELUM
//     permintaan dikirim, jadi percobaan yang gagal pun tetap dihitung.
//   - Respons mentah disimpan di .magma_login.json (gitignore) supaya bentuk
//     respons yang belum dikonfirmasi bisa diproses ulang tanpa login lagi (-reparse).
//   - Menolak berjalan bila file token/state belum di-gitignore.
//
// Pemakaian (dari folder backend):
//
//	go run ./cmd/magma-login            login lalu simpan token
//	go run ./cmd/magma-login -status    lihat status tanpa menghubungi MAGMA
//	go run ./cmd/magma-login -reparse   ambil token dari respons yang sudah tersimpan
//	go run ./cmd/magma-login -force     login ulang walau token sudah ada (tetap kena batas 1x/jam)
//
// Koneksi dipaksa lewat IPv4 secara bawaan (lihat newClient); matikan dengan -ipv4=false.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultBaseURL     = "https://vsi.esdm.go.id/data/api"
	defaultTokenFile   = ".magma_token"
	defaultStateFile   = ".magma_login.json"
	defaultMinInterval = 60 // menit
	maxBodyBytes       = 1 << 20
)

type config struct {
	baseURL     string
	appID       string
	secret      string
	tokenFile   string
	stateFile   string
	minInterval time.Duration
}

// state dicatat ke disk: kapan terakhir mencoba login dan apa responsnya.
type state struct {
	AttemptedAt time.Time       `json:"attempted_at"`
	StatusCode  int             `json:"status_code"`
	Response    json.RawMessage `json:"response,omitempty"`
}

// gitIgnoreCheck bisa diganti di test.
var gitIgnoreCheck = checkGitIgnored

func main() {
	status := flag.Bool("status", false, "tampilkan status tanpa menghubungi MAGMA")
	reparse := flag.Bool("reparse", false, "ambil token dari respons tersimpan, tanpa login")
	force := flag.Bool("force", false, "login ulang walau token sudah tersimpan")
	ipv4 := flag.Bool("ipv4", true, "paksa koneksi lewat IPv4 (-ipv4=false untuk mematikan)")
	flag.Parse()

	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	minutes, err := strconv.Atoi(getenv("MAGMA_LOGIN_MIN_INTERVAL_MINUTES", strconv.Itoa(defaultMinInterval)))
	if err != nil || minutes < defaultMinInterval {
		minutes = defaultMinInterval
	}
	cfg := config{
		baseURL:     strings.TrimRight(getenv("MAGMA_BASE_URL", defaultBaseURL), "/"),
		appID:       strings.TrimSpace(os.Getenv("MAGMA_APP_ID")),
		secret:      strings.TrimSpace(os.Getenv("MAGMA_SECRET_KEY")),
		tokenFile:   getenv("MAGMA_TOKEN_FILE", defaultTokenFile),
		stateFile:   defaultStateFile,
		minInterval: time.Duration(minutes) * time.Minute,
	}

	var runErr error
	switch {
	case *status:
		runErr = showStatus(os.Stdout, cfg, time.Now)
	case *reparse:
		runErr = reparseSaved(os.Stdout, cfg)
	default:
		runErr = login(context.Background(), os.Stdout, cfg, newClient(*ipv4), time.Now, *force)
	}
	if runErr != nil {
		fmt.Fprintln(os.Stderr, "GAGAL:", runErr)
		os.Exit(1)
	}
}

// newClient membuat klien HTTP untuk login. Dengan ipv4Only, koneksi dipaksa
// lewat IPv4: di jaringan IPv6/NAT64, koneksi ke vsi.esdm.go.id lewat IPv6
// terbukti diputus ("connection reset"), sedangkan IPv4 berjalan normal.
func newClient(ipv4Only bool) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if ipv4Only {
		d := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		tr.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, "tcp4", addr)
		}
	}
	return &http.Client{
		Timeout:   20 * time.Second,
		Transport: tr,
		// jangan ikuti redirect: kredensial ada di query string
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func login(ctx context.Context, w io.Writer, cfg config, client *http.Client, now func() time.Time, force bool) error {
	if cfg.appID == "" || cfg.secret == "" {
		return errors.New("MAGMA_APP_ID dan MAGMA_SECRET_KEY belum diisi di .env")
	}
	if err := checkBaseURL(cfg.baseURL); err != nil {
		return err
	}
	for _, p := range []string{cfg.tokenFile, cfg.stateFile} {
		if err := gitIgnoreCheck(p); err != nil {
			return err
		}
	}

	if !force {
		if b, err := os.ReadFile(cfg.tokenFile); err == nil && strings.TrimSpace(string(b)) != "" {
			return fmt.Errorf("token sudah tersimpan di %s. Login ulang tidak perlu; pakai -force bila benar-benar diperlukan", cfg.tokenFile)
		}
	}
	st, _ := loadState(cfg.stateFile)
	if wait := cfg.minInterval - now().Sub(st.AttemptedAt); !st.AttemptedAt.IsZero() && wait > 0 {
		return fmt.Errorf("batas login 1x per jam: tunggu %s lagi (percobaan terakhir %s)",
			wait.Round(time.Second), st.AttemptedAt.Local().Format("15:04:05"))
	}

	// Catat percobaan SEBELUM mengirim; percobaan gagal pun bisa dihitung panitia.
	st = state{AttemptedAt: now()}
	if err := saveFile(cfg.stateFile, mustJSON(st)); err != nil {
		return fmt.Errorf("tidak bisa menulis %s: %w", cfg.stateFile, err)
	}

	q := url.Values{}
	q.Set("app_id", cfg.appID)
	q.Set("secret_key", cfg.secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.baseURL+"/login/stakeholder?"+q.Encode(), nil)
	if err != nil {
		return errors.New("gagal menyusun permintaan login")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("permintaan ke MAGMA gagal: %s", sanitizeErr(err))
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return fmt.Errorf("gagal membaca respons: %s", sanitizeErr(err))
	}

	st.StatusCode = resp.StatusCode
	if json.Valid(body) {
		st.Response = json.RawMessage(body)
	}
	if err := saveFile(cfg.stateFile, mustJSON(st)); err != nil {
		return fmt.Errorf("tidak bisa menulis %s: %w", cfg.stateFile, err)
	}

	fmt.Fprintf(w, "Status HTTP: %d\n", resp.StatusCode)
	printResponse(w, st.Response)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return errors.New("login ditolak. Periksa App ID dan Secret Key, atau kredensial sudah kedaluwarsa/dicabut")
		case http.StatusTooManyRequests:
			return errors.New("kena batas permintaan login. Tunggu satu jam")
		}
		return fmt.Errorf("MAGMA membalas status %d", resp.StatusCode)
	}
	return saveTokenFrom(w, cfg, st.Response)
}

func reparseSaved(w io.Writer, cfg config) error {
	if err := gitIgnoreCheck(cfg.tokenFile); err != nil {
		return err
	}
	st, err := loadState(cfg.stateFile)
	if err != nil || len(st.Response) == 0 {
		return errors.New("belum ada respons login tersimpan; jalankan login dulu")
	}
	printResponse(w, st.Response)
	return saveTokenFrom(w, cfg, st.Response)
}

func saveTokenFrom(w io.Writer, cfg config, raw json.RawMessage) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return errors.New("respons login bukan JSON")
	}
	token := findToken(v, 0)
	if token == "" {
		return fmt.Errorf("token tidak ditemukan di respons. Struktur respons ada di atas dan respons mentah tersimpan di %s; jangan login ulang, cukup sesuaikan lalu jalankan -reparse", cfg.stateFile)
	}
	if err := saveFile(cfg.tokenFile, []byte(token)); err != nil {
		return fmt.Errorf("tidak bisa menulis %s: %w", cfg.tokenFile, err)
	}
	fmt.Fprintf(w, "OK: token (%d karakter) disimpan di %s\n", len(token), cfg.tokenFile)
	return nil
}

func showStatus(w io.Writer, cfg config, now func() time.Time) error {
	if fi, err := os.Stat(cfg.tokenFile); err == nil {
		fmt.Fprintf(w, "Token: ada di %s (%d byte, diubah %s)\n", cfg.tokenFile, fi.Size(), fi.ModTime().Local().Format("02 Jan 15:04:05"))
	} else {
		fmt.Fprintf(w, "Token: belum ada di %s\n", cfg.tokenFile)
	}
	st, err := loadState(cfg.stateFile)
	if err != nil || st.AttemptedAt.IsZero() {
		fmt.Fprintln(w, "Percobaan login: belum pernah")
		return nil
	}
	fmt.Fprintf(w, "Percobaan login terakhir: %s (HTTP %d)\n", st.AttemptedAt.Local().Format("02 Jan 15:04:05"), st.StatusCode)
	if wait := cfg.minInterval - now().Sub(st.AttemptedAt); wait > 0 {
		fmt.Fprintf(w, "Login berikutnya boleh dalam %s\n", wait.Round(time.Second))
	} else {
		fmt.Fprintln(w, "Login berikutnya: boleh")
	}
	return nil
}

// ---- pengurai respons ----

var tokenKeys = []string{"token", "access_token", "accessToken", "jwt", "bearer_token"}

// findToken mencari string token di respons; bentuk persisnya belum dikonfirmasi,
// jadi dicari di level atas lalu di objek bersarang (maks. 3 tingkat).
func findToken(v any, depth int) string {
	m, ok := v.(map[string]any)
	if !ok || depth > 3 {
		return ""
	}
	for _, k := range tokenKeys {
		if s, ok := m[k].(string); ok && len(strings.TrimSpace(s)) >= 20 {
			return strings.TrimSpace(s)
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if sub, ok := m[k].(map[string]any); ok {
			if t := findToken(sub, depth+1); t != "" {
				return t
			}
		}
	}
	return ""
}

// Nilai hanya dicetak untuk kunci yang aman; sisanya cukup jenis dan panjangnya,
// supaya token atau data rahasia tidak pernah muncul di terminal.
var safeKeys = map[string]bool{
	"days_remaining": true, "expired_at": true, "expires_at": true, "expires_in": true,
	"expired": true, "status": true, "success": true, "message": true, "code": true,
	"error": true, "token_type": true, "created_at": true,
}

func printResponse(w io.Writer, raw json.RawMessage) {
	if len(raw) == 0 {
		fmt.Fprintln(w, "Respons: (bukan JSON atau kosong)")
		return
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		fmt.Fprintln(w, "Respons: (bukan JSON)")
		return
	}
	fmt.Fprintln(w, "Struktur respons:")
	printValue(w, v, "  ", "")
}

func printValue(w io.Writer, v any, indent, key string) {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			switch sub := t[k].(type) {
			case map[string]any:
				fmt.Fprintf(w, "%s%s: {objek}\n", indent, k)
				printValue(w, sub, indent+"  ", k)
			default:
				fmt.Fprintf(w, "%s%s: %s\n", indent, k, describe(k, sub))
			}
		}
	default:
		fmt.Fprintf(w, "%s%s\n", indent, describe(key, v))
	}
}

func describe(key string, v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		if safeKeys[key] {
			if len(t) > 100 {
				t = t[:100] + "..."
			}
			return fmt.Sprintf("%q", t)
		}
		return fmt.Sprintf("teks (%d karakter)", len(t))
	case float64, bool:
		if safeKeys[key] {
			return fmt.Sprint(t)
		}
		if _, ok := t.(bool); ok {
			return "boolean"
		}
		return "angka"
	case []any:
		return fmt.Sprintf("daftar (%d item)", len(t))
	default:
		return "objek"
	}
}

// ---- util ----

func checkBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("MAGMA_BASE_URL tidak valid")
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" {
		if host := u.Hostname(); host == "localhost" || net.ParseIP(host).IsLoopback() {
			return nil // hanya untuk pengujian lokal
		}
	}
	return errors.New("MAGMA_BASE_URL harus https (kredensial dikirim lewat query string)")
}

// sanitizeErr membuang URL dari error net/http, karena URL memuat secret_key.
func sanitizeErr(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Sprintf("%s: %v", ue.Op, ue.Err)
	}
	return err.Error()
}

// checkGitIgnored menolak berjalan bila file rahasia akan ikut ter-commit.
// Hanya exit code 1 ("tidak di-ignore") yang dianggap masalah; bila git tidak
// ada atau bukan repo, pengecekan dilewati.
func checkGitIgnored(path string) error {
	dir := filepath.Dir(path)
	cmd := exec.Command("git", "check-ignore", "-q", filepath.Base(path))
	cmd.Dir = dir
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 1 {
		return fmt.Errorf("%s belum masuk .gitignore; tambahkan dulu agar tidak ter-commit", path)
	}
	return nil
}

func loadState(path string) (state, error) {
	var st state
	b, err := os.ReadFile(path)
	if err != nil {
		return st, err
	}
	return st, json.Unmarshal(b, &st)
}

func mustJSON(v any) []byte {
	b, _ := json.MarshalIndent(v, "", "  ")
	return b
}

// saveFile menulis lewat file sementara lalu rename, dengan izin 0600.
func saveFile(path string, data []byte) error {
	tmp := path + ".tmp.token" // sufiks .token sudah ada di .gitignore, jaga-jaga bila proses mati di tengah
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

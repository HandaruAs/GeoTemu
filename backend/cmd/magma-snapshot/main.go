// Perintah magma-snapshot: mengambil SEKALI JALAN jawaban API MAGMA yang dipakai
// GeoTemu, lalu menyimpannya sebagai berkas JSON di data/snapshots/.
//
// Kegunaan: kalau API MAGMA mati atau kunci kedaluwarsa, backend tetap bisa
// menampilkan data MAGMA terakhir yang ASLI, dengan penanda kedaluwarsa dan waktu
// pengambilannya (fetched_at). Data tidak boleh ditampilkan seolah-olah terbaru.
//
// Pemakaian (dari folder backend, setelah magma-login berhasil):
//
//	go run ./cmd/magma-snapshot -dry-run    lihat daftar permintaan, tanpa menghubungi MAGMA
//	go run ./cmd/magma-snapshot             ambil dan simpan semuanya
//	go run ./cmd/magma-snapshot -codes RAU,SMR,KRA   ganti daftar gunung api
//
// Pengaman:
//   - Token hanya dibaca dari file token (default .magma_token), dikirim lewat
//     header Authorization, dan tidak pernah dicetak atau ditulis ke snapshot.
//   - Berkas hanya ditimpa bila jawaban baru berstatus 200 DAN berupa JSON valid.
//     Snapshot lama yang bagus tidak pernah rusak oleh permintaan yang gagal.
//   - Berhenti seketika bila token ditolak (401/403) atau kena batas (429).
//   - Permintaan berurutan dengan jeda, bukan serentak.
//   - Tidak mengikuti redirect, supaya token tidak terkirim ke host lain.
//   - Hanya endpoint tanpa efek samping. Sengaja TIDAK memakai
//     ground-movement/latest, karena setiap panggilannya menambah hitungan
//     "dilihat" di MAGMA.
//
// Isi snapshot adalah data publik PVMBG, jadi aman di-commit.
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
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	defaultBaseURL   = "https://vsi.esdm.go.id/data/api"
	defaultTokenFile = ".magma_token"
	defaultDir       = "data/snapshots"
	defaultCodes     = "RAU,SMR" // Raung dan Semeru, sesuai tabel areas
	maxBodyBytes     = 8 << 20   // 8 MB per jawaban
	sourceLabel      = "MAGMA Indonesia - PVMBG (vsi.esdm.go.id)"
)

var (
	errAuth      = errors.New("token ditolak oleh MAGMA")
	errRateLimit = errors.New("MAGMA membatasi permintaan (429)")
	codeRe       = regexp.MustCompile(`^[A-Z]{2,5}$`)
)

type config struct {
	baseURL   string
	tokenFile string
	dir       string
	codes     []string
	only      string // bila diisi, hanya endpoint yang namanya memuat teks ini
	delay     time.Duration
	ipv4Only  bool
	dryRun    bool
	now       func() time.Time
}

type endpoint struct {
	Name string   // nama berkas tanpa .json
	Path string   // relatif terhadap baseURL, diawali "/"
	Alts []string // dicoba berurutan bila Path ditolak dengan 400/422 (parameter tidak diterima)
}

func ep(name, path string, alts ...string) endpoint {
	return endpoint{Name: name, Path: path, Alts: alts}
}

// snapshot adalah isi tiap berkas: jawaban asli MAGMA dibungkus metadata.
type snapshot struct {
	Name      string          `json:"name"`
	Source    string          `json:"source"`
	Path      string          `json:"path"` // tanpa kredensial
	FetchedAt string          `json:"fetched_at"`
	Status    int             `json:"http_status"`
	Body      json.RawMessage `json:"body"`
}

// plan menyusun daftar permintaan. Ubah di sini bila endpoint yang dipakai berubah.
func plan(codes []string, now time.Time) ([]endpoint, error) {
	for _, c := range codes {
		if !codeRe.MatchString(c) {
			return nil, fmt.Errorf("kode gunung api %q tidak valid (contoh: RAU)", c)
		}
	}
	const day = "2006-01-02"
	end := now.Format(day)
	start := now.AddDate(0, -6, 0).Format(day)     // minimum MAGMA: 2015-05-01
	yesterday := now.AddDate(0, 0, -1).Format(day) // jaga-jaga batas "tidak boleh setelah hari ini"
	start30 := now.AddDate(0, 0, -30).Format(day)

	eps := []endpoint{
		ep("volcano-list", "/v2/volcano/list"),
		ep("volcano-status-date", "/v2/volcano/list/status-date"),
		ep("rekomendasi-teknis", "/v2/geohazard-dashboard/rektek"),
		ep("ground-movement-list", "/v2/ground-movement"),
	}
	for _, c := range codes {
		ven := "/v2/volcano/ven/filter?code=" + c
		eps = append(eps,
			ep("var-"+c, "/v2/volcano/var/"+c),
			// Tanggal bersifat opsional di MAGMA; bila rentangnya ditolak (422),
			// coba rentang lebih pendek, lalu tanpa tanggal.
			ep("ven-"+c, ven+"&start_date="+start+"&end_date="+end,
				ven+"&start_date="+start30+"&end_date="+yesterday,
				ven,
			),
			ep("press-release-"+c, "/v2/press-release?limit=10&volcode="+c),
		)
	}
	return eps, nil
}

// checkBase menerima https, atau http hanya untuk alamat lokal (dipakai test).
func checkBase(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", errors.New("MAGMA_BASE_URL tidak valid")
	}
	switch u.Scheme {
	case "https":
		return raw, nil
	case "http":
		host := u.Hostname()
		if host == "localhost" || net.ParseIP(host).IsLoopback() {
			return raw, nil
		}
	}
	return "", errors.New("MAGMA_BASE_URL harus https")
}

func readToken(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("file token %q tidak bisa dibaca: %w (jalankan dulu: go run ./cmd/magma-login)", path, err)
	}
	t := strings.TrimSpace(string(b))
	if t == "" {
		return "", fmt.Errorf("file token %q kosong (jalankan dulu: go run ./cmd/magma-login)", path)
	}
	return t, nil
}

func newClient(ipv4Only bool) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if ipv4Only {
		d := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		tr.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, "tcp4", addr)
		}
	}
	return &http.Client{
		Timeout:       30 * time.Second,
		Transport:     tr,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func fetch(ctx context.Context, c *http.Client, base, token, path string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if len(body) > maxBodyBytes {
		return resp.StatusCode, nil, fmt.Errorf("jawaban lebih dari %d MB", maxBodyBytes>>20)
	}
	return resp.StatusCode, body, nil
}

func pause(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// fetchWithFallback mencoba Path, lalu Alts satu per satu selama MAGMA membalas
// 400/422. Mengembalikan path yang terakhir dicoba beserta jawabannya.
func fetchWithFallback(ctx context.Context, c *http.Client, base, token string, e endpoint, delay time.Duration) (string, int, []byte, error) {
	paths := append([]string{e.Path}, e.Alts...)
	var (
		used   string
		status int
		body   []byte
		err    error
	)
	for i, p := range paths {
		if i > 0 {
			if perr := pause(ctx, delay); perr != nil {
				return used, status, body, perr
			}
		}
		used = p
		status, body, err = fetch(ctx, c, base, token, p)
		if err != nil || (status != http.StatusBadRequest && status != http.StatusUnprocessableEntity) {
			break
		}
	}
	return used, status, body, err
}

// snippet memotong pesan error MAGMA agar ringkas di layar. Token tidak pernah
// ikut tercetak.
func snippet(body []byte, token string) string {
	s := strings.Join(strings.Fields(string(body)), " ")
	if token != "" && strings.Contains(s, token) {
		return "(disembunyikan)"
	}
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// writeAtomic menulis lewat berkas sementara lalu rename, jadi berkas lama tidak
// pernah setengah tertimpa.
func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// run mengambil semua endpoint. Mengembalikan errAuth/errRateLimit bila harus
// berhenti, atau error ringkasan bila sebagian gagal (berkas yang berhasil tetap
// tersimpan).
func run(ctx context.Context, cfg config, out io.Writer) error {
	eps, err := plan(cfg.codes, cfg.now())
	if err != nil {
		return err
	}
	if cfg.only != "" {
		var picked []endpoint
		for _, e := range eps {
			if strings.Contains(e.Name, cfg.only) {
				picked = append(picked, e)
			}
		}
		if len(picked) == 0 {
			return fmt.Errorf("tidak ada endpoint yang namanya memuat %q", cfg.only)
		}
		eps = picked
	}
	base, err := checkBase(cfg.baseURL)
	if err != nil {
		return err
	}

	if cfg.dryRun {
		fmt.Fprintf(out, "Rencana (%d permintaan, tidak ada yang dikirim):\n", len(eps))
		for _, e := range eps {
			fmt.Fprintf(out, "  GET %s%s  ->  %s.json\n", base, e.Path, e.Name)
		}
		return nil
	}

	token, err := readToken(cfg.tokenFile)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.dir, 0o755); err != nil {
		return err
	}

	client := newClient(cfg.ipv4Only)
	var failed []string
	saved := 0

	for i, e := range eps {
		if i > 0 {
			if err := pause(ctx, cfg.delay); err != nil {
				return err
			}
		}

		used, status, body, err := fetchWithFallback(ctx, client, base, token, e, cfg.delay)
		switch {
		case err != nil:
			fmt.Fprintf(out, "  GAGAL  %-24s %v\n", e.Name, err)
			failed = append(failed, e.Name)
			continue
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			fmt.Fprintf(out, "  BERHENTI  %s: MAGMA membalas %d. Token salah atau sudah kedaluwarsa.\n", e.Name, status)
			return fmt.Errorf("%w (status %d); %d berkas sudah tersimpan sebelumnya", errAuth, status, saved)
		case status == http.StatusTooManyRequests:
			fmt.Fprintf(out, "  BERHENTI  %s: MAGMA membalas 429. Coba lagi nanti.\n", e.Name)
			return errRateLimit
		case status != http.StatusOK:
			fmt.Fprintf(out, "  GAGAL  %-24s status %d: %s\n         (berkas lama dipertahankan; permintaan terakhir: %s)\n",
				e.Name, status, snippet(body, token), used)
			failed = append(failed, e.Name)
			continue
		case !json.Valid(body):
			fmt.Fprintf(out, "  GAGAL  %-24s jawaban bukan JSON (berkas lama dipertahankan)\n", e.Name)
			failed = append(failed, e.Name)
			continue
		}

		data, err := json.Marshal(snapshot{
			Name:      e.Name,
			Source:    sourceLabel,
			Path:      used,
			FetchedAt: cfg.now().UTC().Format(time.RFC3339),
			Status:    status,
			Body:      json.RawMessage(body),
		})
		if err != nil {
			fmt.Fprintf(out, "  GAGAL  %-24s %v\n", e.Name, err)
			failed = append(failed, e.Name)
			continue
		}
		if err := writeAtomic(filepath.Join(cfg.dir, e.Name+".json"), data); err != nil {
			fmt.Fprintf(out, "  GAGAL  %-24s %v\n", e.Name, err)
			failed = append(failed, e.Name)
			continue
		}
		saved++
		note := ""
		if used != e.Path {
			note = "  (memakai variasi: " + used + ")"
		}
		fmt.Fprintf(out, "  OK     %-24s %7d byte%s\n", e.Name, len(body), note)
	}

	fmt.Fprintf(out, "\nSelesai: %d dari %d berkas tersimpan di %s\n", saved, len(eps), cfg.dir)
	if len(failed) > 0 {
		return fmt.Errorf("%d berkas gagal: %s", len(failed), strings.Join(failed, ", "))
	}
	fmt.Fprintln(out, "Isinya data publik MAGMA, jadi aman di-commit. Jangan commit .magma_token.")
	return nil
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	var (
		codes = flag.String("codes", defaultCodes, "kode gunung api, pisahkan koma")
		dir   = flag.String("dir", defaultDir, "folder tujuan snapshot")
		base  = flag.String("base", getenv("MAGMA_BASE_URL", defaultBaseURL), "alamat dasar API MAGMA")
		tok   = flag.String("token-file", getenv("MAGMA_TOKEN_FILE", defaultTokenFile), "berkas token hasil magma-login")
		delay = flag.Duration("delay", 400*time.Millisecond, "jeda antar permintaan")
		ipv4  = flag.Bool("ipv4", true, "paksa koneksi IPv4 (sama seperti magma-login)")
		dry   = flag.Bool("dry-run", false, "tampilkan rencana saja, tanpa menghubungi MAGMA")
		only  = flag.String("only", "", "ambil hanya endpoint yang namanya memuat teks ini, mis. ven")
	)
	flag.Parse()

	var list []string
	for _, c := range strings.Split(*codes, ",") {
		if c = strings.ToUpper(strings.TrimSpace(c)); c != "" {
			list = append(list, c)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	err := run(ctx, config{
		baseURL: *base, tokenFile: *tok, dir: *dir, codes: list, only: *only,
		delay: *delay, ipv4Only: *ipv4, dryRun: *dry, now: time.Now,
	}, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "magma-snapshot:", err)
		os.Exit(1)
	}
}

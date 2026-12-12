package magma

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const maxResponseBytes = 4 << 20 // 4 MB

var (
	ErrNoToken      = errors.New("magma: token belum tersedia (jalankan: go run ./cmd/magma-login)")
	ErrUnauthorized = errors.New("magma: token ditolak MAGMA (401/403)")
	ErrRateLimited  = errors.New("magma: kena batas permintaan (429)")
	ErrNotFound     = errors.New("magma: data tidak ditemukan (404)")
)

// StatusError untuk status HTTP lain yang tidak berhasil.
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("magma: status HTTP %d", e.Code) }

// Client adalah satu-satunya jalan ke MAGMA; dibuat sebagai interface supaya
// service bisa diuji tanpa jaringan.
type Client interface {
	// Get memanggil base+path?query lalu men-decode JSON ke out. auth=true
	// menambahkan header Authorization: Bearer <token>.
	Get(ctx context.Context, path string, q url.Values, auth bool, out any) error
}

type ClientConfig struct {
	BaseURL   string
	Token     string // opsional (MAGMA_TOKEN); bila kosong dibaca dari TokenFile
	TokenFile string // mis. .magma_token, dibuat oleh cmd/magma-login
	IPv4Only  bool   // sama seperti magma-login: IPv6 ke vsi.esdm.go.id pernah diputus
	Timeout   time.Duration
}

type HTTPClient struct {
	base        string
	http        *http.Client
	staticToken string
	tokenFile   string
}

func NewHTTPClient(cfg ClientConfig) (*HTTPClient, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return nil, errors.New("MAGMA_BASE_URL tidak valid")
	}
	if u.Scheme != "https" {
		host := u.Hostname()
		ip := net.ParseIP(host)
		loopback := host == "localhost" || (ip != nil && ip.IsLoopback())
		if u.Scheme != "http" || !loopback {
			return nil, errors.New("MAGMA_BASE_URL harus https (http hanya untuk localhost)")
		}
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.IPv4Only {
		d := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		tr.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, "tcp4", addr)
		}
	}
	return &HTTPClient{
		base:        base,
		staticToken: strings.TrimSpace(cfg.Token),
		tokenFile:   cfg.TokenFile,
		http: &http.Client{
			Timeout:   timeout,
			Transport: tr,
			// Jangan ikuti redirect: header Authorization tidak boleh ikut ke host lain.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// token dibaca setiap kali dipakai (permintaan jarang), jadi token baru dari
// magma-login langsung terpakai tanpa restart server.
func (c *HTTPClient) token() (string, error) {
	tok := c.staticToken
	if tok == "" && c.tokenFile != "" {
		b, err := os.ReadFile(c.tokenFile)
		if err != nil {
			return "", ErrNoToken
		}
		tok = strings.TrimSpace(string(b))
	}
	if tok == "" || strings.ContainsAny(tok, " \t\r\n") {
		return "", ErrNoToken
	}
	return tok, nil
}

func (c *HTTPClient) Get(ctx context.Context, path string, q url.Values, auth bool, out any) error {
	u := c.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("magma: gagal menyusun permintaan: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if auth {
		tok, err := c.token()
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("magma: permintaan gagal: %s", errText(err))
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return ErrUnauthorized
	case resp.StatusCode == http.StatusTooManyRequests:
		return ErrRateLimited
	case resp.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return &StatusError{Code: resp.StatusCode}
	}

	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(out); err != nil {
		return fmt.Errorf("magma: respons bukan JSON yang diharapkan: %w", err)
	}
	return nil
}

func errText(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Sprintf("%s: %v", ue.Op, ue.Err)
	}
	return err.Error()
}

package magma

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func newTestClient(t *testing.T, base, token, file string) *HTTPClient {
	t.Helper()
	c, err := NewHTTPClient(ClientConfig{BaseURL: base, Token: token, TokenFile: file, IPv4Only: true})
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}
	return c
}

func TestClient_HeaderDanQuery(t *testing.T) {
	var gotAuth, gotQuery, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotQuery, gotPath = r.Header.Get("Authorization"), r.URL.RawQuery, r.URL.Path
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL+"/data/api/", "tok-123", "")
	var out map[string]any

	if err := c.Get(context.Background(), "/v2/x", url.Values{"code": {"RAU"}}, true, &out); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer tok-123" || gotQuery != "code=RAU" || gotPath != "/data/api/v2/x" {
		t.Errorf("auth=%q query=%q path=%q", gotAuth, gotQuery, gotPath)
	}

	if err := c.Get(context.Background(), "/public/y", nil, false, &out); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "" {
		t.Errorf("endpoint publik tidak boleh membawa token, dapat %q", gotAuth)
	}
}

func TestClient_StatusDipetakan(t *testing.T) {
	cases := []struct {
		code int
		is   error
	}{
		{401, ErrUnauthorized}, {403, ErrUnauthorized}, {429, ErrRateLimited}, {404, ErrNotFound},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.code) }))
		c := newTestClient(t, srv.URL, "tok", "")
		var out map[string]any
		if err := c.Get(context.Background(), "/x", nil, true, &out); !errors.Is(err, tc.is) {
			t.Errorf("status %d: diharapkan %v, dapat %v", tc.code, tc.is, err)
		}
		srv.Close()
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	c := newTestClient(t, srv.URL, "tok", "")
	var out map[string]any
	var se *StatusError
	if err := c.Get(context.Background(), "/x", nil, true, &out); !errors.As(err, &se) || se.Code != 500 {
		t.Errorf("500: diharapkan *StatusError{500}, dapat %v", err)
	}
}

func TestClient_TidakMengikutiRedirect(t *testing.T) {
	hit := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
		w.Write([]byte(`{}`))
	}))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL, "tok", "")
	var out map[string]any
	var se *StatusError
	if err := c.Get(context.Background(), "/x", nil, true, &out); !errors.As(err, &se) || se.Code != 302 {
		t.Errorf("diharapkan StatusError 302, dapat %v", err)
	}
	if hit {
		t.Error("redirect tidak boleh diikuti (token bisa bocor ke host lain)")
	}
}

func TestClient_Token(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	var out map[string]any
	dir := t.TempDir()

	// dari file, dengan spasi dan baris baru di ujung
	file := filepath.Join(dir, ".magma_token")
	if err := os.WriteFile(file, []byte("  tok-dari-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := newTestClient(t, srv.URL, "", file).Get(context.Background(), "/x", nil, true, &out); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer tok-dari-file" {
		t.Errorf("token file: %q", gotAuth)
	}

	// env menang atas file
	if err := newTestClient(t, srv.URL, "tok-env", file).Get(context.Background(), "/x", nil, true, &out); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer tok-env" {
		t.Errorf("token env: %q", gotAuth)
	}

	// file tidak ada, kosong, atau berisi spasi di tengah -> ErrNoToken
	empty := filepath.Join(dir, "kosong")
	os.WriteFile(empty, []byte("  \n"), 0o600)
	bad := filepath.Join(dir, "bad")
	os.WriteFile(bad, []byte("abc def"), 0o600)
	for _, f := range []string{filepath.Join(dir, "tidak-ada"), empty, bad} {
		if err := newTestClient(t, srv.URL, "", f).Get(context.Background(), "/x", nil, true, &out); !errors.Is(err, ErrNoToken) {
			t.Errorf("file %s: diharapkan ErrNoToken, dapat %v", filepath.Base(f), err)
		}
	}
}

func TestClient_BaseURLDivalidasi(t *testing.T) {
	for _, bad := range []string{"", "ftp://x.id", "http://vsi.esdm.go.id/data/api", "bukan url", "https://"} {
		if _, err := NewHTTPClient(ClientConfig{BaseURL: bad}); err == nil {
			t.Errorf("BaseURL %q seharusnya ditolak", bad)
		}
	}
	for _, ok := range []string{"https://vsi.esdm.go.id/data/api", "https://vsi.esdm.go.id/data/api/", "http://localhost:9000", "http://127.0.0.1:9000"} {
		if _, err := NewHTTPClient(ClientConfig{BaseURL: ok}); err != nil {
			t.Errorf("BaseURL %q seharusnya diterima: %v", ok, err)
		}
	}
}

func TestClient_BodyBukanJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>")) }))
	defer srv.Close()
	var out map[string]any
	if err := newTestClient(t, srv.URL, "tok", "").Get(context.Background(), "/x", nil, true, &out); err == nil {
		t.Error("body bukan JSON harus menghasilkan error")
	}
}

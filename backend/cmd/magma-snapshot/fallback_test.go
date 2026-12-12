package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// Bila MAGMA menolak rentang tanggal (422), skrip mencoba variasi berikutnya
// sampai berhasil, dan mencatat path yang BENAR-BENAR dipakai di snapshot.
func TestRun_VenMencobaVariasiBilaRentangDitolak(t *testing.T) {
	e := newEnv(t, func(p string) (int, string, bool) {
		if strings.HasPrefix(p, "/v2/volcano/ven/filter") && strings.Contains(p, "start_date=") {
			return 422, `{"message":"The end_date field must be a date before or equal to today."}`, true
		}
		return 0, "", false
	})
	var out bytes.Buffer
	if err := run(context.Background(), e.cfg, &out); err != nil {
		t.Fatalf("run: %v\n%s", err, out.String())
	}

	raw, err := os.ReadFile(filepath.Join(e.dir, "ven-RAU.json"))
	if err != nil {
		t.Fatalf("ven-RAU.json harus tersimpan lewat variasi tanpa tanggal: %v", err)
	}
	var s snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	if s.Path != "/v2/volcano/ven/filter?code=RAU" {
		t.Errorf("path di snapshot harus yang benar-benar dipakai, dapat %q", s.Path)
	}
	if !strings.Contains(out.String(), "memakai variasi") {
		t.Errorf("keluaran harus menyebut variasi yang dipakai:\n%s", out.String())
	}
}

// Pesan error MAGMA ditampilkan supaya penyebabnya kelihatan, tetapi token
// tidak boleh ikut tercetak walau server memantulkannya.
func TestRun_PesanErrorTampilTanpaToken(t *testing.T) {
	e := newEnv(t, func(p string) (int, string, bool) {
		switch {
		case strings.HasPrefix(p, "/v2/volcano/ven/filter"):
			return 422, `{"message":"code tidak dikenal"}`, true
		case strings.HasPrefix(p, "/v2/ground-movement"):
			return 422, `{"echo":"` + testToken + `"}`, true
		}
		return 0, "", false
	})
	var out bytes.Buffer
	if err := run(context.Background(), e.cfg, &out); err == nil {
		t.Fatal("diharapkan error karena ada endpoint gagal")
	}
	got := out.String()
	if !strings.Contains(got, "code tidak dikenal") {
		t.Errorf("pesan error MAGMA harus tampil:\n%s", got)
	}
	if strings.Contains(got, testToken) {
		t.Errorf("token tidak boleh tercetak:\n%s", got)
	}
	if !strings.Contains(got, "(disembunyikan)") {
		t.Errorf("pesan yang memuat token harus disembunyikan:\n%s", got)
	}
}

func TestRun_OnlyMembatasiEndpoint(t *testing.T) {
	e := newEnv(t, nil)
	e.cfg.only = "ven"
	if err := run(context.Background(), e.cfg, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if n := atomic.LoadInt32(e.hits); n != 2 {
		t.Errorf("hanya ven-RAU dan ven-SMR yang boleh diminta, ada %d permintaan", n)
	}
	files, _ := filepath.Glob(filepath.Join(e.dir, "*.json"))
	if len(files) != 2 {
		t.Errorf("diharapkan 2 berkas, dapat %d", len(files))
	}

	e.cfg.only = "tidak-ada"
	if err := run(context.Background(), e.cfg, &bytes.Buffer{}); err == nil {
		t.Error("filter tanpa hasil harus menghasilkan error")
	}
}

// Package posko berisi modul posko: data posko milik koordinator, regenerasi
// join_token untuk pendaftaran relawan, dan daftar posko publik.
//
// Aturan akses yang paling penting: posko yang diubah SELALU berasal dari
// posko_id di dalam token (diverifikasi server), tidak pernah dari URL atau
// isi permintaan. Jadi koordinator tidak punya cara untuk menunjuk posko lain.
package posko

import (
	"context"
	"errors"
	"time"
)

const (
	OperationalOpen   = "open"
	OperationalClosed = "closed"
)

var ErrNotFound = errors.New("posko: tidak ditemukan")

// ValidationError membawa pesan per kolom (kunci = nama field JSON).
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "posko: data tidak valid" }

type Posko struct {
	ID                int64
	AreaID            int64
	AreaSlug          string
	Name              string
	Address           string
	Phone             string // format 62..., tanpa '+'
	Lat               float64
	Lng               float64
	OperationalStatus string
	StockNote         string // "" bila belum diisi
	JoinToken         string // hanya terisi saat dibaca pemiliknya
	UpdatedAt         time.Time
}

// Patch adalah perubahan parsial: field nil berarti tidak diubah.
// Untuk StockNote, pointer ke "" berarti dikosongkan.
type Patch struct {
	Name              *string
	Address           *string
	Phone             *string
	OperationalStatus *string
	StockNote         *string
	Lat               *float64
	Lng               *float64
}

type Repository interface {
	// FindByID mengembalikan ErrNotFound bila tidak ada. JoinToken ikut terisi.
	FindByID(ctx context.Context, id int64) (*Posko, error)
	// Update menerapkan Patch (dan memperbarui updated_at) lalu mengembalikan
	// posko terbaru. ErrNotFound bila id tidak ada.
	Update(ctx context.Context, id int64, p Patch) (*Posko, error)
	SetJoinToken(ctx context.Context, id int64, token string) error
	// ListPublic mengembalikan semua posko (opsional difilter slug wilayah)
	// TANPA JoinToken.
	ListPublic(ctx context.Context, areaSlug string) ([]*Posko, error)
}

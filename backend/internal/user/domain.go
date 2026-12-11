// Package user berisi modul pengguna dan autentikasi: pendaftaran koordinator
// (membuat posko + akun koordinator dalam satu transaksi), login, dan /me.
//
// Susunan berkas (clean architecture sederhana):
//
//	domain.go     entitas, error domain, dan antarmuka Repository
//	validate.go   validasi dan normalisasi masukan (murni, tanpa I/O)
//	service.go    use case: RegisterCoordinator, Login, Me
//	repository.go implementasi Repository dengan GORM/PostgreSQL
//	handler.go    HTTP (gin): DTO, pemetaan error, rute
package user

import (
	"context"
	"errors"
	"time"
)

// Status akun, sama dengan CHECK constraint di tabel users.
const (
	StatusPending  = "pending"
	StatusVerified = "verified"
	StatusRejected = "rejected"
)

// OperationalOpen adalah status awal posko baru.
const OperationalOpen = "open"

var (
	ErrNotFound           = errors.New("user: tidak ditemukan")
	ErrEmailTaken         = errors.New("user: email sudah terdaftar")
	ErrAreaNotFound       = errors.New("user: wilayah tidak ditemukan")
	ErrInvalidCredentials = errors.New("user: email atau kata sandi salah")
	ErrAccountPending     = errors.New("user: akun menunggu verifikasi")
	ErrAccountRejected    = errors.New("user: akun ditolak")
	ErrInvalidInviteCode  = errors.New("user: kode undangan tidak valid")
	ErrUnauthorized       = errors.New("user: tidak terautentikasi")
)

// ValidationError membawa pesan per kolom, kuncinya sama dengan nama field JSON
// (mis. "email", "posko.lat").
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "user: data tidak valid" }

type User struct {
	ID           int64
	PoskoID      int64
	Name         string
	Email        string // sudah huruf kecil
	Phone        string // format internasional tanpa '+', mis. 6281234567890
	PasswordHash string
	Role         string
	Status       string
	CreatedAt    time.Time
}

type Posko struct {
	ID                int64
	AreaID            int64
	AreaSlug          string
	Name              string
	Address           string
	Phone             string
	Lat               float64
	Lng               float64
	OperationalStatus string
	JoinToken         string
}

// Repository adalah batas ke database. Service hanya bergantung pada ini,
// jadi bisa diuji dengan implementasi palsu tanpa PostgreSQL.
type Repository interface {
	// AreaIDBySlug mengembalikan ErrAreaNotFound bila slug tidak ada.
	AreaIDBySlug(ctx context.Context, slug string) (int64, error)
	// CreateCoordinator menyimpan posko dan koordinator dalam SATU transaksi,
	// lalu mengisi ID keduanya. Mengembalikan ErrEmailTaken bila email sudah dipakai.
	CreateCoordinator(ctx context.Context, p *Posko, u *User) error
	// FindByEmail mencari tanpa membedakan huruf besar/kecil. ErrNotFound bila tidak ada.
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id int64) (*User, error)
	FindPosko(ctx context.Context, id int64) (*Posko, error)
}

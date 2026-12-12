package volunteer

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

// Keahlian/peran, sama dengan CHECK constraint di kolom skill dan assigned_role.
const (
	SkillLogistics       = "logistics"
	SkillFieldAssessment = "field_assessment"
	SkillMedical         = "medical"
	SkillKitchen         = "kitchen"
)

// Skills adalah daftar nilai yang sah untuk skill dan assigned_role.
var Skills = []string{SkillLogistics, SkillFieldAssessment, SkillMedical, SkillKitchen}

var (
	ErrInvalidJoinToken = errors.New("volunteer: join_token tidak valid")
	ErrEmailTaken       = errors.New("volunteer: email sudah terdaftar")
	ErrNotFound         = errors.New("volunteer: tidak ditemukan")
	ErrNotPending       = errors.New("volunteer: pendaftaran sudah diproses")
)

// ValidationError membawa pesan per kolom (kunci = nama field JSON).
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "volunteer: data tidak valid" }

type Volunteer struct {
	ID           int64
	PoskoID      int64
	Name         string
	Email        string // sudah huruf kecil
	Phone        string // format 62..., tanpa '+'
	Skill        string // keahlian yang dipilih relawan saat mendaftar
	AssignedRole string // peran dari koordinator; "" selama belum disetujui
	Status       string
	CreatedAt    time.Time
}

// PoskoRef adalah ringkasan posko yang cukup untuk konfirmasi pendaftaran.
type PoskoRef struct {
	ID   int64
	Name string
}

// Repository adalah batas ke database. Service hanya bergantung pada ini,
// jadi bisa diuji dengan implementasi palsu tanpa PostgreSQL.
type Repository interface {
	// FindPoskoByJoinToken mengembalikan ErrInvalidJoinToken bila tidak ada
	// posko dengan token tersebut (termasuk token lama yang sudah diganti).
	FindPoskoByJoinToken(ctx context.Context, token string) (*PoskoRef, error)
	// Create menyimpan relawan baru (role volunteer, status pending) dan mengisi
	// ID serta CreatedAt. ErrEmailTaken bila email sudah dipakai.
	Create(ctx context.Context, v *Volunteer, passwordHash string) error
	// List mengembalikan relawan di SATU posko, terbaru dulu. status "" = semua.
	List(ctx context.Context, poskoID int64, status string) ([]*Volunteer, error)
	// Find mencari relawan di posko tersebut. ErrNotFound bila id tidak ada,
	// bukan relawan, atau milik posko lain.
	Find(ctx context.Context, poskoID, id int64) (*Volunteer, error)
	// Decide mengubah status dari pending ke status baru secara atomik
	// (UPDATE ... WHERE status = 'pending'). assignedRole "" disimpan sebagai
	// NULL. ErrNotFound bila tidak ada di posko itu, ErrNotPending bila status
	// bukan pending lagi.
	Decide(ctx context.Context, poskoID, id int64, status, assignedRole string) (*Volunteer, error)
}

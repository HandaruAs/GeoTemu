package volunteer

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const defaultBcryptCost = 12

type Options struct {
	// BcryptCost 0 = default (12). Test memakai bcrypt.MinCost agar cepat.
	BcryptCost int
}

type Service struct {
	repo Repository
	cost int
}

func NewService(repo Repository, opts Options) *Service {
	cost := opts.BcryptCost
	if cost == 0 {
		cost = defaultBcryptCost
	}
	return &Service{repo: repo, cost: cost}
}

type RegisterInput struct {
	JoinToken string
	Name      string
	Email     string
	Phone     string
	Password  string
	Skill     string
}

// Registration adalah hasil pendaftaran: akun pending dan posko tujuannya.
// Sengaja TANPA token: relawan baru bisa login setelah disetujui.
type Registration struct {
	Volunteer *Volunteer
	Posko     *PoskoRef
}

// Register membuat akun relawan berstatus pending di posko pemilik join_token.
// Role dan status ditetapkan di sini, bukan dari masukan klien.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*Registration, error) {
	d, fields := validateRegister(in)
	if !joinTokenRe.MatchString(d.joinToken) {
		return nil, ErrInvalidJoinToken
	}
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	posko, err := s.repo.FindPoskoByJoinToken(ctx, d.joinToken)
	if err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(d.password), s.cost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	v := &Volunteer{
		PoskoID: posko.ID,
		Name:    d.name,
		Email:   d.email,
		Phone:   d.phone,
		Skill:   d.skill,
		Status:  StatusPending,
	}
	if err := s.repo.Create(ctx, v, string(hash)); err != nil {
		return nil, err
	}
	return &Registration{Volunteer: v, Posko: posko}, nil
}

// List mengembalikan relawan di posko milik koordinator (poskoID dari token).
// status "" atau "all" = semua status.
func (s *Service) List(ctx context.Context, poskoID int64, status string) ([]*Volunteer, error) {
	if status == "all" {
		status = ""
	}
	return s.repo.List(ctx, poskoID, status)
}

// Approve menyetujui relawan yang masih pending dan menetapkan perannya.
// assignedRole kosong = pakai keahlian yang dipilih relawan.
func (s *Service) Approve(ctx context.Context, poskoID, id int64, assignedRole string) (*Volunteer, error) {
	role, fields := validateRole(assignedRole)
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	v, err := s.repo.Find(ctx, poskoID, id)
	if err != nil {
		return nil, err
	}
	if v.Status != StatusPending {
		return nil, ErrNotPending
	}
	if role == "" {
		role = v.Skill
	}
	// Decide tetap memeriksa status di dalam UPDATE, jadi dua koordinator yang
	// menekan tombol bersamaan tidak akan saling menimpa.
	return s.repo.Decide(ctx, poskoID, id, StatusVerified, role)
}

// Reject menolak relawan yang masih pending.
func (s *Service) Reject(ctx context.Context, poskoID, id int64) (*Volunteer, error) {
	return s.repo.Decide(ctx, poskoID, id, StatusRejected, "")
}

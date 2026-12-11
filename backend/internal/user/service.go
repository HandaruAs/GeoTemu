package user

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"geotemu/backend/internal/platform"
)

const defaultBcryptCost = 12

// TokenIssuer dipenuhi oleh *platform.TokenManager.
type TokenIssuer interface {
	Issue(userID, poskoID int64, role string) (string, time.Time, error)
}

type Options struct {
	// InviteCode, bila diisi, wajib dikirim saat mendaftar sebagai koordinator
	// supaya tidak sembarang orang bisa membuat posko yang tampil di peta publik.
	InviteCode string
	// BcryptCost 0 = default (12). Test memakai bcrypt.MinCost agar cepat.
	BcryptCost int
}

type RegisterCoordinatorInput struct {
	Name       string
	Email      string
	Phone      string
	Password   string
	InviteCode string
	Area       string // slug wilayah, mis. "raung"
	Posko      PoskoInput
}

type PoskoInput struct {
	Name    string
	Address string
	Phone   string // opsional
	Lat     *float64
	Lng     *float64
}

type Profile struct {
	User  *User
	Posko *Posko
}

type Session struct {
	Profile
	Token     string
	ExpiresAt time.Time
}

type Service struct {
	repo           Repository
	tokens         TokenIssuer
	inviteRequired bool
	inviteHash     [32]byte
	cost           int
	dummyHash      []byte
}

func NewService(repo Repository, tokens TokenIssuer, opts Options) (*Service, error) {
	cost := opts.BcryptCost
	if cost == 0 {
		cost = defaultBcryptCost
	}
	// Hash tiruan dipakai saat email tidak ditemukan, supaya waktu respons login
	// tidak membocorkan apakah sebuah email terdaftar.
	dummy, err := bcrypt.GenerateFromPassword([]byte("geotemu-dummy-password"), cost)
	if err != nil {
		return nil, fmt.Errorf("bcrypt: %w", err)
	}
	s := &Service{repo: repo, tokens: tokens, cost: cost, dummyHash: dummy}
	if opts.InviteCode != "" {
		s.inviteRequired = true
		s.inviteHash = sha256.Sum256([]byte(opts.InviteCode))
	}
	return s, nil
}

func (s *Service) inviteOK(code string) bool {
	if !s.inviteRequired {
		return true
	}
	got := sha256.Sum256([]byte(code))
	return subtle.ConstantTimeCompare(got[:], s.inviteHash[:]) == 1
}

func newJoinToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil // 48 karakter, muat di VARCHAR(64)
}

// RegisterCoordinator membuat posko dan koordinatornya, lalu langsung
// mengeluarkan token. Koordinator berstatus verified (pendaftaran dijaga kode
// undangan), berbeda dengan relawan yang pending sampai disetujui.
func (s *Service) RegisterCoordinator(ctx context.Context, in RegisterCoordinatorInput) (*Session, error) {
	if !s.inviteOK(in.InviteCode) {
		return nil, ErrInvalidInviteCode
	}

	d, fields := validateRegister(in)
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	areaID, err := s.repo.AreaIDBySlug(ctx, d.areaSlug)
	if err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(d.password), s.cost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	joinToken, err := newJoinToken()
	if err != nil {
		return nil, fmt.Errorf("join token: %w", err)
	}

	p := &Posko{
		AreaID:            areaID,
		AreaSlug:          d.areaSlug,
		Name:              d.poskoName,
		Address:           d.poskoAddress,
		Phone:             d.poskoPhone,
		Lat:               d.lat,
		Lng:               d.lng,
		OperationalStatus: OperationalOpen,
		JoinToken:         joinToken,
	}
	u := &User{
		Name:         d.name,
		Email:        d.email,
		Phone:        d.phone,
		PasswordHash: string(hash),
		Role:         platform.RoleCoordinator,
		Status:       StatusVerified,
	}
	if err := s.repo.CreateCoordinator(ctx, p, u); err != nil {
		return nil, err
	}

	return s.newSession(u, p)
}

// Login memeriksa kata sandi LEBIH DULU, baru status akun. Dengan begitu status
// "pending"/"rejected" hanya terlihat oleh orang yang memang tahu kata sandinya.
func (s *Service) Login(ctx context.Context, email, password string) (*Session, error) {
	e, ok := normalizeEmail(email)
	if !ok {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return nil, ErrInvalidCredentials
	}

	u, err := s.repo.FindByEmail(ctx, e)
	if errors.Is(err, ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	switch u.Status {
	case StatusVerified:
	case StatusPending:
		return nil, ErrAccountPending
	default:
		return nil, ErrAccountRejected
	}

	p, err := s.repo.FindPosko(ctx, u.PoskoID)
	if err != nil {
		return nil, err
	}
	return s.newSession(u, p)
}

// Me membaca ulang dari database (bukan dari isi token), jadi akun yang sudah
// ditolak atau dihapus langsung berhenti bisa dipakai meski token belum kedaluwarsa.
func (s *Service) Me(ctx context.Context, userID int64) (*Profile, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	if u.Status != StatusVerified {
		return nil, ErrUnauthorized
	}
	p, err := s.repo.FindPosko(ctx, u.PoskoID)
	if err != nil {
		return nil, err
	}
	return &Profile{User: u, Posko: p}, nil
}

func (s *Service) newSession(u *User, p *Posko) (*Session, error) {
	token, exp, err := s.tokens.Issue(u.ID, p.ID, u.Role)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}
	return &Session{Profile: Profile{User: u, Posko: p}, Token: token, ExpiresAt: exp}, nil
}

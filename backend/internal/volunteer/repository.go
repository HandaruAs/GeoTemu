package volunteer

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

const pgUniqueViolation = "23505"

// listLimit membatasi satu daftar pendaftar supaya respons tetap kecil.
const listLimit = 200

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

// Struct baris database dipisah dari entitas domain supaya tag GORM tidak
// bocor ke lapisan lain. Tabel dibuat lewat migrasi, bukan AutoMigrate.
type userRow struct {
	ID           int64 `gorm:"primaryKey"`
	PoskoID      int64
	Name         string
	Email        string
	Phone        *string
	PasswordHash string
	Role         string
	Status       string
	Skill        *string
	AssignedRole *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (userRow) TableName() string { return "users" }

// Kolom yang dibaca untuk daftar/detail. password_hash sengaja tidak ikut.
const cols = `id, posko_id, name, email, phone, skill, assigned_role, status, created_at`

type readRow struct {
	ID           int64
	PoskoID      int64
	Name         string
	Email        string
	Phone        *string
	Skill        *string
	AssignedRole *string
	Status       string
	CreatedAt    time.Time
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (r readRow) toDomain() *Volunteer {
	return &Volunteer{
		ID: r.ID, PoskoID: r.PoskoID, Name: r.Name, Email: r.Email, Phone: deref(r.Phone),
		Skill: deref(r.Skill), AssignedRole: deref(r.AssignedRole), Status: r.Status, CreatedAt: r.CreatedAt,
	}
}

func (g *gormRepository) FindPoskoByJoinToken(ctx context.Context, token string) (*PoskoRef, error) {
	var rows []PoskoRef
	err := g.db.WithContext(ctx).Raw(
		`SELECT id, name FROM poskos WHERE join_token = ? LIMIT 1`, token,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrInvalidJoinToken
	}
	return &rows[0], nil
}

func (g *gormRepository) Create(ctx context.Context, v *Volunteer, passwordHash string) error {
	phone, skill := v.Phone, v.Skill
	row := userRow{
		PoskoID: v.PoskoID, Name: v.Name, Email: v.Email, Phone: &phone,
		PasswordHash: passwordHash, Role: "volunteer", Status: StatusPending, Skill: &skill,
	}
	if err := g.db.WithContext(ctx).Create(&row).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == "uq_users_email" {
			return ErrEmailTaken
		}
		return err
	}
	v.ID = row.ID
	v.CreatedAt = row.CreatedAt
	return nil
}

func (g *gormRepository) List(ctx context.Context, poskoID int64, status string) ([]*Volunteer, error) {
	q := g.db.WithContext(ctx).Table("users").Select(cols).
		Where("posko_id = ? AND role = 'volunteer'", poskoID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var rows []readRow
	if err := q.Order("created_at DESC, id DESC").Limit(listLimit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]*Volunteer, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toDomain())
	}
	return out, nil
}

func (g *gormRepository) Find(ctx context.Context, poskoID, id int64) (*Volunteer, error) {
	var rows []readRow
	err := g.db.WithContext(ctx).Raw(
		`SELECT `+cols+` FROM users WHERE id = ? AND posko_id = ? AND role = 'volunteer' LIMIT 1`,
		id, poskoID,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0].toDomain(), nil
}

func (g *gormRepository) Decide(ctx context.Context, poskoID, id int64, status, assignedRole string) (*Volunteer, error) {
	// Kondisi status = 'pending' ada DI DALAM UPDATE, jadi perpindahan status
	// atomik: dua permintaan bersamaan tidak bisa sama-sama berhasil.
	var rows []readRow
	err := g.db.WithContext(ctx).Raw(
		`UPDATE users
		    SET status = ?::text, assigned_role = NULLIF(?::text, ''), updated_at = now()
		  WHERE id = ? AND posko_id = ? AND role = 'volunteer' AND status = 'pending'
		RETURNING `+cols,
		status, assignedRole, id, poskoID,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 1 {
		return rows[0].toDomain(), nil
	}

	// Tidak ada baris yang berubah: bedakan "tidak ada" dari "sudah diproses".
	if _, err := g.Find(ctx, poskoID, id); err != nil {
		return nil, err
	}
	return nil, ErrNotPending
}

package user

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

const pgUniqueViolation = "23505"

// Repository adalah implementasi GORM dari antarmuka Repository.
type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

// Struct baris database dipisah dari entitas domain supaya tag GORM tidak
// bocor ke lapisan lain. Tabel dibuat lewat migrasi, bukan AutoMigrate.
type poskoRow struct {
	ID                int64 `gorm:"primaryKey"`
	AreaID            int64
	Name              string
	Address           string
	Phone             string
	Lat               float64
	Lng               float64
	OperationalStatus string
	JoinToken         string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (poskoRow) TableName() string { return "poskos" }

type userRow struct {
	ID           int64 `gorm:"primaryKey"`
	PoskoID      int64
	Name         string
	Email        string
	Phone        *string
	PasswordHash string
	Role         string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (userRow) TableName() string { return "users" }

func (r userRow) toDomain() *User {
	phone := ""
	if r.Phone != nil {
		phone = *r.Phone
	}
	return &User{
		ID: r.ID, PoskoID: r.PoskoID, Name: r.Name, Email: r.Email, Phone: phone,
		PasswordHash: r.PasswordHash, Role: r.Role, Status: r.Status, CreatedAt: r.CreatedAt,
	}
}

func (g *gormRepository) AreaIDBySlug(ctx context.Context, slug string) (int64, error) {
	var id int64
	res := g.db.WithContext(ctx).Raw("SELECT id FROM areas WHERE slug = ? LIMIT 1", slug).Scan(&id)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, ErrAreaNotFound
	}
	return id, nil
}

func (g *gormRepository) CreateCoordinator(ctx context.Context, p *Posko, u *User) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pr := poskoRow{
			AreaID: p.AreaID, Name: p.Name, Address: p.Address, Phone: p.Phone,
			Lat: p.Lat, Lng: p.Lng, OperationalStatus: p.OperationalStatus, JoinToken: p.JoinToken,
		}
		if err := tx.Create(&pr).Error; err != nil {
			return err
		}

		phone := u.Phone
		ur := userRow{
			PoskoID: pr.ID, Name: u.Name, Email: u.Email, Phone: &phone,
			PasswordHash: u.PasswordHash, Role: u.Role, Status: u.Status,
		}
		if err := tx.Create(&ur).Error; err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == "uq_users_email" {
				return ErrEmailTaken
			}
			return err
		}

		p.ID = pr.ID
		u.ID = ur.ID
		u.PoskoID = pr.ID
		u.CreatedAt = ur.CreatedAt
		return nil
	})
}

// find memakai Limit(1).Find, bukan First, supaya login dengan email yang tidak
// ada tidak membanjiri log GORM dengan "record not found".
func (g *gormRepository) findUser(ctx context.Context, where string, arg any) (*User, error) {
	var rows []userRow
	if err := g.db.WithContext(ctx).Where(where, arg).Limit(1).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0].toDomain(), nil
}

func (g *gormRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	return g.findUser(ctx, "lower(email) = ?", email)
}

func (g *gormRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	return g.findUser(ctx, "id = ?", id)
}

func (g *gormRepository) FindPosko(ctx context.Context, id int64) (*Posko, error) {
	type row struct {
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
	var rows []row
	err := g.db.WithContext(ctx).Raw(`
		SELECT p.id, p.area_id, a.slug AS area_slug, p.name, p.address, p.phone,
		       p.lat, p.lng, p.operational_status, p.join_token
		FROM poskos p
		JOIN areas a ON a.id = p.area_id
		WHERE p.id = ?
		LIMIT 1`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	r := rows[0]
	return &Posko{
		ID: r.ID, AreaID: r.AreaID, AreaSlug: r.AreaSlug, Name: r.Name, Address: r.Address,
		Phone: r.Phone, Lat: r.Lat, Lng: r.Lng, OperationalStatus: r.OperationalStatus, JoinToken: r.JoinToken,
	}, nil
}

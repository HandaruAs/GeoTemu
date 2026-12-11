package posko

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

// Kolom untuk pemilik (dengan join_token) dan untuk publik (tanpa join_token).
// Daftar publik sengaja TIDAK memilih join_token sama sekali.
const (
	ownerCols  = `p.id, p.area_id, a.slug AS area_slug, p.name, p.address, p.phone, p.lat, p.lng, p.operational_status, p.stock_note, p.join_token, p.updated_at`
	publicCols = `p.id, p.area_id, a.slug AS area_slug, p.name, p.address, p.phone, p.lat, p.lng, p.operational_status, p.stock_note, p.updated_at`
)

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
	StockNote         *string
	JoinToken         string
	UpdatedAt         time.Time
}

func (r row) toDomain() *Posko {
	note := ""
	if r.StockNote != nil {
		note = *r.StockNote
	}
	return &Posko{
		ID: r.ID, AreaID: r.AreaID, AreaSlug: r.AreaSlug, Name: r.Name, Address: r.Address,
		Phone: r.Phone, Lat: r.Lat, Lng: r.Lng, OperationalStatus: r.OperationalStatus,
		StockNote: note, JoinToken: r.JoinToken, UpdatedAt: r.UpdatedAt,
	}
}

func (g *gormRepository) FindByID(ctx context.Context, id int64) (*Posko, error) {
	var rows []row
	err := g.db.WithContext(ctx).Raw(
		`SELECT `+ownerCols+` FROM poskos p JOIN areas a ON a.id = p.area_id WHERE p.id = ? LIMIT 1`, id,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0].toDomain(), nil
}

func (g *gormRepository) Update(ctx context.Context, id int64, p Patch) (*Posko, error) {
	updates := map[string]any{"updated_at": gorm.Expr("now()")}
	if p.Name != nil {
		updates["name"] = *p.Name
	}
	if p.Address != nil {
		updates["address"] = *p.Address
	}
	if p.Phone != nil {
		updates["phone"] = *p.Phone
	}
	if p.OperationalStatus != nil {
		updates["operational_status"] = *p.OperationalStatus
	}
	if p.StockNote != nil {
		if *p.StockNote == "" {
			updates["stock_note"] = nil // kolom jadi NULL
		} else {
			updates["stock_note"] = *p.StockNote
		}
	}
	if p.Lat != nil && p.Lng != nil {
		updates["lat"] = *p.Lat
		updates["lng"] = *p.Lng
	}

	res := g.db.WithContext(ctx).Table("poskos").Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return g.FindByID(ctx, id)
}

func (g *gormRepository) SetJoinToken(ctx context.Context, id int64, token string) error {
	res := g.db.WithContext(ctx).Table("poskos").Where("id = ?", id).
		Updates(map[string]any{"join_token": token, "updated_at": gorm.Expr("now()")})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (g *gormRepository) ListPublic(ctx context.Context, areaSlug string) ([]*Posko, error) {
	q := `SELECT ` + publicCols + ` FROM poskos p JOIN areas a ON a.id = p.area_id`
	args := []any{}
	if areaSlug != "" {
		q += ` WHERE a.slug = ?`
		args = append(args, areaSlug)
	}
	q += ` ORDER BY a.slug, p.name LIMIT 500`

	var rows []row
	if err := g.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]*Posko, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toDomain())
	}
	return out, nil
}

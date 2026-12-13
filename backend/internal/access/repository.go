package access

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

// geometry dibaca sebagai teks (geometry::text) dan ditulis dengan ?::jsonb,
// supaya tidak bergantung pada cara driver memetakan tipe jsonb.
const (
	routeSelect = `SELECT r.id, r.posko_id, a.slug AS area_slug, r.name, r.description, r.kind,
		r.geometry::text AS geometry,
		COALESCE((SELECT max(rr.status_updated_at) FROM road_reports rr
			WHERE rr.access_route_id = r.id AND rr.status = 'verified'), r.updated_at) AS updated_at,
		CASE
			WHEN EXISTS (SELECT 1 FROM road_reports rr WHERE rr.access_route_id = r.id
				AND rr.status = 'verified' AND rr.repair_status <> 'passable') THEN 'reported_issue'
			WHEN EXISTS (SELECT 1 FROM road_reports rr WHERE rr.access_route_id = r.id
				AND rr.status = 'verified') THEN 'passable'
			ELSE 'no_report'
		END AS status,
		CASE
			WHEN EXISTS (SELECT 1 FROM road_reports rr WHERE rr.access_route_id = r.id
				AND rr.status = 'verified' AND rr.repair_status <> 'passable') THEN 'terdapat kerusakan terverifikasi'
			WHEN EXISTS (SELECT 1 FROM road_reports rr WHERE rr.access_route_id = r.id
				AND rr.status = 'verified') THEN 'laporan terverifikasi menyatakan dapat dilalui'
			ELSE 'belum ada laporan kerusakan'
		END AS status_label
		FROM access_routes r JOIN poskos p ON p.id = r.posko_id JOIN areas a ON a.id = p.area_id`
	targetSelect = `SELECT t.id, t.posko_id, a.slug AS area_slug, t.name, t.notes, t.lat, t.lng, t.updated_at
		FROM target_locations t JOIN poskos p ON p.id = t.posko_id JOIN areas a ON a.id = p.area_id`
)

type routeRow struct {
	ID          int64
	PoskoID     int64
	AreaSlug    string
	Name        string
	Description *string
	Kind        string
	Geometry    string
	UpdatedAt   time.Time
	Status      string
	StatusLabel string
}

func (r routeRow) toDomain() *Route {
	desc := ""
	if r.Description != nil {
		desc = *r.Description
	}
	return &Route{
		ID: r.ID, PoskoID: r.PoskoID, AreaSlug: r.AreaSlug, Name: r.Name, Description: desc,
		Kind: r.Kind, Geometry: json.RawMessage(r.Geometry), UpdatedAt: r.UpdatedAt,
		Status: r.Status, StatusLabel: r.StatusLabel,
	}
}

type targetRow struct {
	ID        int64
	PoskoID   int64
	AreaSlug  string
	Name      string
	Notes     *string
	Lat       float64
	Lng       float64
	UpdatedAt time.Time
}

func (r targetRow) toDomain() *Target {
	notes := ""
	if r.Notes != nil {
		notes = *r.Notes
	}
	return &Target{
		ID: r.ID, PoskoID: r.PoskoID, AreaSlug: r.AreaSlug, Name: r.Name, Notes: notes,
		Lat: r.Lat, Lng: r.Lng, UpdatedAt: r.UpdatedAt,
	}
}

// nullable: string kosong disimpan sebagai NULL.
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ListVerifiedRoadPoints dipakai untuk menghitung status jalur dari kedekatan
// titik terhadap geometrinya. Laporan pending dan rejected tidak pernah ikut.
func (g *gormRepository) ListVerifiedRoadPoints(ctx context.Context, areaSlug string) ([]RoadPoint, error) {
	q := `SELECT rr.lat, rr.lng, rr.repair_status, rr.status_updated_at AS updated_at
		FROM road_reports rr JOIN poskos p ON p.id = rr.posko_id JOIN areas a ON a.id = p.area_id
		WHERE rr.status = 'verified'`
	args := []any{}
	if areaSlug != "" {
		q += ` AND a.slug = ?`
		args = append(args, areaSlug)
	}
	q += ` ORDER BY rr.id`
	var points []RoadPoint
	if err := g.db.WithContext(ctx).Raw(q, args...).Scan(&points).Error; err != nil {
		return nil, err
	}
	return points, nil
}

// ---- jalur ----

func (g *gormRepository) findRoute(ctx context.Context, id int64) (*Route, error) {
	var rows []routeRow
	if err := g.db.WithContext(ctx).Raw(routeSelect+` WHERE r.id = ? LIMIT 1`, id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0].toDomain(), nil
}

func (g *gormRepository) listRoutes(ctx context.Context, where string, arg any) ([]*Route, error) {
	q := routeSelect
	args := []any{}
	if where != "" {
		q += ` WHERE ` + where
		args = append(args, arg)
	}
	q += ` ORDER BY a.slug, r.posko_id, (r.kind = 'main') DESC, r.name, r.id LIMIT 500`
	var rows []routeRow
	if err := g.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]*Route, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toDomain())
	}
	return out, nil
}

func (g *gormRepository) ListRoutesPublic(ctx context.Context, areaSlug string) ([]*Route, error) {
	if areaSlug == "" {
		return g.listRoutes(ctx, "", nil)
	}
	return g.listRoutes(ctx, "a.slug = ?", areaSlug)
}

func (g *gormRepository) ListRoutesByPosko(ctx context.Context, poskoID int64) ([]*Route, error) {
	return g.listRoutes(ctx, "r.posko_id = ?", poskoID)
}

func (g *gormRepository) CreateRoute(ctx context.Context, poskoID int64, d RouteData) (*Route, error) {
	var id int64
	err := g.db.WithContext(ctx).Raw(
		`INSERT INTO access_routes (posko_id, name, description, kind, geometry)
		 VALUES (?, ?, ?, ?, ?::jsonb) RETURNING id`,
		poskoID, d.Name, nullable(d.Description), d.Kind, string(d.Geometry),
	).Scan(&id).Error
	if err != nil {
		return nil, err
	}
	return g.findRoute(ctx, id)
}

func (g *gormRepository) UpdateRoute(ctx context.Context, poskoID, id int64, p RoutePatch) (*Route, error) {
	updates := map[string]any{"updated_at": gorm.Expr("now()")}
	if p.Name != nil {
		updates["name"] = *p.Name
	}
	if p.Description != nil {
		updates["description"] = nullable(*p.Description)
	}
	if p.Kind != nil {
		updates["kind"] = *p.Kind
	}
	if p.Geometry != nil {
		updates["geometry"] = gorm.Expr("?::jsonb", string(p.Geometry))
	}
	res := g.db.WithContext(ctx).Table("access_routes").
		Where("id = ? AND posko_id = ?", id, poskoID).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return g.findRoute(ctx, id)
}

func (g *gormRepository) DeleteRoute(ctx context.Context, poskoID, id int64) error {
	res := g.db.WithContext(ctx).Exec(`DELETE FROM access_routes WHERE id = ? AND posko_id = ?`, id, poskoID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// ---- lokasi sasaran ----

func (g *gormRepository) findTarget(ctx context.Context, id int64) (*Target, error) {
	var rows []targetRow
	if err := g.db.WithContext(ctx).Raw(targetSelect+` WHERE t.id = ? LIMIT 1`, id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0].toDomain(), nil
}

func (g *gormRepository) listTargets(ctx context.Context, where string, arg any) ([]*Target, error) {
	q := targetSelect
	args := []any{}
	if where != "" {
		q += ` WHERE ` + where
		args = append(args, arg)
	}
	q += ` ORDER BY a.slug, t.posko_id, t.name, t.id LIMIT 500`
	var rows []targetRow
	if err := g.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]*Target, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toDomain())
	}
	return out, nil
}

func (g *gormRepository) ListTargetsPublic(ctx context.Context, areaSlug string) ([]*Target, error) {
	if areaSlug == "" {
		return g.listTargets(ctx, "", nil)
	}
	return g.listTargets(ctx, "a.slug = ?", areaSlug)
}

func (g *gormRepository) ListTargetsByPosko(ctx context.Context, poskoID int64) ([]*Target, error) {
	return g.listTargets(ctx, "t.posko_id = ?", poskoID)
}

func (g *gormRepository) CreateTarget(ctx context.Context, poskoID int64, d TargetData) (*Target, error) {
	var id int64
	err := g.db.WithContext(ctx).Raw(
		`INSERT INTO target_locations (posko_id, name, notes, lat, lng) VALUES (?, ?, ?, ?, ?) RETURNING id`,
		poskoID, d.Name, nullable(d.Notes), d.Lat, d.Lng,
	).Scan(&id).Error
	if err != nil {
		return nil, err
	}
	return g.findTarget(ctx, id)
}

func (g *gormRepository) UpdateTarget(ctx context.Context, poskoID, id int64, p TargetPatch) (*Target, error) {
	updates := map[string]any{"updated_at": gorm.Expr("now()")}
	if p.Name != nil {
		updates["name"] = *p.Name
	}
	if p.Notes != nil {
		updates["notes"] = nullable(*p.Notes)
	}
	if p.Lat != nil && p.Lng != nil {
		updates["lat"] = *p.Lat
		updates["lng"] = *p.Lng
	}
	res := g.db.WithContext(ctx).Table("target_locations").
		Where("id = ? AND posko_id = ?", id, poskoID).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return g.findTarget(ctx, id)
}

func (g *gormRepository) DeleteTarget(ctx context.Context, poskoID, id int64) error {
	res := g.db.WithContext(ctx).Exec(`DELETE FROM target_locations WHERE id = ? AND posko_id = ?`, id, poskoID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Package access berisi jalur akses menuju posko (garis GeoJSON) dan lokasi
// sasaran penyaluran bantuan, keduanya milik satu posko.
//
// Aturan akses yang paling penting: posko yang diubah SELALU berasal dari
// posko_id di dalam token, tidak pernah dari URL atau isi permintaan. Data
// posko lain dianggap tidak ada (404), bukan "dilarang" (403).
package access

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

const (
	KindMain        = "main"
	KindAlternative = "alternative"

	StatusNoReport = "no_report"
	LabelNoReport  = "belum ada laporan kerusakan"
	StatusReported = "reported_issue"
	LabelReported  = "terdapat kerusakan terverifikasi"
	StatusPassable = "passable"
	LabelPassable  = "laporan terverifikasi menyatakan dapat dilalui"
)

var ErrNotFound = errors.New("access: tidak ditemukan")

// ValidationError membawa pesan per kolom (kunci = nama field JSON).
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "access: data tidak valid" }

type Route struct {
	ID          int64
	PoskoID     int64
	AreaSlug    string
	Name        string
	Description string // "" bila belum diisi
	Kind        string
	Geometry    json.RawMessage // GeoJSON LineString, koordinat [bujur, lintang]
	UpdatedAt   time.Time
	Status      string
	StatusLabel string
}

type Target struct {
	ID        int64
	PoskoID   int64
	AreaSlug  string
	Name      string
	Notes     string // "" bila belum diisi
	Lat       float64
	Lng       float64
	UpdatedAt time.Time
}

// RouteStatus berasal dari laporan jalan terverifikasi yang terkait dengan
// jalur: ditautkan lewat access_route_id, atau berada dalam RoadReportRadiusM
// dari geometrinya (lihat ApplyRoadPoints).
func RouteStatus(route *Route) (code, label string) {
	if route.Status != "" && route.StatusLabel != "" {
		return route.Status, route.StatusLabel
	}
	return StatusNoReport, LabelNoReport
}

// ---- masukan dari handler (belum divalidasi) ----

type RouteInput struct {
	Name        string
	Description string
	Kind        string // "" = alternative
	Geometry    json.RawMessage
}

// RoutePatch: field nil/kosong berarti tidak diubah. Description "" = dikosongkan.
type RoutePatch struct {
	Name        *string
	Description *string
	Kind        *string
	Geometry    json.RawMessage
}

type TargetInput struct {
	Name  string
	Notes string
	Lat   *float64
	Lng   *float64
}

// TargetPatch: field nil berarti tidak diubah. Notes "" = dikosongkan.
type TargetPatch struct {
	Name  *string
	Notes *string
	Lat   *float64
	Lng   *float64
}

// ---- data yang sudah divalidasi dan siap disimpan ----

type RouteData struct {
	Name        string
	Description string
	Kind        string
	Geometry    json.RawMessage
}

type TargetData struct {
	Name  string
	Notes string
	Lat   float64
	Lng   float64
}

// Repository: semua operasi tulis dan baca-milik memakai poskoID dari token.
// Baris milik posko lain mengembalikan ErrNotFound.
type Repository interface {
	ListRoutesPublic(ctx context.Context, areaSlug string) ([]*Route, error)
	ListRoutesByPosko(ctx context.Context, poskoID int64) ([]*Route, error)
	CreateRoute(ctx context.Context, poskoID int64, d RouteData) (*Route, error)
	UpdateRoute(ctx context.Context, poskoID, id int64, p RoutePatch) (*Route, error)
	DeleteRoute(ctx context.Context, poskoID, id int64) error

	// ListVerifiedRoadPoints mengembalikan semua laporan jalan berstatus
	// terverifikasi di satu wilayah ("" = semua wilayah), tanpa batas jumlah
	// supaya tidak ada titik yang terlewat.
	ListVerifiedRoadPoints(ctx context.Context, areaSlug string) ([]RoadPoint, error)

	ListTargetsPublic(ctx context.Context, areaSlug string) ([]*Target, error)
	ListTargetsByPosko(ctx context.Context, poskoID int64) ([]*Target, error)
	CreateTarget(ctx context.Context, poskoID int64, d TargetData) (*Target, error)
	UpdateTarget(ctx context.Context, poskoID, id int64, p TargetPatch) (*Target, error)
	DeleteTarget(ctx context.Context, poskoID, id int64) error
}

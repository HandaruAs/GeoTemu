package access

import (
	"encoding/json"
	"math"
	"time"
)

// RoadReportRadiusM adalah jarak maksimum (meter) antara titik jalan rusak
// terverifikasi dan garis jalur supaya titik itu dianggap berada di jalur
// tersebut. Nilainya sama dengan ambang penyingkiran rute di modul routing.
//
// Titik yang jaraknya lebih dari ini tidak memengaruhi status jalur. Titik
// yang sengaja ditautkan relawan lewat access_route_id tetap dihitung berapa
// pun jaraknya (lihat query status di repository.go).
const RoadReportRadiusM = 40.0

const metersPerDegreeLat = 111320.0

// RoadPoint adalah satu laporan jalan yang sudah diverifikasi koordinator.
type RoadPoint struct {
	Lat          float64
	Lng          float64
	RepairStatus string // damaged | under_repair | passable
	UpdatedAt    time.Time
}

// statusRank mengurutkan status dari yang paling aman ke yang paling berat:
// belum ada laporan (0) < laporan menyatakan dapat dilalui (1) < ada kerusakan (2).
func statusRank(code string) int {
	switch code {
	case StatusReported:
		return 2
	case StatusPassable:
		return 1
	}
	return 0
}

func statusFromRank(rank int) (code, label string) {
	switch rank {
	case 2:
		return StatusReported, LabelReported
	case 1:
		return StatusPassable, LabelPassable
	}
	return StatusNoReport, LabelNoReport
}

func pointRank(p RoadPoint) int {
	if p.RepairStatus == "passable" {
		return 1
	}
	return 2
}

// routeLine adalah geometri jalur yang sudah dibaca, berikut kotak
// pembatasnya untuk menyaring titik yang jelas jauh sebelum dihitung presisi.
type routeLine struct {
	pts                            [][2]float64 // [lintang, bujur]
	minLat, maxLat, minLng, maxLng float64
}

// parseRouteLine membaca GeoJSON LineString (koordinat [bujur, lintang]).
// Geometri yang rusak dilewati, bukan dianggap error.
func parseRouteLine(raw json.RawMessage) (routeLine, bool) {
	var g struct {
		Type        string      `json:"type"`
		Coordinates [][]float64 `json:"coordinates"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &g) != nil || g.Type != "LineString" || len(g.Coordinates) < 2 {
		return routeLine{}, false
	}
	line := routeLine{
		pts:    make([][2]float64, 0, len(g.Coordinates)),
		minLat: math.Inf(1), maxLat: math.Inf(-1),
		minLng: math.Inf(1), maxLng: math.Inf(-1),
	}
	for _, c := range g.Coordinates {
		if len(c) < 2 {
			return routeLine{}, false
		}
		lat, lng := c[1], c[0]
		line.pts = append(line.pts, [2]float64{lat, lng})
		line.minLat, line.maxLat = math.Min(line.minLat, lat), math.Max(line.maxLat, lat)
		line.minLng, line.maxLng = math.Min(line.minLng, lng), math.Max(line.maxLng, lng)
	}
	return line, true
}

// distanceMeters menghitung jarak terdekat titik p ke garis, memakai proyeksi
// lokal di sekitar p (cukup akurat untuk puluhan meter).
func distanceMeters(p RoadPoint, pts [][2]float64) float64 {
	cosLat := math.Cos(p.Lat * math.Pi / 180)
	offset := func(pt [2]float64) (x, y float64) {
		return (pt[1] - p.Lng) * metersPerDegreeLat * cosLat, (pt[0] - p.Lat) * metersPerDegreeLat
	}
	nearest := math.Inf(1)
	for i := 1; i < len(pts); i++ {
		ax, ay := offset(pts[i-1])
		bx, by := offset(pts[i])
		dx, dy := bx-ax, by-ay
		t := 0.0
		if square := dx*dx + dy*dy; square > 0 {
			t = math.Max(0, math.Min(1, -(ax*dx+ay*dy)/square))
		}
		nearest = math.Min(nearest, math.Hypot(ax+t*dx, ay+t*dy))
	}
	return nearest
}

func nearLine(p RoadPoint, line routeLine) bool {
	// Penyaringan kasar: titik di luar kotak pembatas (diberi bantalan) pasti
	// lebih jauh dari radius. Dilewati dekat kutub, tempat bujur tidak berarti.
	if cosLat := math.Cos(p.Lat * math.Pi / 180); cosLat > 0.01 {
		latPad := RoadReportRadiusM / metersPerDegreeLat * 1.5
		lngPad := latPad / cosLat
		if p.Lat < line.minLat-latPad || p.Lat > line.maxLat+latPad ||
			p.Lng < line.minLng-lngPad || p.Lng > line.maxLng+lngPad {
			return false
		}
	}
	return distanceMeters(p, line.pts) <= RoadReportRadiusM
}

// ApplyRoadPoints memperbarui Status, StatusLabel, dan UpdatedAt tiap jalur
// berdasarkan titik terverifikasi yang berada dalam RoadReportRadiusM dari
// geometrinya. Status yang sudah ada (dari laporan yang ditautkan lewat
// access_route_id) tidak pernah diturunkan: yang dipakai selalu yang terberat.
//
//   - ada titik belum dapat dilalui di dekat jalur  -> terdapat kerusakan terverifikasi
//   - hanya titik dapat dilalui di dekat jalur      -> laporan menyatakan dapat dilalui
//   - tidak ada titik di dekat jalur                -> status tidak diubah
func ApplyRoadPoints(routes []*Route, points []RoadPoint) {
	if len(points) == 0 {
		return
	}
	for _, r := range routes {
		line, ok := parseRouteLine(r.Geometry)
		if !ok {
			continue
		}
		rank := statusRank(r.Status)
		updated := r.UpdatedAt
		matched := false
		for _, p := range points {
			if !nearLine(p, line) {
				continue
			}
			matched = true
			rank = max(rank, pointRank(p))
			if p.UpdatedAt.After(updated) {
				updated = p.UpdatedAt
			}
		}
		if !matched {
			continue
		}
		r.Status, r.StatusLabel = statusFromRank(rank)
		r.UpdatedAt = updated
	}
}

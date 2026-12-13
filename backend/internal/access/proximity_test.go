package access

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Jalur lurus searah bujur di lintang -8.10, dari 113.90 sampai 113.95.
const flatLine = `{"type":"LineString","coordinates":[[113.90,-8.10],[113.95,-8.10]]}`

var t0 = time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

func newRoute(geometry string) *Route {
	return &Route{ID: 1, AreaSlug: "raung", Name: "Jalur", Geometry: []byte(geometry), UpdatedAt: t0}
}

// pointAt membuat titik yang berjarak metersNorth meter ke utara dari garis flatLine.
func pointAt(lng, metersNorth float64, repair string, updated time.Time) RoadPoint {
	return RoadPoint{Lat: -8.10 + metersNorth/metersPerDegreeLat, Lng: lng, RepairStatus: repair, UpdatedAt: updated}
}

func TestApplyRoadPoints_WithinRadiusMarksRoute(t *testing.T) {
	r := newRoute(flatLine)
	ApplyRoadPoints([]*Route{r}, []RoadPoint{pointAt(113.92, 39, "damaged", t0.Add(time.Hour))})
	if r.Status != StatusReported || r.StatusLabel != "terdapat kerusakan terverifikasi" {
		t.Fatalf("titik 39 m harus menandai jalur: %q / %q", r.Status, r.StatusLabel)
	}
	if !r.UpdatedAt.Equal(t0.Add(time.Hour)) {
		t.Errorf("updated_at harus mengikuti titik yang lebih baru, dapat %v", r.UpdatedAt)
	}
}

func TestApplyRoadPoints_BeyondRadiusLeavesRouteUntouched(t *testing.T) {
	r := newRoute(flatLine)
	ApplyRoadPoints([]*Route{r}, []RoadPoint{pointAt(113.92, 41, "damaged", t0.Add(time.Hour))})
	if r.Status != "" || r.StatusLabel != "" || !r.UpdatedAt.Equal(t0) {
		t.Fatalf("titik 41 m tidak boleh mengubah jalur: %+v", r)
	}
	if code, label := RouteStatus(r); code != StatusNoReport || label != "belum ada laporan kerusakan" {
		t.Errorf("jalur tanpa laporan harus tetap belum ada laporan: %q / %q", code, label)
	}
}

func TestApplyRoadPoints_PointBeyondSegmentEndUsesEndpoint(t *testing.T) {
	// 100 m di timur ujung jalur: lebih jauh dari radius.
	farLng := 113.95 + 100/(metersPerDegreeLat*0.9900)
	r := newRoute(flatLine)
	ApplyRoadPoints([]*Route{r}, []RoadPoint{{Lat: -8.10, Lng: farLng, RepairStatus: "damaged", UpdatedAt: t0}})
	if r.Status != "" {
		t.Errorf("titik 100 m dari ujung tidak boleh menandai jalur, dapat %q", r.Status)
	}
	// 20 m di timur ujung jalur: masih dalam radius.
	nearLng := 113.95 + 20/(metersPerDegreeLat*0.9900)
	ApplyRoadPoints([]*Route{r}, []RoadPoint{{Lat: -8.10, Lng: nearLng, RepairStatus: "damaged", UpdatedAt: t0}})
	if r.Status != StatusReported {
		t.Errorf("titik 20 m dari ujung harus menandai jalur, dapat %q", r.Status)
	}
}

func TestApplyRoadPoints_Severity(t *testing.T) {
	cases := []struct {
		name   string
		repair []string
		want   string
	}{
		{"hanya dapat dilalui", []string{"passable"}, StatusPassable},
		{"sedang diperbaiki", []string{"under_repair"}, StatusReported},
		{"rusak", []string{"damaged"}, StatusReported},
		{"campuran: rusak menang", []string{"passable", "damaged"}, StatusReported},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRoute(flatLine)
			var pts []RoadPoint
			for _, rs := range c.repair {
				pts = append(pts, pointAt(113.92, 10, rs, t0))
			}
			ApplyRoadPoints([]*Route{r}, pts)
			if r.Status != c.want {
				t.Errorf("status %q, mau %q", r.Status, c.want)
			}
		})
	}
}

func TestApplyRoadPoints_NeverDowngradesLinkedStatus(t *testing.T) {
	// Laporan yang ditautkan lewat access_route_id sudah menyatakan ada kerusakan.
	r := newRoute(flatLine)
	r.Status, r.StatusLabel = StatusReported, LabelReported
	ApplyRoadPoints([]*Route{r}, []RoadPoint{pointAt(113.92, 5, "passable", t0.Add(time.Hour))})
	if r.Status != StatusReported {
		t.Fatalf("titik dapat dilalui tidak boleh menurunkan status tertaut: %q", r.Status)
	}
}

func TestApplyRoadPoints_SkipsBrokenGeometryAndKeepsOthers(t *testing.T) {
	bad := newRoute(`{"type":"Point","coordinates":[113.9,-8.1]}`)
	empty := newRoute("")
	good := newRoute(flatLine)
	ApplyRoadPoints([]*Route{bad, empty, good}, []RoadPoint{pointAt(113.92, 5, "damaged", t0)})
	if bad.Status != "" || empty.Status != "" {
		t.Errorf("geometri rusak harus dilewati: %q %q", bad.Status, empty.Status)
	}
	if good.Status != StatusReported {
		t.Errorf("jalur yang valid tetap harus dinilai, dapat %q", good.Status)
	}
}

func TestApplyRoadPoints_NoPointsChangesNothing(t *testing.T) {
	r := newRoute(flatLine)
	ApplyRoadPoints([]*Route{r}, nil)
	if r.Status != "" || !r.UpdatedAt.Equal(t0) {
		t.Fatalf("tanpa titik, jalur tidak boleh berubah: %+v", r)
	}
}

func TestService_AnnotateUsesOnlyPointsOfSameArea(t *testing.T) {
	repo := newFakeRepo()
	repo.points["semeru"] = []RoadPoint{pointAt(113.92, 5, "damaged", t0)}
	r := newRoute(flatLine) // wilayah raung
	if err := NewService(repo).annotate(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if r.Status != "" {
		t.Fatalf("titik wilayah lain tidak boleh memengaruhi jalur raung: %q", r.Status)
	}
	repo.points["raung"] = []RoadPoint{pointAt(113.92, 5, "damaged", t0)}
	if err := NewService(repo).annotate(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if r.Status != StatusReported {
		t.Fatalf("titik wilayah yang sama harus memengaruhi jalur: %q", r.Status)
	}
}

func TestService_AnnotateFailsLoudlyWhenPointsUnavailable(t *testing.T) {
	repo := newFakeRepo()
	repo.pointsErr = errors.New("db mati")
	if err := NewService(repo).annotate(context.Background(), newRoute(flatLine)); err == nil {
		t.Fatal("kegagalan membaca titik harus dikembalikan, bukan ditelan")
	}
}

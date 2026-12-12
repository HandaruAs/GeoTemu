package access

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestNormalizeLineString(t *testing.T) {
	manyPoints := func(n int) string {
		pts := make([]string, n)
		for i := range pts {
			pts[i] = fmt.Sprintf("[%.5f,-8.1]", 113.9+float64(i)*0.0001)
		}
		return `{"type":"LineString","coordinates":[` + strings.Join(pts, ",") + `]}`
	}

	cases := []struct {
		name    string
		in      string
		wantErr string // potongan pesan; "" = harus valid
	}{
		{"valid", `{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}`, ""},
		{"valid dengan spasi dan urutan kunci terbalik", ` { "coordinates" : [[113.9,-8.1],[113.95,-8.12]], "type":"LineString" } `, ""},
		{"valid tepat batas titik", manyPoints(maxRoutePoints), ""},
		{"kosong", ``, "Wajib diisi"},
		{"null", `null`, "LineString"},
		{"Feature ditolak", `{"type":"Feature","properties":{},"geometry":{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}}`, "bukan Feature"},
		{"bukan LineString", `{"type":"Point","coordinates":[113.9,-8.1]}`, "LineString"},
		{"koordinat string", `{"type":"LineString","coordinates":"abc"}`, "LineString"},
		{"satu titik", `{"type":"LineString","coordinates":[[113.9,-8.1]]}`, "minimal"},
		{"terlalu banyak titik", manyPoints(maxRoutePoints + 1), "maksimal"},
		{"titik 3 dimensi", `{"type":"LineString","coordinates":[[113.9,-8.1,100],[113.95,-8.12,90]]}`, "[bujur, lintang]"},
		{"titik 1 elemen", `{"type":"LineString","coordinates":[[113.9],[113.95,-8.12]]}`, "[bujur, lintang]"},
		{"lintang bujur tertukar", `{"type":"LineString","coordinates":[[-8.1,113.9],[-8.12,113.95]]}`, "Urutan harus"},
		{"di luar Indonesia", `{"type":"LineString","coordinates":[[2.35,48.85],[2.36,48.86]]}`, "Indonesia"},
		{"semua titik sama", `{"type":"LineString","coordinates":[[113.9,-8.1],[113.9,-8.1]]}`, "panjang"},
		{"anggota tambahan", `{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]],"bbox":[1,2,3,4]}`, "LineString"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, msg := normalizeLineString(json.RawMessage(c.in))
			if c.wantErr == "" {
				if msg != "" {
					t.Fatalf("seharusnya valid, dapat: %s", msg)
				}
				var g struct {
					Type        string      `json:"type"`
					Coordinates [][]float64 `json:"coordinates"`
				}
				if err := json.Unmarshal(out, &g); err != nil || g.Type != "LineString" || len(g.Coordinates) < 2 {
					t.Fatalf("hasil baku tidak benar: %s (%v)", out, err)
				}
				return
			}
			if msg == "" || !strings.Contains(strings.ToLower(msg), strings.ToLower(c.wantErr)) {
				t.Fatalf("pesan %q tidak memuat %q", msg, c.wantErr)
			}
			if out != nil {
				t.Errorf("geometri yang ditolak tidak boleh mengembalikan hasil: %s", out)
			}
		})
	}
}

func TestValidateRoute_DefaultsAndLimits(t *testing.T) {
	g := json.RawMessage(`{"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}`)

	d, f := validateRoute(RouteInput{Name: "  Jalur Utara  ", Geometry: g})
	if len(f) != 0 {
		t.Fatalf("seharusnya valid: %v", f)
	}
	if d.Name != "Jalur Utara" || d.Kind != KindAlternative {
		t.Errorf("name di-trim dan kind default alternative, dapat %+v", d)
	}

	_, f = validateRoute(RouteInput{Name: "", Geometry: g})
	if f["name"] == "" {
		t.Error("nama kosong harus ditolak")
	}
	_, f = validateRoute(RouteInput{Name: strings.Repeat("a", maxNameLen+1), Geometry: g})
	if f["name"] == "" {
		t.Error("nama terlalu panjang harus ditolak")
	}
	_, f = validateRoute(RouteInput{Name: "x", Kind: "primary", Geometry: g})
	if f["kind"] == "" {
		t.Error("kind tidak dikenal harus ditolak")
	}
	_, f = validateRoute(RouteInput{Name: "x", Description: "baris1\nbaris2", Geometry: g})
	if f["description"] == "" {
		t.Error("deskripsi multi-baris harus ditolak")
	}
	_, f = validateRoute(RouteInput{Name: "x"})
	if f["geometry"] == "" {
		t.Error("geometri wajib")
	}
}

func TestRouteStatus(t *testing.T) {
	tests := []struct {
		name  string
		route *Route
		code  string
		label string
	}{
		{name: "tanpa laporan", route: &Route{}, code: StatusNoReport, label: LabelNoReport},
		{name: "ada kerusakan", route: &Route{Status: StatusReported, StatusLabel: LabelReported}, code: StatusReported, label: LabelReported},
		{name: "dapat dilalui", route: &Route{Status: StatusPassable, StatusLabel: LabelPassable}, code: StatusPassable, label: LabelPassable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			code, label := RouteStatus(test.route)
			if code != test.code || label != test.label {
				t.Errorf("RouteStatus() = %q / %q, want %q / %q", code, label, test.code, test.label)
			}
		})
	}
}

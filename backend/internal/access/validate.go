package access

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"geotemu/backend/internal/platform"
)

const (
	maxNameLen        = 150
	maxRouteDescLen   = 500
	maxTargetNotesLen = 500
	maxRoutePoints    = 500
)

// normalizeLineString memeriksa geometri GeoJSON LineString dan mengembalikan
// bentuk bakunya ({"type","coordinates"} saja). Koordinat harus [bujur, lintang]
// dan berada di wilayah Indonesia; lintang/bujur yang tertukar otomatis ditolak.
func normalizeLineString(raw json.RawMessage) (json.RawMessage, string) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, "Wajib diisi."
	}
	const bentuk = `Kirim geometri GeoJSON LineString saja, contoh {"type":"LineString","coordinates":[[113.9,-8.1],[113.95,-8.12]]}, bukan Feature.`

	var g struct {
		Type        string      `json:"type"`
		Coordinates [][]float64 `json:"coordinates"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&g); err != nil || g.Type != "LineString" {
		return nil, bentuk
	}
	n := len(g.Coordinates)
	switch {
	case n < 2:
		return nil, "Jalur minimal terdiri dari 2 titik."
	case n > maxRoutePoints:
		return nil, fmt.Sprintf("Jalur maksimal %d titik.", maxRoutePoints)
	}
	distinct := false
	for i, pt := range g.Coordinates {
		if len(pt) != 2 {
			return nil, fmt.Sprintf("Titik ke-%d harus berbentuk [bujur, lintang].", i+1)
		}
		if m := platform.LngProblem(pt[0]); m != "" {
			return nil, fmt.Sprintf("Titik ke-%d: %s Urutan harus [bujur, lintang].", i+1, m)
		}
		if m := platform.LatProblem(pt[1]); m != "" {
			return nil, fmt.Sprintf("Titik ke-%d: %s Urutan harus [bujur, lintang].", i+1, m)
		}
		if pt[0] != g.Coordinates[0][0] || pt[1] != g.Coordinates[0][1] {
			distinct = true
		}
	}
	if !distinct {
		return nil, "Semua titik jalur sama; jalur harus memiliki panjang."
	}
	out, err := json.Marshal(struct {
		Type        string      `json:"type"`
		Coordinates [][]float64 `json:"coordinates"`
	}{"LineString", g.Coordinates})
	if err != nil {
		return nil, bentuk
	}
	return out, ""
}

func validKind(k string) bool { return k == KindMain || k == KindAlternative }

// optionalTextProblem: teks boleh kosong, tapi bila diisi harus satu baris dan tidak melebihi batas.
func optionalTextProblem(v string, max int) string {
	if v == "" {
		return ""
	}
	return platform.TextProblem(v, max)
}

func validateRoute(in RouteInput) (RouteData, map[string]string) {
	f := map[string]string{}
	d := RouteData{
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		Kind:        strings.TrimSpace(in.Kind),
	}
	if m := platform.TextProblem(d.Name, maxNameLen); m != "" {
		f["name"] = m
	}
	if m := optionalTextProblem(d.Description, maxRouteDescLen); m != "" {
		f["description"] = m
	}
	if d.Kind == "" {
		d.Kind = KindAlternative
	} else if !validKind(d.Kind) {
		f["kind"] = `Harus "main" atau "alternative".`
	}
	g, m := normalizeLineString(in.Geometry)
	if m != "" {
		f["geometry"] = m
	}
	d.Geometry = g
	return d, f
}

func validateRoutePatch(in RoutePatch) (RoutePatch, map[string]string) {
	f := map[string]string{}
	var out RoutePatch
	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if m := platform.TextProblem(v, maxNameLen); m != "" {
			f["name"] = m
		} else {
			out.Name = &v
		}
	}
	if in.Description != nil {
		v := strings.TrimSpace(*in.Description)
		if m := optionalTextProblem(v, maxRouteDescLen); m != "" {
			f["description"] = m
		} else {
			out.Description = &v
		}
	}
	if in.Kind != nil {
		v := strings.TrimSpace(*in.Kind)
		if !validKind(v) {
			f["kind"] = `Harus "main" atau "alternative".`
		} else {
			out.Kind = &v
		}
	}
	if in.Geometry != nil {
		g, m := normalizeLineString(in.Geometry)
		if m != "" {
			f["geometry"] = m
		} else {
			out.Geometry = g
		}
	}
	if in.Name == nil && in.Description == nil && in.Kind == nil && in.Geometry == nil {
		f["body"] = "Tidak ada field yang diubah."
	}
	return out, f
}

func validateTarget(in TargetInput) (TargetData, map[string]string) {
	f := map[string]string{}
	d := TargetData{Name: strings.TrimSpace(in.Name), Notes: strings.TrimSpace(in.Notes)}
	if m := platform.TextProblem(d.Name, maxNameLen); m != "" {
		f["name"] = m
	}
	if m := optionalTextProblem(d.Notes, maxTargetNotesLen); m != "" {
		f["notes"] = m
	}
	if in.Lat == nil {
		f["lat"] = "Wajib diisi."
	} else if m := platform.LatProblem(*in.Lat); m != "" {
		f["lat"] = m
	} else {
		d.Lat = *in.Lat
	}
	if in.Lng == nil {
		f["lng"] = "Wajib diisi."
	} else if m := platform.LngProblem(*in.Lng); m != "" {
		f["lng"] = m
	} else {
		d.Lng = *in.Lng
	}
	return d, f
}

func validateTargetPatch(in TargetPatch) (TargetPatch, map[string]string) {
	f := map[string]string{}
	var out TargetPatch
	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if m := platform.TextProblem(v, maxNameLen); m != "" {
			f["name"] = m
		} else {
			out.Name = &v
		}
	}
	if in.Notes != nil {
		v := strings.TrimSpace(*in.Notes)
		if m := optionalTextProblem(v, maxTargetNotesLen); m != "" {
			f["notes"] = m
		} else {
			out.Notes = &v
		}
	}
	// Lintang dan bujur hanya boleh diubah bersamaan, agar titik tidak
	// berpindah setengah-setengah.
	switch {
	case in.Lat != nil && in.Lng == nil:
		f["lng"] = "Lintang dan bujur harus dikirim bersamaan."
	case in.Lng != nil && in.Lat == nil:
		f["lat"] = "Lintang dan bujur harus dikirim bersamaan."
	case in.Lat != nil && in.Lng != nil:
		if m := platform.LatProblem(*in.Lat); m != "" {
			f["lat"] = m
		}
		if m := platform.LngProblem(*in.Lng); m != "" {
			f["lng"] = m
		}
		if _, bad := f["lat"]; !bad {
			if _, bad := f["lng"]; !bad {
				lat, lng := *in.Lat, *in.Lng
				out.Lat, out.Lng = &lat, &lng
			}
		}
	}
	if in.Name == nil && in.Notes == nil && in.Lat == nil && in.Lng == nil {
		f["body"] = "Tidak ada field yang diubah."
	}
	return out, f
}

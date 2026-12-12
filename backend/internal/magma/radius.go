package magma

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

type radiusRestriction struct {
	Lat    float64 `json:"lat"`
	Lng    float64 `json:"lng"`
	Meters float64 `json:"meters"`
}

var (
	clauseBoundary = regexp.MustCompile(`[.;]\s+|[\r\n]+`)
	radiusDistance = regexp.MustCompile(`(?i)\bradius\s+(\d+(?:[,.]\d+)?)\s*(km|kilometer|meter|m)\b`)
	craterContext  = regexp.MustCompile(`(?i)\b(kawah|puncak|pusat erupsi)\b`)
	sectorContext  = regexp.MustCompile(`(?i)\b(sektor|arah|aliran sungai|tepi sungai|sempadan|alur|lembah|besuk)\b`)
	restriction    = regexp.MustCompile(`(?i)\b(dilarang|tidak\s+(diperbolehkan|diizinkan|boleh|beraktivitas|mendekati|melakukan\s+(aktivitas|kegiatan)|memasuki))\b`)
	permission     = regexp.MustCompile(`(?i)\btidak\s+dilarang\b`)
)

func extractRadius(recommendation string, lat, lng float64) *radiusRestriction {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.Abs(lat) > 90 || math.Abs(lng) > 180 || (lat == 0 && lng == 0) {
		return nil
	}
	var result *radiusRestriction
	for _, clause := range clauseBoundary.Split(recommendation, -1) {
		matches := radiusDistance.FindAllStringSubmatch(clause, -1)
		if len(matches) != 1 || !craterContext.MatchString(clause) ||
			!restriction.MatchString(clause) || permission.MatchString(clause) || sectorContext.MatchString(clause) {
			continue
		}
		value, err := strconv.ParseFloat(strings.ReplaceAll(matches[0][1], ",", "."), 64)
		if err != nil || value <= 0 {
			continue
		}
		switch strings.ToLower(matches[0][2]) {
		case "km", "kilometer":
			value *= 1000
		}
		if result != nil && result.Meters != value {
			return nil
		}
		result = &radiusRestriction{Lat: lat, Lng: lng, Meters: value}
	}
	return result
}

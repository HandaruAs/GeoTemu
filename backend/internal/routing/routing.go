package routing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"geotemu/backend/internal/platform"
)

type point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func (p point) valid() bool {
	return math.Abs(p.Lat) <= 90 && math.Abs(p.Lng) <= 180
}

type route struct {
	Shelter  string       `json:"shelter"`
	Name     string       `json:"name"`
	Line     [][2]float64 `json:"line"` // Leaflet order: latitude, longitude.
	KM       float64      `json:"distance_km"`
	Nearby   int          `json:"nearby_closures"`
	Exposure *exposure    `json:"exposure,omitempty"`
	Score    float64      `json:"-"`
}

type hazardLayer struct {
	Hazard      string          `json:"hazard"`
	HazardKey   string          `json:"hazard_key"`
	InsideM     int             `json:"inside_m"`
	InsideShare float64         `json:"inside_share"`
	Properties  json.RawMessage `json:"properties"`
}

type exposure struct {
	Area           string        `json:"area"`
	LengthM        int           `json:"length_m"`
	NearestCraterM *int          `json:"nearest_crater_m"`
	Layers         []hazardLayer `json:"layers"`
	Missing        []string      `json:"missing"`
}

type request struct {
	Area    string  `json:"area"`
	Origin  *point  `json:"origin"`
	Demo    bool    `json:"demo"`
	Blocked []point `json:"blocked"`
}

type handler struct {
	db     *gorm.DB
	client *http.Client
	url    string
	demo   bool
}

func Register(api *gin.RouterGroup, db *gorm.DB, development bool) {
	url := os.Getenv("GEOTEMU_ML_URL")
	if url == "" {
		url = "http://127.0.0.1:8091"
	}
	h := handler{db, &http.Client{
		Timeout:       8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, strings.TrimRight(url, "/"), development && os.Getenv("GEOTEMU_ROUTING_DEMO") == "1"}
	api.POST("/routing/recommendations", h.recommend)
	api.GET("/research/volcano-risk/:area", h.volcanoRisk)
	api.GET("/research/magma-zones/:area", h.magmaZones)
	api.GET("/research/hazard/:area", h.hazard)
}

func (h handler) volcanoRisk(c *gin.Context) {
	h.researchData(c, "/risk/", "risk_unavailable", "Model arsip MAGMA belum tersedia.")
}

func (h handler) magmaZones(c *gin.Context) {
	h.researchData(c, "/magma-zones/", "zones_unavailable", "Data titik zonasi MAGMA belum tersedia.")
}

func (h handler) hazard(c *gin.Context) {
	h.researchData(c, "/hazard/", "hazard_unavailable", "Lapisan bahaya belum tersedia.")
}

func (h handler) researchData(c *gin.Context, path, code, message string) {
	area := c.Param("area")
	if area != "raung" && area != "semeru" {
		platform.NotFound(c, "Kawasan tidak tersedia.")
		return
	}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, h.url+path+area, nil)
	if err != nil {
		platform.Internal(c)
		return
	}
	resp, err := h.client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		var estimate json.RawMessage
		if resp.StatusCode == http.StatusOK && json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&estimate) == nil {
			platform.OK(c, http.StatusOK, estimate)
			return
		}
	}
	platform.Fail(c, http.StatusServiceUnavailable, code, message)
}

func (h handler) recommend(c *gin.Context) {
	var req request
	if !platform.DecodeJSON(c, &req) {
		return
	}
	if req.Area != "raung" && req.Area != "semeru" {
		platform.BadRequest(c, "Kawasan tidak tersedia.")
		return
	}
	if req.Demo && (!h.demo || req.Area != "raung") {
		platform.NotFound(c, "Simulasi tidak tersedia di kawasan ini.")
		return
	}
	if req.Origin == nil || !req.Origin.valid() || len(req.Blocked) > 100 ||
		slices.ContainsFunc(req.Blocked, func(p point) bool { return !p.valid() }) {
		platform.BadRequest(c, "Titik awal atau titik penutupan tidak valid.")
		return
	}

	ctx := c.Request.Context()
	var routes []route
	if req.Demo {
		routes = demoRoutes()
	} else {
		var err error
		routes, req.Blocked, err = h.load(ctx, req.Area, req.Blocked)
		if err != nil {
			platform.Internal(c)
			return
		}
	}

	candidates := make([]route, 0)
	for _, candidate := range routes {
		if len(candidate.Line) < 2 || meters(*req.Origin, latLng(candidate.Line[0])) > 150 {
			continue
		}
		candidate.KM = length(candidate.Line) / 1000
		if candidate.KM <= 0 {
			continue
		}
		if checkClosures(&candidate, req.Blocked) {
			candidates = append(candidates, candidate)
		}
	}
	source := ""
	if len(candidates) > 0 {
		var err error
		if source, err = h.score(ctx, req.Demo, candidates); err != nil {
			platform.Fail(c, http.StatusServiceUnavailable, "model_unavailable", "Model Python belum tersedia untuk mode ini.")
			return
		}
		h.exposure(ctx, req.Area, candidates)
		slices.SortStableFunc(candidates, byExposure)
	}
	platform.OK(c, http.StatusOK, gin.H{
		"demo": req.Demo, "routes": candidates,
		"score_source": source, "exposure_calibrated": false,
	})
}

func (h handler) load(ctx context.Context, area string, closed []point) ([]route, []point, error) {
	var rows []struct {
		Shelter, Name, Geometry string
		Lat, Lng                float64
	}
	db := h.db.WithContext(ctx)
	if err := db.Raw(`
		SELECT p.name AS shelter, r.name, r.geometry::text, p.lat, p.lng
		FROM access_routes r JOIN poskos p ON p.id = r.posko_id JOIN areas a ON a.id = p.area_id
		WHERE a.slug = ? AND p.operational_status = 'open' ORDER BY r.id LIMIT 100
	`, area).Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	var verified []point
	if err := db.Raw(`
		SELECT rr.lat, rr.lng FROM road_reports rr
		JOIN poskos p ON p.id = rr.posko_id JOIN areas a ON a.id = p.area_id
		WHERE a.slug = ? AND rr.status = 'verified' AND rr.repair_status <> 'passable'
	`, area).Scan(&verified).Error; err != nil {
		return nil, nil, err
	}
	routes := make([]route, 0, len(rows))
	for _, row := range rows {
		line := parseLine(row.Geometry)
		if len(line) < 2 || meters(point{row.Lat, row.Lng}, latLng(line[len(line)-1])) > 150 {
			continue
		}
		routes = append(routes, route{Shelter: row.Shelter, Name: row.Name, Line: line})
	}
	return routes, append(closed, verified...), nil
}

func parseLine(raw string) [][2]float64 {
	var geometry struct {
		Type        string
		Coordinates [][]float64
	}
	if json.Unmarshal([]byte(raw), &geometry) != nil || geometry.Type != "LineString" {
		return nil
	}
	line := make([][2]float64, 0, len(geometry.Coordinates))
	for _, xy := range geometry.Coordinates {
		if len(xy) < 2 || !(point{xy[1], xy[0]}).valid() {
			return nil
		}
		line = append(line, [2]float64{xy[1], xy[0]})
	}
	return line
}

func (h handler) score(ctx context.Context, demo bool, routes []route) (string, error) {
	type features struct {
		KM     float64 `json:"distance_km"`
		Nearby int     `json:"nearby_closures"`
	}
	input := make([]features, len(routes))
	for i, candidate := range routes {
		input[i] = features{candidate.KM, candidate.Nearby}
	}
	body, err := json.Marshal(map[string]any{"demo": demo, "routes": input})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url+"/score", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var result struct {
		Scores []float64
		Source string
	}
	if resp.StatusCode != http.StatusOK ||
		json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result) != nil ||
		len(result.Scores) != len(routes) {
		return "", errors.New("invalid prediction response")
	}
	for i, score := range result.Scores {
		if math.IsNaN(score) || score < 0 || score > 1 {
			return "", errors.New("invalid score")
		}
		routes[i].Score = score
	}
	return result.Source, nil
}

// Kegagalan paparan tidak membatalkan rekomendasi: rute tetap dikembalikan tanpa
// paparan dan urutan memakai jarak, sehingga UI dapat menandai "belum diketahui".
func (h handler) exposure(ctx context.Context, area string, routes []route) {
	type line struct {
		Line [][2]float64 `json:"line"`
	}
	input := make([]line, len(routes))
	for i, candidate := range routes {
		input[i] = line{candidate.Line}
	}
	body, err := json.Marshal(map[string]any{"area": area, "routes": input})
	if err != nil {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url+"/route-exposure", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	var result struct {
		Exposures []exposure `json:"exposures"`
	}
	if resp.StatusCode != http.StatusOK ||
		json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result) != nil ||
		len(result.Exposures) != len(routes) {
		return
	}
	for i := range routes {
		routes[i].Exposure = &result.Exposures[i]
	}
}

// Porsi lahar dikelompokkan per 5 poin persen karena lebar koridor 150 m adalah asumsi.
const exposureStep = 0.05

func laharBucket(candidate route) (int, bool) {
	if candidate.Exposure == nil {
		return 0, false
	}
	for _, layer := range candidate.Exposure.Layers {
		if layer.HazardKey == "lahar" {
			return int(layer.InsideShare / exposureStep), true
		}
	}
	return 0, false
}

func byExposure(a, b route) int {
	aBucket, aKnown := laharBucket(a)
	bBucket, bKnown := laharBucket(b)
	if aKnown && bKnown && aBucket != bBucket {
		if aBucket < bBucket {
			return -1
		}
		return 1
	}
	if a.KM != b.KM {
		if a.KM < b.KM {
			return -1
		}
		return 1
	}
	if a.Score == b.Score {
		return 0
	}
	if a.Score > b.Score {
		return -1
	}
	return 1
}

func demoRoutes() []route {
	return []route{
		{Shelter: "Posko A (simulasi)", Name: "Jalur Timur", Line: [][2]float64{{-8.125, 113.98}, {-8.127, 113.984}, {-8.13, 113.987}}},
		{Shelter: "Posko B (simulasi)", Name: "Jalur Barat", Line: [][2]float64{{-8.125, 113.98}, {-8.124, 113.972}, {-8.118, 113.968}}},
	}
}

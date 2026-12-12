package magma

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
)

type area struct {
	name, code, lat, lng string
}

var areas = map[string]area{
	"raung":  {"Raung", "RAU", "-8.125", "113.98"},
	"semeru": {"Semeru", "SMR", "-8.1077", "112.9223"},
}

type bulletin struct {
	Kind           string             `json:"kind"`
	Status         string             `json:"status"`
	Recommendation string             `json:"rekomendasi"`
	ReportDate     string             `json:"reportDate,omitempty"`
	Radius         *radiusRestriction `json:"radius,omitempty"`
	FetchedAt      string             `json:"fetchedAt"`
	Stale          bool               `json:"stale"`

	fetched time.Time
}

type entry struct {
	value       bulletin
	nextAttempt time.Time
	failed      bool
}

type handler struct {
	baseURL, token, tokenFile string
	refresh, staleAfter       time.Duration
	http                      *http.Client
	mu                        sync.Mutex
	cache                     map[string]entry
}

func Register(api *gin.RouterGroup) {
	baseURL := strings.TrimRight(os.Getenv("MAGMA_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "https://vsi.esdm.go.id/data/api"
	}
	tokenFile := os.Getenv("MAGMA_TOKEN_FILE")
	if tokenFile == "" {
		tokenFile = ".magma_token"
	}
	h := &handler{
		baseURL: baseURL, token: strings.TrimSpace(os.Getenv("MAGMA_TOKEN")), tokenFile: tokenFile,
		refresh:    duration("MAGMA_REFRESH_SECONDS", time.Second, 120, 3),
		staleAfter: duration("MAGMA_STALE_AFTER_MINUTES", time.Minute, 15, 1),
		http: &http.Client{
			Timeout: 6 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		cache: make(map[string]entry),
	}
	api.GET("/magma/bulletin/:area", h.get)
}

func duration(key string, unit time.Duration, fallback, minimum int64) time.Duration {
	n, err := strconv.ParseInt(os.Getenv(key), 10, 32)
	if err != nil || n < minimum {
		n = fallback
	}
	return time.Duration(n) * unit
}

func (h *handler) get(c *gin.Context) {
	slug := c.Param("area")
	location, ok := areas[slug]
	if !ok {
		platform.NotFound(c, "Kawasan MAGMA tidak tersedia.")
		return
	}
	data := h.cached(c.Request.Context(), slug, location)
	if data.fetched.IsZero() {
		platform.Fail(c, http.StatusServiceUnavailable, "magma_unavailable", "Data MAGMA sementara tidak tersedia.")
		return
	}
	respond(c, data)
}

func (h *handler) cached(ctx context.Context, slug string, location area) bulletin {
	h.mu.Lock()
	defer h.mu.Unlock()

	current := h.cache[slug]
	if time.Now().After(current.nextAttempt) && ctx.Err() == nil {
		// Cache refreshes independently of the browser that first requested the data.
		value, err := h.fetch(context.WithoutCancel(ctx), location)
		current.nextAttempt = time.Now().Add(h.refresh)
		current.failed = err != nil
		if err == nil {
			value.fetched = time.Now().UTC()
			value.FetchedAt = value.fetched.Format(time.RFC3339)
			current.value = value
		} else {
			log.Printf("magma %s: %v", slug, err)
		}
		h.cache[slug] = current
	}
	data := current.value
	data.Stale = current.failed || time.Since(data.fetched) > h.staleAfter
	return data
}

func (h *handler) fetch(ctx context.Context, location area) (bulletin, error) {
	token := h.token
	if token == "" {
		if data, err := os.ReadFile(h.tokenFile); err == nil {
			token = strings.TrimSpace(string(data))
		}
	}
	if token != "" {
		report, err := h.fetchReport(ctx, location, token)
		if err == nil {
			return report, nil
		}
		log.Printf("magma laporan %s: %v", location.code, err)
	}

	var response struct {
		Data struct {
			Volcano struct {
				Name   string `json:"namobj"`
				Remark string `json:"remark"`
				Zone   int    `json:"indga"`
			} `json:"volcano"`
		} `json:"data"`
	}
	path := "/public/geohazard/my-location?lat=" + location.lat + "&lng=" + location.lng
	if err := h.getJSON(ctx, path, "", &response); err != nil {
		return bulletin{}, err
	}
	zone := response.Data.Volcano
	if !strings.EqualFold(zone.Name, location.name) || zone.Zone < 1 || zone.Zone > 3 {
		return bulletin{}, errors.New("zonasi tidak tersedia untuk kawasan ini")
	}
	return bulletin{
		Kind: "zone", Status: fmt.Sprintf("KRB %s · %s", roman[zone.Zone], location.name),
		Recommendation: PlainText(zone.Remark),
	}, nil
}

var roman = [...]string{"", "I", "II", "III", "IV"}

// Status tingkat aktivitas diambil apa adanya dari daftar MAGMA, tidak disusun
// ulang dari angka, karena laporan VAR hanya memuat angka level.
func (h *handler) fetchStatus(ctx context.Context, location area, token string) (string, error) {
	var raw rawLevels
	if err := h.getJSON(ctx, "/v2/volcano/list/status-date", token, &raw); err != nil {
		return "", err
	}
	level := findLevel(toLevels(raw), location.name)
	if level == nil || level.Status == "" {
		return "", errors.New("tingkat aktivitas tidak tersedia untuk kawasan ini")
	}
	return level.Status, nil
}

func (h *handler) fetchReport(ctx context.Context, location area, token string) (bulletin, error) {
	status, err := h.fetchStatus(ctx, location, token)
	if err != nil {
		return bulletin{}, err
	}
	var response struct {
		Data []struct {
			Volcano struct {
				Code        string `json:"code"`
				Status      int    `json:"status"`
				Coordinates struct {
					Lat float64 `json:"latitude"`
					Lng float64 `json:"longitude"`
				} `json:"koordinat"`
			} `json:"gunung_api"`
			Report struct {
				Notice         string `json:"noticenumber"`
				Date           string `json:"tanggal"`
				Recommendation string `json:"rekomendasi"`
			} `json:"laporan_terakhir"`
		} `json:"data"`
	}
	if err := h.getJSON(ctx, "/v2/volcano/var/"+location.code, token, &response); err != nil {
		return bulletin{}, err
	}
	var latest string
	var result bulletin
	for _, item := range response.Data {
		if item.Volcano.Code != location.code || item.Report.Date == "" {
			continue
		}
		order := item.Report.Date + "/" + item.Report.Notice
		if order <= latest {
			continue
		}
		latest = order
		result = bulletin{
			Kind: "report", Status: status,
			Recommendation: PlainText(item.Report.Recommendation), ReportDate: item.Report.Date,
		}
		result.Radius = extractRadius(result.Recommendation, item.Volcano.Coordinates.Lat, item.Volcano.Coordinates.Lng)
	}
	if latest == "" {
		return bulletin{}, errors.New("laporan tidak tersedia untuk kawasan ini")
	}
	return result, nil
}

func (h *handler) getJSON(ctx context.Context, path, token string, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.baseURL+path, nil)
	if err != nil {
		return errors.New("URL MAGMA tidak valid")
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := h.http.Do(req)
	if err != nil {
		return errors.New("koneksi ke MAGMA gagal")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("MAGMA mengembalikan HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(result); err != nil {
		return errors.New("respons MAGMA tidak valid")
	}
	return nil
}

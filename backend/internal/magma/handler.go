package magma

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes memasang endpoint publik (tanpa login):
//
//	GET /magma/latest         kejadian terbaru: letusan, gempa, gerakan tanah
//	GET /magma/levels         tingkat aktivitas semua gunung api
//	GET /magma/areas/:slug    status gunung api dan letusan terbaru untuk satu area
//
// Setiap respons berbentuk {"data": ..., "meta": {"source", "disclaimer"}} dan
// setiap dataset membawa fetched_at serta stale.
func (h *Handler) Routes(api *gin.RouterGroup) {
	g := api.Group("/magma")
	g.GET("/latest", h.latest)
	g.GET("/levels", h.levels)
	g.GET("/volcanoes", func(c *gin.Context) {
		snapshot, ok := snap(&h.svc.catalog, h.svc.opt.Now(), h.svc.opt.StaleAfter)
		if !ok {
			unavailable(c)
			return
		}
		respond(c, section(snapshot))
	})
	g.GET("/areas/:slug", h.area)
}

// Meta menyertai setiap respons data MAGMA (Ketentuan Teknis pasal 8 poin 1).
type Meta struct {
	Source     string `json:"source"`
	Disclaimer string `json:"disclaimer"`
}

// Section adalah satu dataset beserta waktu pengambilan dan penanda kedaluwarsa.
// Item bernilai null bila MAGMA tidak mencantumkan data (mis. tidak ada kejadian
// letusan pada daftar).
type Section[T any] struct {
	FetchedAt string `json:"fetched_at"`
	Stale     bool   `json:"stale"`
	Item      T      `json:"item"`
}

func section[T any](s Snapshot[T]) *Section[T] {
	return &Section[T]{FetchedAt: s.FetchedAt.UTC().Format(time.RFC3339), Stale: s.Stale, Item: s.Data}
}

func sectionPtr[T any](s *Snapshot[T]) *Section[T] {
	if s == nil {
		return nil
	}
	return section(*s)
}

func respond(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": Meta{Source: SourceLabel, Disclaimer: Disclaimer}})
}

func unavailable(c *gin.Context) {
	platform.Fail(c, http.StatusServiceUnavailable, "magma_unavailable",
		"Data MAGMA belum tersedia saat ini. Coba lagi beberapa saat.")
}

type latestData struct {
	Eruption       *Section[*EruptionDTO] `json:"eruption"`
	Earthquake     *Section[*QuakeDTO]    `json:"earthquake"`
	GroundMovement *Section[*GroundDTO]   `json:"ground_movement"`
}

func (h *Handler) latest(c *gin.Context) {
	var out latestData
	if s, ok := h.svc.LatestEruption(); ok {
		out.Eruption = section(s)
	}
	if s, ok := h.svc.LatestQuake(); ok {
		out.Earthquake = section(s)
	}
	if s, ok := h.svc.LatestGround(); ok {
		out.GroundMovement = section(s)
	}
	if out.Eruption == nil && out.Earthquake == nil && out.GroundMovement == nil {
		unavailable(c)
		return
	}
	respond(c, out)
}

func (h *Handler) levels(c *gin.Context) {
	s, ok := h.svc.Levels()
	if !ok {
		unavailable(c)
		return
	}
	respond(c, section(s))
}

type volcanoRefDTO struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type areaData struct {
	Slug           string                  `json:"slug"`
	Volcano        volcanoRefDTO           `json:"volcano"`
	Level          *Section[*AreaLevelDTO] `json:"level"`
	LatestEruption *Section[*EruptionDTO]  `json:"latest_eruption"`
}

func (h *Handler) area(c *gin.Context) {
	st, known := h.svc.Area(c.Param("slug"))
	if !known {
		platform.NotFound(c, "Wilayah tidak ditemukan.")
		return
	}
	if st.Level == nil && st.Eruption == nil {
		unavailable(c)
		return
	}
	respond(c, areaData{
		Slug:           st.Area.Slug,
		Volcano:        volcanoRefDTO{Code: st.Area.Code, Name: st.Area.Name},
		Level:          sectionPtr(st.Level),
		LatestEruption: sectionPtr(st.Eruption),
	})
}

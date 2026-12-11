package posko

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
)

var areaRe = regexp.MustCompile(`^[a-z0-9-]{1,50}$`)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes memasang:
//
//	GET   /poskos[?area=raung]              publik, tanpa login, tanpa join_token
//	GET   /coordinator/posko                posko milik saya (memuat join_token)
//	PATCH /coordinator/posko                ubah sebagian data posko saya
//	POST  /coordinator/posko/join-token     buat join_token baru
//
// Semua rute /coordinator butuh token dengan role coordinator, dan responsnya
// diberi Cache-Control: no-store karena memuat join_token.
func (h *Handler) Routes(api *gin.RouterGroup, tokens *platform.TokenManager) {
	api.GET("/poskos", h.listPublic)

	coord := api.Group("/coordinator",
		platform.Auth(tokens),
		platform.RequireRole(platform.RoleCoordinator),
		noStore(),
	)
	coord.GET("/posko", h.mine)
	coord.PATCH("/posko", h.update)
	coord.POST("/posko/join-token", platform.RateLimit(platform.PerMinute(10), 5), h.regenerate)
}

func noStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

// ---- DTO ----

type publicDTO struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	Area              string  `json:"area"`
	Address           string  `json:"address"`
	Phone             string  `json:"phone"`
	Lat               float64 `json:"lat"`
	Lng               float64 `json:"lng"`
	OperationalStatus string  `json:"operational_status"`
	StockNote         string  `json:"stock_note"`
	UpdatedAt         string  `json:"updated_at"`
}

type ownDTO struct {
	publicDTO
	JoinToken string `json:"join_token"`
}

type updateRequest struct {
	Name              *string  `json:"name"`
	Address           *string  `json:"address"`
	Phone             *string  `json:"phone"`
	OperationalStatus *string  `json:"operational_status"`
	StockNote         *string  `json:"stock_note"`
	Lat               *float64 `json:"lat"`
	Lng               *float64 `json:"lng"`
}

func toPublicDTO(p *Posko) publicDTO {
	return publicDTO{
		ID: p.ID, Name: p.Name, Area: p.AreaSlug, Address: p.Address, Phone: p.Phone,
		Lat: p.Lat, Lng: p.Lng, OperationalStatus: p.OperationalStatus, StockNote: p.StockNote,
		UpdatedAt: p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toOwnDTO(p *Posko) ownDTO {
	return ownDTO{publicDTO: toPublicDTO(p), JoinToken: p.JoinToken}
}

// ---- handler ----

func (h *Handler) listPublic(c *gin.Context) {
	area := c.Query("area")
	if area != "" && !areaRe.MatchString(area) {
		platform.BadRequest(c, "Parameter area tidak valid.")
		return
	}
	list, err := h.svc.ListPublic(c.Request.Context(), area)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]publicDTO, 0, len(list))
	for _, p := range list {
		out = append(out, toPublicDTO(p))
	}
	platform.OK(c, http.StatusOK, out)
}

func (h *Handler) mine(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	p, err := h.svc.Mine(c.Request.Context(), claims.PoskoID)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toOwnDTO(p))
}

func (h *Handler) update(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	var req updateRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	p, err := h.svc.UpdateMine(c.Request.Context(), claims.PoskoID, Patch{
		Name: req.Name, Address: req.Address, Phone: req.Phone,
		OperationalStatus: req.OperationalStatus, StockNote: req.StockNote,
		Lat: req.Lat, Lng: req.Lng,
	})
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toOwnDTO(p))
}

func (h *Handler) regenerate(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	tok, err := h.svc.RegenerateJoinToken(c.Request.Context(), claims.PoskoID)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, gin.H{"join_token": tok})
}

func fail(c *gin.Context, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		platform.FailFields(c, "Data yang dikirim belum valid.", ve.Fields)
	case errors.Is(err, ErrNotFound):
		platform.NotFound(c, "Posko tidak ditemukan.")
	default:
		log.Printf("posko: %v", err)
		platform.Internal(c)
	}
}

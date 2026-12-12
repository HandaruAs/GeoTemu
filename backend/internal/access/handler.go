package access

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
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
//	GET    /access-routes[?area=raung]          publik: jalur + status + waktu pembaruan
//	GET    /target-locations[?area=raung]       publik: lokasi sasaran
//	GET    /coordinator/access-routes           jalur milik posko saya
//	POST   /coordinator/access-routes           tambah jalur
//	PATCH  /coordinator/access-routes/:id       ubah sebagian jalur milik saya
//	DELETE /coordinator/access-routes/:id       hapus jalur milik saya
//	GET/POST/PATCH/DELETE /coordinator/target-locations[/:id]   sama untuk lokasi sasaran
//
// Semua rute /coordinator butuh token dengan role coordinator.
func (h *Handler) Routes(api *gin.RouterGroup, tokens *platform.TokenManager) {
	api.GET("/access-routes", h.listPublicRoutes)
	api.GET("/target-locations", h.listPublicTargets)

	coord := api.Group("/coordinator",
		platform.Auth(tokens),
		platform.RequireRole(platform.RoleCoordinator),
		noStore(),
	)
	coord.GET("/access-routes", h.mineRoutes)
	coord.POST("/access-routes", h.createRoute)
	coord.PATCH("/access-routes/:id", h.updateRoute)
	coord.DELETE("/access-routes/:id", h.deleteRoute)

	coord.GET("/target-locations", h.mineTargets)
	coord.POST("/target-locations", h.createTarget)
	coord.PATCH("/target-locations/:id", h.updateTarget)
	coord.DELETE("/target-locations/:id", h.deleteTarget)
}

func noStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

// ---- DTO ----

type routeDTO struct {
	ID          int64           `json:"id"`
	PoskoID     int64           `json:"posko_id"`
	Area        string          `json:"area"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Kind        string          `json:"kind"`
	Geometry    json.RawMessage `json:"geometry"`
	Status      string          `json:"status"`
	StatusLabel string          `json:"status_label"`
	UpdatedAt   string          `json:"updated_at"`
}

type targetDTO struct {
	ID        int64   `json:"id"`
	PoskoID   int64   `json:"posko_id"`
	Area      string  `json:"area"`
	Name      string  `json:"name"`
	Notes     string  `json:"notes"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	UpdatedAt string  `json:"updated_at"`
}

func toRouteDTO(r *Route) routeDTO {
	status, label := RouteStatus(r)
	return routeDTO{
		ID: r.ID, PoskoID: r.PoskoID, Area: r.AreaSlug, Name: r.Name, Description: r.Description,
		Kind: r.Kind, Geometry: r.Geometry, Status: status, StatusLabel: label,
		UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toTargetDTO(t *Target) targetDTO {
	return targetDTO{
		ID: t.ID, PoskoID: t.PoskoID, Area: t.AreaSlug, Name: t.Name, Notes: t.Notes,
		Lat: t.Lat, Lng: t.Lng, UpdatedAt: t.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func routeDTOs(list []*Route) []routeDTO {
	out := make([]routeDTO, 0, len(list))
	for _, r := range list {
		out = append(out, toRouteDTO(r))
	}
	return out
}

func targetDTOs(list []*Target) []targetDTO {
	out := make([]targetDTO, 0, len(list))
	for _, t := range list {
		out = append(out, toTargetDTO(t))
	}
	return out
}

type routeRequest struct {
	Name        *string         `json:"name"`
	Description *string         `json:"description"`
	Kind        *string         `json:"kind"`
	Geometry    json.RawMessage `json:"geometry"`
}

type targetRequest struct {
	Name  *string  `json:"name"`
	Notes *string  `json:"notes"`
	Lat   *float64 `json:"lat"`
	Lng   *float64 `json:"lng"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ---- helper ----

func areaParam(c *gin.Context) (string, bool) {
	area := c.Query("area")
	if area != "" && !areaRe.MatchString(area) {
		platform.BadRequest(c, "Parameter area tidak valid.")
		return "", false
	}
	return area, true
}

func poskoID(c *gin.Context) (int64, bool) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return 0, false
	}
	return claims.PoskoID, true
}

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		platform.NotFound(c, "Data tidak ditemukan.")
		return 0, false
	}
	return id, true
}

func fail(c *gin.Context, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		platform.FailFields(c, "Data yang dikirim belum valid.", ve.Fields)
	case errors.Is(err, ErrNotFound):
		platform.NotFound(c, "Data tidak ditemukan.")
	default:
		log.Printf("access: %v", err)
		platform.Internal(c)
	}
}

// ---- handler jalur ----

func (h *Handler) listPublicRoutes(c *gin.Context) {
	area, ok := areaParam(c)
	if !ok {
		return
	}
	list, err := h.svc.ListRoutesPublic(c.Request.Context(), area)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, routeDTOs(list))
}

func (h *Handler) mineRoutes(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	list, err := h.svc.ListRoutesMine(c.Request.Context(), pid)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, routeDTOs(list))
}

func (h *Handler) createRoute(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	var req routeRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	r, err := h.svc.CreateRoute(c.Request.Context(), pid, RouteInput{
		Name: deref(req.Name), Description: deref(req.Description), Kind: deref(req.Kind), Geometry: req.Geometry,
	})
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusCreated, toRouteDTO(r))
}

func (h *Handler) updateRoute(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	id, ok := idParam(c)
	if !ok {
		return
	}
	var req routeRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	r, err := h.svc.UpdateRoute(c.Request.Context(), pid, id, RoutePatch{
		Name: req.Name, Description: req.Description, Kind: req.Kind, Geometry: req.Geometry,
	})
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toRouteDTO(r))
}

func (h *Handler) deleteRoute(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteRoute(c.Request.Context(), pid, id); err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, gin.H{"deleted": true})
}

// ---- handler lokasi sasaran ----

func (h *Handler) listPublicTargets(c *gin.Context) {
	area, ok := areaParam(c)
	if !ok {
		return
	}
	list, err := h.svc.ListTargetsPublic(c.Request.Context(), area)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, targetDTOs(list))
}

func (h *Handler) mineTargets(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	list, err := h.svc.ListTargetsMine(c.Request.Context(), pid)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, targetDTOs(list))
}

func (h *Handler) createTarget(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	var req targetRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	t, err := h.svc.CreateTarget(c.Request.Context(), pid, TargetInput{
		Name: deref(req.Name), Notes: deref(req.Notes), Lat: req.Lat, Lng: req.Lng,
	})
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusCreated, toTargetDTO(t))
}

func (h *Handler) updateTarget(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	id, ok := idParam(c)
	if !ok {
		return
	}
	var req targetRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	t, err := h.svc.UpdateTarget(c.Request.Context(), pid, id, TargetPatch{
		Name: req.Name, Notes: req.Notes, Lat: req.Lat, Lng: req.Lng,
	})
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toTargetDTO(t))
}

func (h *Handler) deleteTarget(c *gin.Context) {
	pid, ok := poskoID(c)
	if !ok {
		return
	}
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteTarget(c.Request.Context(), pid, id); err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, gin.H{"deleted": true})
}

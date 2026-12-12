package volunteer

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes memasang:
//
//	POST /auth/register/volunteer              publik; daftar lewat join_token, status pending
//	GET  /coordinator/volunteers[?status=...]  daftar pendaftar di posko saya
//	POST /coordinator/volunteers/:id/approve   setujui (+ tetapkan peran)
//	POST /coordinator/volunteers/:id/reject    tolak
//
// Pendaftaran memakai limiter yang sama ketatnya dengan login/register
// koordinator. Semua rute /coordinator butuh token role coordinator dan
// diberi Cache-Control: no-store karena memuat data pribadi relawan.
func (h *Handler) Routes(api *gin.RouterGroup, tokens *platform.TokenManager) {
	strict := platform.RateLimit(platform.PerMinute(10), 5)
	api.POST("/auth/register/volunteer", strict, h.register)

	coord := api.Group("/coordinator",
		platform.Auth(tokens),
		platform.RequireRole(platform.RoleCoordinator),
		noStore(),
	)
	coord.GET("/volunteers", h.list)
	coord.POST("/volunteers/:id/approve", h.approve)
	coord.POST("/volunteers/:id/reject", h.reject)
}

func noStore() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

// ---- DTO ----

type registerRequest struct {
	JoinToken string `json:"join_token"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Password  string `json:"password"`
	Skill     string `json:"skill"`
}

type approveRequest struct {
	AssignedRole string `json:"assigned_role"`
}

type poskoRefDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type registrationDTO struct {
	Status  string      `json:"status"`
	Name    string      `json:"name"`
	Posko   poskoRefDTO `json:"posko"`
	Message string      `json:"message"`
}

type volunteerDTO struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Skill        string `json:"skill"`
	AssignedRole string `json:"assigned_role"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

func toVolunteerDTO(v *Volunteer) volunteerDTO {
	return volunteerDTO{
		ID: v.ID, Name: v.Name, Email: v.Email, Phone: v.Phone, Skill: v.Skill,
		AssignedRole: v.AssignedRole, Status: v.Status, CreatedAt: v.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// ---- handler ----

func (h *Handler) register(c *gin.Context) {
	var req registerRequest
	if !platform.DecodeJSON(c, &req) {
		return
	}
	reg, err := h.svc.Register(c.Request.Context(), RegisterInput{
		JoinToken: req.JoinToken, Name: req.Name, Email: req.Email,
		Phone: req.Phone, Password: req.Password, Skill: req.Skill,
	})
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusCreated, registrationDTO{
		Status:  reg.Volunteer.Status,
		Name:    reg.Volunteer.Name,
		Posko:   poskoRefDTO{ID: reg.Posko.ID, Name: reg.Posko.Name},
		Message: "Pendaftaran terkirim. Akun aktif setelah disetujui koordinator posko.",
	})
}

func (h *Handler) list(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	status := c.Query("status")
	switch status {
	case "", "all", StatusPending, StatusVerified, StatusRejected:
	default:
		platform.BadRequest(c, "Parameter status harus pending, verified, rejected, atau all.")
		return
	}
	list, err := h.svc.List(c.Request.Context(), claims.PoskoID, status)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]volunteerDTO, 0, len(list))
	for _, v := range list {
		out = append(out, toVolunteerDTO(v))
	}
	platform.OK(c, http.StatusOK, out)
}

func (h *Handler) approve(c *gin.Context) {
	claims, id, ok := h.target(c)
	if !ok {
		return
	}
	// Body opsional: tanpa body, peran = keahlian yang dipilih relawan.
	var req approveRequest
	if c.Request.ContentLength != 0 && !platform.DecodeJSON(c, &req) {
		return
	}
	v, err := h.svc.Approve(c.Request.Context(), claims.PoskoID, id, req.AssignedRole)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toVolunteerDTO(v))
}

func (h *Handler) reject(c *gin.Context) {
	claims, id, ok := h.target(c)
	if !ok {
		return
	}
	v, err := h.svc.Reject(c.Request.Context(), claims.PoskoID, id)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toVolunteerDTO(v))
}

// target mengambil identitas koordinator dan id relawan dari URL.
func (h *Handler) target(c *gin.Context) (*platform.Claims, int64, bool) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return nil, 0, false
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		platform.BadRequest(c, "ID relawan tidak valid.")
		return nil, 0, false
	}
	return claims, id, true
}

func fail(c *gin.Context, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		platform.FailFields(c, "Data yang dikirim belum valid.", ve.Fields)
	case errors.Is(err, ErrEmailTaken):
		platform.FailFields(c, "Data yang dikirim belum valid.", map[string]string{"email": "Email sudah terdaftar."})
	case errors.Is(err, ErrInvalidJoinToken):
		platform.Fail(c, http.StatusForbidden, "invalid_join_token",
			"Tautan atau kode QR pendaftaran tidak valid atau sudah diganti koordinator.")
	case errors.Is(err, ErrNotFound):
		platform.NotFound(c, "Relawan tidak ditemukan.")
	case errors.Is(err, ErrNotPending):
		platform.Conflict(c, "Pendaftaran ini sudah diproses.")
	default:
		log.Printf("volunteer: %v", err)
		platform.Internal(c)
	}
}

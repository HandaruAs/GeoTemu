package user

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/platform"
)

const maxBodyBytes = 64 << 10 // 64 KB cukup untuk form pendaftaran

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes memasang:
//
//	POST /auth/register/coordinator
//	POST /auth/login
//	GET  /me   (perlu token)
//
// Login dan register memakai limiter tambahan yang jauh lebih ketat daripada
// batas umum di grup api, untuk menahan tebak-tebakan kata sandi.
func (h *Handler) Routes(api *gin.RouterGroup, tokens *platform.TokenManager) {
	strict := platform.RateLimit(platform.PerMinute(10), 5)

	auth := api.Group("/auth")
	auth.POST("/register/coordinator", strict, h.registerCoordinator)
	auth.POST("/login", strict, h.login)

	api.GET("/me", platform.Auth(tokens), h.me)
}

// ---- DTO ----

type poskoRequest struct {
	Name    string   `json:"name"`
	Address string   `json:"address"`
	Phone   string   `json:"phone"`
	Lat     *float64 `json:"lat"`
	Lng     *float64 `json:"lng"`
}

type registerRequest struct {
	Name       string       `json:"name"`
	Email      string       `json:"email"`
	Phone      string       `json:"phone"`
	Password   string       `json:"password"`
	InviteCode string       `json:"invite_code"`
	Area       string       `json:"area"`
	Posko      poskoRequest `json:"posko"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userDTO struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone,omitempty"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

type poskoDTO struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	Area              string  `json:"area"`
	Address           string  `json:"address"`
	Phone             string  `json:"phone"`
	Lat               float64 `json:"lat"`
	Lng               float64 `json:"lng"`
	OperationalStatus string  `json:"operational_status"`
}

type profileDTO struct {
	User  userDTO  `json:"user"`
	Posko poskoDTO `json:"posko"`
}

type sessionDTO struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
	profileDTO
}

func toProfileDTO(p Profile) profileDTO {
	return profileDTO{
		User: userDTO{
			ID: p.User.ID, Name: p.User.Name, Email: p.User.Email, Phone: p.User.Phone,
			Role: p.User.Role, Status: p.User.Status,
		},
		Posko: poskoDTO{
			ID: p.Posko.ID, Name: p.Posko.Name, Area: p.Posko.AreaSlug, Address: p.Posko.Address,
			Phone: p.Posko.Phone, Lat: p.Posko.Lat, Lng: p.Posko.Lng,
			OperationalStatus: p.Posko.OperationalStatus,
		},
	}
}

func toSessionDTO(s *Session) sessionDTO {
	return sessionDTO{
		Token:      s.Token,
		ExpiresAt:  s.ExpiresAt.UTC().Format(time.RFC3339),
		profileDTO: toProfileDTO(s.Profile),
	}
}

// ---- handler ----

func (h *Handler) registerCoordinator(c *gin.Context) {
	var req registerRequest
	if !decodeJSON(c, &req) {
		return
	}
	sess, err := h.svc.RegisterCoordinator(c.Request.Context(), RegisterCoordinatorInput{
		Name: req.Name, Email: req.Email, Phone: req.Phone, Password: req.Password,
		InviteCode: req.InviteCode, Area: req.Area,
		Posko: PoskoInput{
			Name: req.Posko.Name, Address: req.Posko.Address, Phone: req.Posko.Phone,
			Lat: req.Posko.Lat, Lng: req.Posko.Lng,
		},
	})
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusCreated, toSessionDTO(sess))
}

func (h *Handler) login(c *gin.Context) {
	var req loginRequest
	if !decodeJSON(c, &req) {
		return
	}
	sess, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toSessionDTO(sess))
}

func (h *Handler) me(c *gin.Context) {
	claims, ok := platform.CurrentUser(c)
	if !ok {
		platform.Unauthorized(c)
		return
	}
	p, err := h.svc.Me(c.Request.Context(), claims.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	platform.OK(c, http.StatusOK, toProfileDTO(*p))
}

// decodeJSON membatasi ukuran body, menolak field yang tidak dikenal, dan
// menolak data tambahan setelah objek JSON.
func decodeJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		platform.BadRequest(c, "Isi permintaan harus berupa JSON yang valid.")
		return false
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		platform.BadRequest(c, "Isi permintaan harus berupa satu objek JSON.")
		return false
	}
	return true
}

// fail memetakan error domain ke respons HTTP. Error tak dikenal hanya dicatat
// di log; klien menerima pesan generik.
func fail(c *gin.Context, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		platform.FailFields(c, "Data yang dikirim belum valid.", ve.Fields)
	case errors.Is(err, ErrEmailTaken):
		platform.FailFields(c, "Data yang dikirim belum valid.", map[string]string{"email": "Email sudah terdaftar."})
	case errors.Is(err, ErrAreaNotFound):
		platform.FailFields(c, "Data yang dikirim belum valid.", map[string]string{"area": "Wilayah tidak ditemukan."})
	case errors.Is(err, ErrInvalidInviteCode):
		platform.Fail(c, http.StatusForbidden, "invalid_invite_code", "Kode undangan tidak valid.")
	case errors.Is(err, ErrInvalidCredentials):
		platform.Fail(c, http.StatusUnauthorized, "invalid_credentials", "Email atau kata sandi salah.")
	case errors.Is(err, ErrAccountPending):
		platform.Fail(c, http.StatusForbidden, "account_pending", "Akun Anda menunggu verifikasi koordinator posko.")
	case errors.Is(err, ErrAccountRejected):
		platform.Fail(c, http.StatusForbidden, "account_rejected", "Pendaftaran akun Anda ditolak oleh koordinator posko.")
	case errors.Is(err, ErrUnauthorized):
		platform.Unauthorized(c)
	default:
		log.Printf("user: %v", err)
		platform.Internal(c)
	}
}

// Package platform berisi fondasi yang dipakai semua modul: format respons,
// JWT, middleware autentikasi/role, dan rate limit.
package platform

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Nilai role yang tersimpan di tabel users dan di dalam token.
const (
	RoleCoordinator = "coordinator"
	RoleVolunteer   = "volunteer"
)

// OK menulis respons sukses: {"data": ...}.
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

// Fail menulis respons gagal dan menghentikan rantai handler:
// {"error": {"code": "...", "message": "..."}}.
func Fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

// FailFields untuk error validasi per kolom: {"error": {..., "fields": {"email": "..."}}}.
func FailFields(c *gin.Context, message string, fields map[string]string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{
		"error": gin.H{"code": "validation_failed", "message": message, "fields": fields},
	})
}

func BadRequest(c *gin.Context, message string) {
	Fail(c, http.StatusBadRequest, "bad_request", message)
}

func Unauthorized(c *gin.Context) {
	Fail(c, http.StatusUnauthorized, "unauthorized", "Autentikasi diperlukan atau token tidak valid.")
}

func Forbidden(c *gin.Context) {
	Fail(c, http.StatusForbidden, "forbidden", "Akses ditolak untuk peran ini.")
}

func NotFound(c *gin.Context, message string) {
	Fail(c, http.StatusNotFound, "not_found", message)
}

func Conflict(c *gin.Context, message string) {
	Fail(c, http.StatusConflict, "conflict", message)
}

// Internal sengaja memakai pesan generik: detail error cukup di log server,
// jangan dibocorkan ke klien.
func Internal(c *gin.Context) {
	Fail(c, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan pada server.")
}

package platform

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const claimsKey = "auth_claims"

// Auth mewajibkan header "Authorization: Bearer <token>" yang valid.
// Hasilnya bisa diambil handler lewat CurrentUser.
func Auth(tokens *TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, found := strings.Cut(strings.TrimSpace(c.GetHeader("Authorization")), " ")
		token = strings.TrimSpace(token)
		if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
			Unauthorized(c)
			return
		}
		claims, err := tokens.Parse(token)
		if err != nil {
			Unauthorized(c)
			return
		}
		c.Set(claimsKey, claims)
		c.Next()
	}
}

// RequireRole dipasang SETELAH Auth. Token valid tapi role tidak termasuk
// daftar -> 403.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		claims, ok := CurrentUser(c)
		if !ok {
			Unauthorized(c)
			return
		}
		if _, ok := allowed[claims.Role]; !ok {
			Forbidden(c)
			return
		}
		c.Next()
	}
}

// CurrentUser mengambil identitas dari token yang sudah diverifikasi Auth.
func CurrentUser(c *gin.Context) (*Claims, bool) {
	v, ok := c.Get(claimsKey)
	if !ok {
		return nil, false
	}
	claims, ok := v.(*Claims)
	return claims, ok
}

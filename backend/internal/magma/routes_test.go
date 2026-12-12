package magma

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLegacyBulletinAndV2RoutesCanBeRegisteredTogether(t *testing.T) {
	gin.SetMode(gin.TestMode)
	api := gin.New().Group("/api")

	Register(api)
	NewHandler(NewService(nil, DefaultAreas(), Options{})).Routes(api)
}

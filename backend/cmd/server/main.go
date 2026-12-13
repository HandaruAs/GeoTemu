package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"geotemu/backend/internal/access"
	"geotemu/backend/internal/config"
	"geotemu/backend/internal/database"
	"geotemu/backend/internal/magma"
	"geotemu/backend/internal/operations"
	"geotemu/backend/internal/platform"
	"geotemu/backend/internal/posko"
	"geotemu/backend/internal/routing"
	"geotemu/backend/internal/user"
	"geotemu/backend/internal/volunteer"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Hanya percaya header proxy dari mesin sendiri (Caddy di VPS yang sama).
	// Tanpa ini, X-Forwarded-For bisa dipalsukan untuk menghindari rate limit.
	if err := r.SetTrustedProxies([]string{"127.0.0.1", "::1"}); err != nil {
		log.Fatalf("trusted proxies: %v", err)
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Split(cfg.CORSOrigin, ","),
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Semua rute API kena batas umum per IP: 20 permintaan/detik, lonjakan 40.
	// Rute login/register punya limiter tambahan yang jauh lebih ketat (lihat user.Handler.Routes).
	api := r.Group("/api", platform.RateLimit(20, 40))

	tokens, err := platform.NewTokenManager(cfg.JWTSecret, time.Duration(cfg.JWTExpiresHours)*time.Hour)
	if err != nil {
		log.Fatalf("token: %v", err)
	}

	api.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "database": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "up"})
	})

	userSvc, err := user.NewService(user.NewRepository(db), tokens, user.Options{
		InviteCode: cfg.CoordinatorInviteCode,
	})
	if err != nil {
		log.Fatalf("user service: %v", err)
	}
	user.NewHandler(userSvc).Routes(api, tokens)

	posko.NewHandler(posko.NewService(posko.NewRepository(db))).Routes(api, tokens)
	magma.Register(api)
	routing.Register(api, db, cfg.AppEnv == "development")
	volunteer.NewHandler(volunteer.NewService(volunteer.NewRepository(db), volunteer.Options{})).Routes(api, tokens)
	access.NewHandler(access.NewService(access.NewRepository(db))).Routes(api, tokens)

	magmaClient, err := magma.NewHTTPClient(magma.ClientConfig{
		BaseURL:   cfg.MagmaBaseURL,
		Token:     cfg.MagmaToken,
		TokenFile: cfg.MagmaTokenFile,
		IPv4Only:  cfg.MagmaIPv4Only,
	})
	if err != nil {
		log.Fatalf("magma: %v", err)
	}
	magmaSvc := magma.NewService(magmaClient, magma.LoadAreas(context.Background(), db), magma.Options{
		Interval:   cfg.MagmaRefresh,
		StaleAfter: cfg.MagmaStaleAfter,
		Pause:      3 * time.Second, // jeda antar permintaan dalam satu putaran
	})
	go magmaSvc.Run(context.Background())
	magma.NewHandler(magmaSvc).Routes(api)

	operations.NewHandler(db, cfg.UploadDir, cfg.UploadMaxBytes).WithMagma(magmaSvc).Routes(api, tokens)

	log.Printf("server jalan di :%s (%s)", cfg.Port, cfg.AppEnv)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

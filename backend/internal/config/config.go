package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	AppEnv          string
	CORSOrigin      string
	DatabaseURL     string
	JWTSecret       string
	JWTExpiresHours int

	// CoordinatorInviteCode: kode yang wajib dikirim saat mendaftar sebagai
	// koordinator. Kosong = pendaftaran terbuka (hanya boleh di development).
	CoordinatorInviteCode string

	// MAGMA: token dibaca dari MagmaToken (env) atau, bila kosong, dari MagmaTokenFile
	// yang dibuat oleh cmd/magma-login.
	MagmaBaseURL    string
	MagmaToken      string
	MagmaTokenFile  string
	MagmaRefresh    time.Duration // jeda antar putaran penarikan data
	MagmaStaleAfter time.Duration // data lebih tua dari ini ditandai kedaluwarsa
	MagmaIPv4Only   bool

	UploadDir      string
	UploadMaxBytes int64
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() (*Config, error) {
	// .env ada di root repo; fallback ke backend/.env kalau ada
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	cfg := &Config{
		Port:        getenv("PORT", "8080"),
		AppEnv:      getenv("APP_ENV", "development"),
		CORSOrigin:  getenv("CORS_ORIGIN", "http://localhost:5173,http://127.0.0.1:5173"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),

		CoordinatorInviteCode: os.Getenv("COORDINATOR_INVITE_CODE"),

		MagmaBaseURL:   getenv("MAGMA_BASE_URL", "https://vsi.esdm.go.id/data/api"),
		MagmaToken:     os.Getenv("MAGMA_TOKEN"),
		MagmaTokenFile: getenv("MAGMA_TOKEN_FILE", ".magma_token"),
		MagmaIPv4Only:  getenv("MAGMA_IPV4_ONLY", "true") != "false",
		UploadDir:      getenv("UPLOAD_DIR", "./uploads"),
	}
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL belum diisi di .env")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET belum diisi atau kurang dari 32 karakter di .env")
	}

	if cfg.AppEnv == "production" && cfg.CoordinatorInviteCode == "" {
		return nil, errors.New("COORDINATOR_INVITE_CODE wajib diisi di production")
	}

	hours, err := strconv.Atoi(getenv("JWT_EXPIRES_HOURS", "24"))
	if err != nil || hours <= 0 {
		return nil, fmt.Errorf("JWT_EXPIRES_HOURS harus berupa angka lebih dari 0")
	}
	cfg.JWTExpiresHours = hours

	refresh, err := strconv.Atoi(getenv("MAGMA_REFRESH_SECONDS", "120"))
	if err != nil || refresh < 30 {
		return nil, errors.New("MAGMA_REFRESH_SECONDS harus berupa angka minimal 30")
	}
	staleMin, err := strconv.Atoi(getenv("MAGMA_STALE_AFTER_MINUTES", "15"))
	if err != nil || staleMin < 1 {
		return nil, errors.New("MAGMA_STALE_AFTER_MINUTES harus berupa angka minimal 1")
	}
	cfg.MagmaRefresh = time.Duration(refresh) * time.Second
	cfg.MagmaStaleAfter = time.Duration(staleMin) * time.Minute
	if cfg.MagmaStaleAfter <= cfg.MagmaRefresh {
		return nil, errors.New("MAGMA_STALE_AFTER_MINUTES harus lebih besar dari MAGMA_REFRESH_SECONDS")
	}
	uploadMaxMB, err := strconv.Atoi(getenv("UPLOAD_MAX_MB", "2"))
	if err != nil || uploadMaxMB < 1 || uploadMaxMB > 10 {
		return nil, errors.New("UPLOAD_MAX_MB harus berupa angka antara 1 dan 10")
	}
	cfg.UploadMaxBytes = int64(uploadMaxMB) << 20
	return cfg, nil
}

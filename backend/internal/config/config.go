package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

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
	return cfg, nil
}

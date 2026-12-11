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
		CORSOrigin:  getenv("CORS_ORIGIN", "http://localhost:5173"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL belum diisi di .env")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET belum diisi atau kurang dari 32 karakter di .env")
	}

	hours, err := strconv.Atoi(getenv("JWT_EXPIRES_HOURS", "24"))
	if err != nil || hours <= 0 {
		return nil, fmt.Errorf("JWT_EXPIRES_HOURS harus berupa angka lebih dari 0")
	}
	cfg.JWTExpiresHours = hours
	return cfg, nil
}

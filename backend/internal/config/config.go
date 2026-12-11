package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	AppEnv      string
	CORSOrigin  string
	DatabaseURL string
	JWTSecret   string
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
	return cfg, nil
}
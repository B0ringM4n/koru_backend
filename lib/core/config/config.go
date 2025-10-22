package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Env            string
	HTTPPort       string
	JWTSecret      string
	JWTTTLMin      int
	JWTRefreshTTLH int
	DBDSN          string
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		Env:       getenv("APP_ENV", "local"),
		HTTPPort:  getenv("HTTP_PORT", "8081"),
		JWTSecret: getenv("JWT_SECRET", "devsecret"),
		DBDSN:     getenv("DB_DSN", ""),
	}
	cfg.JWTTTLMin = atoi(getenv("JWT_TTL_MIN", "15"))
	cfg.JWTRefreshTTLH = atoi(getenv("JWT_REFRESH_TTL_H", "720"))
	if cfg.DBDSN == "" {
		log.Fatal("DB_DSN is required")
	}
	return cfg
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

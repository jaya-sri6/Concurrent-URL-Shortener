package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               int
	PostgresDSN        string
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	JWTSecret          string
	TokenExpiryMinutes int
	RateLimitRequests  int
	RateLimitWindow    int
	CORSOrigins        []string
	ShortCodeLength    int
	LogLevel           string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port, err := strconv.Atoi(getEnv("PORT", "8080"))
	if err != nil {
		return nil, err
	}

	rdb, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return nil, err
	}

	window, err := strconv.Atoi(getEnv("RATE_LIMIT_WINDOW", "60"))
	if err != nil {
		return nil, err
	}

	expiry, err := strconv.Atoi(getEnv("TOKEN_EXPIRY_MINUTES", "60"))
	if err != nil {
		return nil, err
	}

	shortLen, err := strconv.Atoi(getEnv("SHORT_CODE_LENGTH", "8"))
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:               port,
		PostgresDSN:        getEnv("POSTGRES_DSN", "postgres://postgres:postgres@postgres:5432/urlshortener?sslmode=disable"),
		RedisAddr:          getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword:      getEnv("REDIS_PASSWORD", ""),
		RedisDB:            rdb,
		JWTSecret:          getEnv("JWT_SECRET", "supersecretkey"),
		TokenExpiryMinutes: expiry,
		RateLimitRequests:  mustAtoi(getEnv("RATE_LIMIT_REQUESTS", "120"), 120),
		RateLimitWindow:    window,
		CORSOrigins:        strings.Split(getEnv("CORS_ORIGINS", "http://localhost:5173"), ","),
		ShortCodeLength:    shortLen,
		LogLevel:           getEnv("LOG_LEVEL", "info"),
	}, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value != "" {
		return value
	}
	return fallback
}

func mustAtoi(val string, fallback int) int {
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return parsed
}

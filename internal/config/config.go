package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv             string
	HTTPAddr           string
	LogLevel           string
	LogFormat          string
	DatabaseURL        string
	JWTSecret          string
	JWTExpiration      time.Duration
	CORSAllowedOrigins []string
	RequestTimeout     time.Duration
	RateLimitRPS       float64
	RateLimitBurst     int
	MigrationsPath     string
}

func Load() (Config, error) {
	c := Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		LogFormat:          getEnv("LOG_FORMAT", "text"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		MigrationsPath:     getEnv("MIGRATIONS_PATH", "file://migrations"),
		CORSAllowedOrigins: parseList(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
	}

	hours, err := parseInt(getEnv("JWT_EXPIRATION_HOURS", "24"), "JWT_EXPIRATION_HOURS")
	if err != nil {
		return Config{}, err
	}
	if hours < 1 {
		return Config{}, fmt.Errorf("JWT_EXPIRATION_HOURS must be >= 1")
	}
	c.JWTExpiration = time.Duration(hours) * time.Hour

	timeoutSec, err := parseInt(getEnv("REQUEST_TIMEOUT_SECONDS", "30"), "REQUEST_TIMEOUT_SECONDS")
	if err != nil {
		return Config{}, err
	}
	if timeoutSec < 1 {
		return Config{}, fmt.Errorf("REQUEST_TIMEOUT_SECONDS must be >= 1")
	}
	c.RequestTimeout = time.Duration(timeoutSec) * time.Second

	rpsStr := getEnv("RATE_LIMIT_RPS", "100")
	rps, err := strconv.ParseFloat(rpsStr, 64)
	if err != nil {
		return Config{}, fmt.Errorf("RATE_LIMIT_RPS: %w", err)
	}
	if rps <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_RPS must be > 0")
	}
	c.RateLimitRPS = rps

	burst, err := parseInt(getEnv("RATE_LIMIT_BURST", "200"), "RATE_LIMIT_BURST")
	if err != nil {
		return Config{}, err
	}
	if burst < 1 {
		return Config{}, fmt.Errorf("RATE_LIMIT_BURST must be >= 1")
	}
	c.RateLimitBurst = burst

	if c.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if c.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}
	if len(c.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 characters")
	}

	return c, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func parseInt(raw, name string) (int, error) {
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return v, nil
}

func parseList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{"http://localhost:3000"}
	}
	return out
}

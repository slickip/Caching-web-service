package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultHTTPAddress     = ":8080"
	defaultDatabaseURL     = "postgres://document_service:change-me-in-development@localhost:5432/document_service?sslmode=disable"
	defaultRedisURL        = "redis://localhost:6379/0"
	defaultFileStoragePath = "./storage"
	defaultJWTIssuer       = "caching-web-service"
	defaultJWTAccessTTL    = 15 * time.Minute
	defaultShutdownTimeout = 10 * time.Second
	defaultMaxRequestBytes = 32 << 20 // 32 MiB
	decimalBase            = 10
	int64BitSize           = 64
)

type Config struct {
	HTTPAddress     string
	DatabaseURL     string
	RedisURL        string
	FileStoragePath string
	AdminToken      string
	JWTIssuer       string
	JWTSecret       string
	JWTAccessTTL    time.Duration
	ShutdownTimeout time.Duration
	MaxRequestBytes int64
	Environment     string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddress:     getEnv("HTTP_ADDRESS", defaultHTTPAddress),
		DatabaseURL:     getEnv("DATABASE_URL", defaultDatabaseURL),
		RedisURL:        getEnv("REDIS_URL", defaultRedisURL),
		FileStoragePath: getEnv("FILE_STORAGE_PATH", defaultFileStoragePath),
		AdminToken:      os.Getenv("ADMIN_TOKEN"),
		JWTIssuer:       getEnv("JWT_ISSUER", defaultJWTIssuer),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		Environment:     getEnv("APP_ENV", "development"),
	}

	var err error
	if cfg.JWTAccessTTL, err = getDuration("JWT_ACCESS_TTL", defaultJWTAccessTTL); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = getDuration("SHUTDOWN_TIMEOUT", defaultShutdownTimeout); err != nil {
		return Config{}, err
	}
	if cfg.MaxRequestBytes, err = getBytes("MAX_REQUEST_BYTES", defaultMaxRequestBytes); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	var problems []string
	if strings.TrimSpace(c.HTTPAddress) == "" {
		problems = append(problems, "HTTP_ADDRESS must not be empty")
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		problems = append(problems, "DATABASE_URL must not be empty")
	}
	if strings.TrimSpace(c.RedisURL) == "" {
		problems = append(problems, "REDIS_URL must not be empty")
	}
	if strings.TrimSpace(c.FileStoragePath) == "" {
		problems = append(problems, "FILE_STORAGE_PATH must not be empty")
	}
	if len(c.AdminToken) < 32 {
		problems = append(problems, "ADMIN_TOKEN must be at least 32 characters")
	}
	if len(c.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET must be at least 32 characters")
	}
	if strings.TrimSpace(c.JWTIssuer) == "" {
		problems = append(problems, "JWT_ISSUER must not be empty")
	}
	if c.JWTAccessTTL <= 0 {
		problems = append(problems, "JWT_ACCESS_TTL must be positive")
	}
	if c.ShutdownTimeout <= 0 {
		problems = append(problems, "SHUTDOWN_TIMEOUT must be positive")
	}
	if c.MaxRequestBytes <= 0 {
		problems = append(problems, "MAX_REQUEST_BYTES must be positive")
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration: %w", key, err)
	}
	return duration, nil
}

func getBytes(key string, fallback int64) (int64, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback, nil
	}
	bytes, err := strconv.ParseInt(value, decimalBase, int64BitSize)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer number of bytes: %w", key, err)
	}
	return bytes, nil
}

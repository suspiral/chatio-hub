package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App             AppConfig
	HTTPPort        string
	PostgresDSN     string
	Redis           RedisConfig
	CORS            CORSConfig
	AdminToken      string
	EncryptionKey   string
	ShutdownTimeout time.Duration
}

type AppConfig struct {
	Environment      string
	Version          string
	ReadinessTimeout time.Duration
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type CORSConfig struct {
	AllowedOrigins []string
}

func Load() Config {
	return Config{
		App: AppConfig{
			Environment:      getEnv("APP_ENV", "development"),
			Version:          getEnv("APP_VERSION", "0.1.0"),
			ReadinessTimeout: getDurationSeconds("READINESS_TIMEOUT_SECONDS", 2),
		},
		HTTPPort:    getEnv("HTTP_PORT", "8080"),
		PostgresDSN: getEnv("POSTGRES_DSN", "postgres://chatio:chatio@localhost:5432/chatio_hub?sslmode=disable"),
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		CORS: CORSConfig{
			AllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:3000,http://localhost:3001,http://localhost:3002,http://localhost:3003,http://localhost:3004,http://127.0.0.1:5173,http://127.0.0.1:3000,http://127.0.0.1:3001,http://127.0.0.1:3002,http://127.0.0.1:3003,http://127.0.0.1:3004")),
		},
		AdminToken:      getEnv("ADMIN_TOKEN", "dev-admin-token"),
		EncryptionKey:   getEnv("ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef"),
		ShutdownTimeout: getDurationSeconds("SHUTDOWN_TIMEOUT_SECONDS", 10),
	}
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}

	return value
}

func getDurationSeconds(key string, fallback int) time.Duration {
	return time.Duration(getEnvInt(key, fallback)) * time.Second
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			items = append(items, item)
		}
	}

	return items
}

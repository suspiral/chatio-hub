package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// These are the insecure development defaults. They exist purely so the project
// runs out of the box with `docker-compose up` for local demos. Validate() rejects
// them when APP_ENV=production so a misconfigured deploy fails fast instead of
// silently using publicly-known secrets.
const (
	defaultAdminToken    = "dev-admin-token"
	defaultEncryptionKey = "0123456789abcdef0123456789abcdef"
)

type Config struct {
	App             AppConfig
	HTTPPort        string
	PostgresDSN     string
	Redis           RedisConfig
	CORS            CORSConfig
	AdminToken      string
	EncryptionKey   string
	Embedding       EmbeddingConfig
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

// EmbeddingConfig selects the embedder provider and its parameters. Provider is
// "jina" or "openai"; both also work against any OpenAI-compatible gateway via
// BaseURL. Dimensions must match the pgvector column length, so changing it
// requires reindexing the knowledge chunks.
type EmbeddingConfig struct {
	Provider   string
	Model      string
	Dimensions int
	APIKey     string
	BaseURL    string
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
			AllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "*")),
		},
		AdminToken:      getEnv("ADMIN_TOKEN", defaultAdminToken),
		EncryptionKey:   getEnv("ENCRYPTION_KEY", defaultEncryptionKey),
		Embedding: EmbeddingConfig{
			Provider:   getEnv("EMBEDDING_PROVIDER", "jina"),
			Model:      getEnv("EMBEDDING_MODEL", ""),
			Dimensions: getEnvInt("EMBEDDING_DIMENSIONS", 0),
			APIKey:     getEmbeddingAPIKey(),
			BaseURL:    getEnv("EMBEDDING_BASE_URL", ""),
		},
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

// getEmbeddingAPIKey returns the embedding API key based on the provider.
// It tries provider-specific keys first, then falls back to generic keys.
func getEmbeddingAPIKey() string {
	provider := getEnv("EMBEDDING_PROVIDER", "jina")

	// Try provider-specific key first
	switch provider {
	case "dashscope":
		if key := getEnv("DASHSCOPE_API_KEY", ""); key != "" {
			return key
		}
	case "openai":
		if key := getEnv("OPENAI_API_KEY", ""); key != "" {
			return key
		}
	case "jina", "":
		if key := getEnv("JINA_API_KEY", ""); key != "" {
			return key
		}
	}

	// Fall back to generic EMBEDDING_API_KEY
	return getEnv("EMBEDDING_API_KEY", "")
}

// Validate enforces production-only constraints. In development it is a no-op so
// the project keeps running with the bundled defaults. In production it refuses
// to start when ADMIN_TOKEN or ENCRYPTION_KEY are missing or still set to the
// insecure development defaults, and when ENCRYPTION_KEY is not the required
// 32-byte length.
func (c Config) Validate() error {
	if c.App.Environment != "production" {
		return nil
	}

	var problems []string
	if c.AdminToken == "" || c.AdminToken == defaultAdminToken {
		problems = append(problems, "ADMIN_TOKEN must be set to a non-default value")
	}
	if c.EncryptionKey == "" || c.EncryptionKey == defaultEncryptionKey {
		problems = append(problems, "ENCRYPTION_KEY must be set to a non-default 32-byte value")
	} else if len(c.EncryptionKey) != 32 {
		problems = append(problems, fmt.Sprintf("ENCRYPTION_KEY must be 32 bytes, got %d", len(c.EncryptionKey)))
	}
	// A wildcard CORS origin combined with Allow-Credentials: true lets any
	// website make credentialed requests to the admin API. Require concrete
	// hostnames in production.
	if len(c.CORS.AllowedOrigins) == 0 {
		problems = append(problems, "CORS_ALLOWED_ORIGINS must be set in production")
	} else {
		for _, o := range c.CORS.AllowedOrigins {
			if o == "*" {
				problems = append(problems, "CORS_ALLOWED_ORIGINS must not contain '*' in production; list concrete hostnames")
				break
			}
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf("invalid production config: %s", strings.Join(problems, "; "))
	}
	return nil
}

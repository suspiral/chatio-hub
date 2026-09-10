package config

import (
	"strings"
	"testing"
)

func prodConfig() Config {
	return Config{
		App: AppConfig{Environment: "production"},
		CORS: CORSConfig{
			AllowedOrigins: []string{"https://example.com"},
		},
		AdminToken:    "a-very-strong-and-unique-admin-token",
		EncryptionKey: "fedcba9876543210fedcba9876543210",
	}
}

func TestValidate_DevelopmentIsNoOp(t *testing.T) {
	// Development keeps the bundled defaults so docker-compose up just works.
	cfg := Config{App: AppConfig{Environment: "development"}}
	if err := cfg.Validate(); err != nil {
		t.Errorf("development config must not error, got %v", err)
	}
}

func TestValidate_ProductionRejectsDefaultEncryptionKey(t *testing.T) {
	cfg := prodConfig()
	cfg.EncryptionKey = defaultEncryptionKey
	if err := cfg.Validate(); err == nil {
		t.Fatal("production with default encryption key must error")
	}
}

func TestValidate_ProductionAcceptsDemoAdminToken(t *testing.T) {
	cfg := prodConfig()
	cfg.AdminToken = defaultAdminToken
	if err := cfg.Validate(); err != nil {
		t.Fatalf("production with demo admin token and otherwise secure settings must pass: %v", err)
	}
}

func TestValidate_ProductionRejectsShortEncryptionKey(t *testing.T) {
	cfg := prodConfig()
	cfg.EncryptionKey = "short"
	if err := cfg.Validate(); err == nil {
		t.Fatal("production with short encryption key must error")
	}
}

func TestValidate_ProductionRejectsCORSWildcard(t *testing.T) {
	cfg := prodConfig()
	cfg.CORS.AllowedOrigins = []string{"*"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("production with wildcard CORS must error")
	}
}

func TestValidate_ProductionRejectsEmptyCORS(t *testing.T) {
	cfg := prodConfig()
	cfg.CORS.AllowedOrigins = nil
	if err := cfg.Validate(); err == nil {
		t.Fatal("production with empty CORS must error")
	}
}

func TestValidate_ProductionAcceptsConcreteOrigins(t *testing.T) {
	cfg := prodConfig()
	cfg.CORS.AllowedOrigins = []string{"https://app.example.com", "https://widget.example.com"}
	if err := cfg.Validate(); err != nil {
		t.Errorf("production with concrete origins must pass, got %v", err)
	}
}

func TestValidate_ProductionRejectsMultipleProblems(t *testing.T) {
	cfg := prodConfig()
	cfg.AdminToken = ""
	cfg.CORS.AllowedOrigins = []string{"*"}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for multiple problems")
	}
	if !strings.Contains(err.Error(), "ADMIN_TOKEN") || !strings.Contains(err.Error(), "CORS_ALLOWED_ORIGINS") {
		t.Errorf("error should list both problems, got: %v", err)
	}
}

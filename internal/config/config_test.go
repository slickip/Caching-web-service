package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadUsesDefaultsForOptionalSettings(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", strings.Repeat("a", 32))
	t.Setenv("JWT_SECRET", strings.Repeat("b", 32))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddress != ":8080" {
		t.Errorf("HTTPAddress = %q, want %q", cfg.HTTPAddress, ":8080")
	}
	if cfg.JWTAccessTTL != 15*time.Minute {
		t.Errorf("JWTAccessTTL = %s, want 15m", cfg.JWTAccessTTL)
	}
}

func TestLoadRejectsWeakSecrets(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", "short")
	t.Setenv("JWT_SECRET", "short")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}
}

func TestLoadRejectsInvalidDuration(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", strings.Repeat("a", 32))
	t.Setenv("JWT_SECRET", strings.Repeat("b", 32))
	t.Setenv("JWT_ACCESS_TTL", "not-a-duration")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want parsing error")
	}
}

func TestLoadRejectsInvalidRequestSize(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", strings.Repeat("a", 32))
	t.Setenv("JWT_SECRET", strings.Repeat("b", 32))
	t.Setenv("MAX_REQUEST_BYTES", "-1")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}
}

func TestLoadDoesNotUseEmptyEnvironmentValues(t *testing.T) {
	t.Setenv("ADMIN_TOKEN", strings.Repeat("a", 32))
	t.Setenv("JWT_SECRET", strings.Repeat("b", 32))
	t.Setenv("HTTP_ADDRESS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddress == "" {
		t.Error("HTTPAddress is empty, want default")
	}
}

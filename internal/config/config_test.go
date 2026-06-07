package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("OPENLIST_URL", "")
	t.Setenv("OPENLIST_PUBLIC_URL", "")
	t.Setenv("DB_PATH", "")
	t.Setenv("PORT", "")
	t.Setenv("MAX_UPLOAD_SIZE", "")
	t.Setenv("JWT_REFRESH_INTERVAL", "")
	t.Setenv("DEV_MODE", "")

	cfg := Load()

	if cfg.OpenListURL != "http://localhost:5244" {
		t.Fatalf("unexpected OpenListURL: %s", cfg.OpenListURL)
	}
	if cfg.OpenListPublicURL != "http://localhost:5244" {
		t.Fatalf("unexpected OpenListPublicURL: %s", cfg.OpenListPublicURL)
	}
	if cfg.DBPath != "ext-web.db" {
		t.Fatalf("unexpected DBPath: %s", cfg.DBPath)
	}
	if cfg.Port != "8080" {
		t.Fatalf("unexpected Port: %s", cfg.Port)
	}
	if cfg.MaxUploadSize != 500*1024*1024 {
		t.Fatalf("unexpected MaxUploadSize: %d", cfg.MaxUploadSize)
	}
	if cfg.JWTRefreshInterval != 24*time.Hour {
		t.Fatalf("unexpected JWTRefreshInterval: %s", cfg.JWTRefreshInterval)
	}
	if cfg.SessionMaxAge != 24*time.Hour {
		t.Fatalf("unexpected SessionMaxAge: %s", cfg.SessionMaxAge)
	}
	if cfg.DevMode {
		t.Fatal("expected DevMode to default to false")
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("OPENLIST_URL", "http://openlist:5244/")
	t.Setenv("OPENLIST_PUBLIC_URL", "https://files.example")
	t.Setenv("DB_PATH", "/data/ext-web.db")
	t.Setenv("PORT", "9000")
	t.Setenv("MAX_UPLOAD_SIZE", "12345")
	t.Setenv("JWT_REFRESH_INTERVAL", "2h30m")
	t.Setenv("DEV_MODE", "true")

	cfg := Load()

	if cfg.OpenListURL != "http://openlist:5244/" {
		t.Fatalf("unexpected OpenListURL: %s", cfg.OpenListURL)
	}
	if cfg.OpenListPublicURL != "https://files.example" {
		t.Fatalf("unexpected OpenListPublicURL: %s", cfg.OpenListPublicURL)
	}
	if cfg.DBPath != "/data/ext-web.db" {
		t.Fatalf("unexpected DBPath: %s", cfg.DBPath)
	}
	if cfg.Port != "9000" {
		t.Fatalf("unexpected Port: %s", cfg.Port)
	}
	if cfg.MaxUploadSize != 12345 {
		t.Fatalf("unexpected MaxUploadSize: %d", cfg.MaxUploadSize)
	}
	if cfg.JWTRefreshInterval != 150*time.Minute {
		t.Fatalf("unexpected JWTRefreshInterval: %s", cfg.JWTRefreshInterval)
	}
	if !cfg.DevMode {
		t.Fatal("expected DevMode to be true")
	}
}

func TestLoadIgnoresInvalidNumericOverrides(t *testing.T) {
	t.Setenv("MAX_UPLOAD_SIZE", "not-a-number")
	t.Setenv("JWT_REFRESH_INTERVAL", "not-a-duration")

	cfg := Load()

	if cfg.MaxUploadSize != 500*1024*1024 {
		t.Fatalf("invalid MAX_UPLOAD_SIZE should keep default, got %d", cfg.MaxUploadSize)
	}
	if cfg.JWTRefreshInterval != 24*time.Hour {
		t.Fatalf("invalid JWT_REFRESH_INTERVAL should keep default, got %s", cfg.JWTRefreshInterval)
	}
}

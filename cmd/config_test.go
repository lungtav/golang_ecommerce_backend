package main

import (
	"strings"
	"testing"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()

	for _, key := range []string{
		"PORT",
		"DATABASE_URL",
		"GOOSE_DBSTRING",
		"RESEND_API_KEY",
		"JWT_SECRET_KEY",
		"FRONTEND_URL",
		"PAYSTACK_SECRET_KEY",
		"CORS_ALLOWED_ORIGINS",
	} {
		t.Setenv(key, "")
	}
}

func setRequiredEnv(t *testing.T) {
	t.Helper()

	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("RESEND_API_KEY", "resend")
	t.Setenv("JWT_SECRET_KEY", strings.Repeat("s", 32))
	t.Setenv("FRONTEND_URL", "http://localhost:5000")
	t.Setenv("PAYSTACK_SECRET_KEY", "paystack")
}

func TestLoadConfig(t *testing.T) {
	clearConfigEnv(t)
	setRequiredEnv(t)

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}

	if cfg.addr != ":8080" {
		t.Fatalf("addr = %q, want :8080", cfg.addr)
	}
	if cfg.db.dsn != "postgres://localhost/test" {
		t.Fatalf("dsn = %q", cfg.db.dsn)
	}
	if len(cfg.corsAllowedOrigins) != 1 || cfg.corsAllowedOrigins[0] != "http://localhost:5000" {
		t.Fatalf("corsAllowedOrigins = %v, want the frontend URL", cfg.corsAllowedOrigins)
	}
}

func TestLoadConfigUsesPort(t *testing.T) {
	clearConfigEnv(t)
	setRequiredEnv(t)
	t.Setenv("PORT", "9090")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.addr != ":9090" {
		t.Fatalf("addr = %q, want :9090", cfg.addr)
	}
}

func TestLoadConfigFallsBackToGooseDSN(t *testing.T) {
	clearConfigEnv(t)
	setRequiredEnv(t)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("GOOSE_DBSTRING", "postgres://localhost/goose")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.db.dsn != "postgres://localhost/goose" {
		t.Fatalf("dsn = %q, want the goose DSN", cfg.db.dsn)
	}
}

func TestLoadConfigReportsMissingVariables(t *testing.T) {
	clearConfigEnv(t)
	setRequiredEnv(t)
	t.Setenv("PAYSTACK_SECRET_KEY", "")
	t.Setenv("RESEND_API_KEY", "")

	_, err := loadConfig()
	if err == nil {
		t.Fatal("loadConfig() accepted missing required env")
	}
	for _, key := range []string{"PAYSTACK_SECRET_KEY", "RESEND_API_KEY"} {
		if !strings.Contains(err.Error(), key) {
			t.Fatalf("error %q does not name %s", err, key)
		}
	}
}

func TestLoadConfigRejectsShortJWTSecret(t *testing.T) {
	clearConfigEnv(t)
	setRequiredEnv(t)
	t.Setenv("JWT_SECRET_KEY", "too-short")

	if _, err := loadConfig(); err == nil {
		t.Fatal("loadConfig() accepted a short JWT secret")
	}
}

func TestSplitList(t *testing.T) {
	t.Parallel()

	got := splitList(" https://a.example , , https://b.example ")
	if len(got) != 2 || got[0] != "https://a.example" || got[1] != "https://b.example" {
		t.Fatalf("splitList() = %v", got)
	}
}

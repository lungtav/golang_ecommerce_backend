package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lungtav/golang_ecommerce_backend/internals/payments"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/env"
)

type application struct {
	config   config
	db       *pgxpool.Pool
	paystack payments.Initializer
}

type config struct {
	addr               string
	db                 dbConfig
	resendApiKey       string
	jwtSecretKey       string
	frontendUrl        string
	paystackSecretKey  string
	corsAllowedOrigins []string
	shutdownTimeout    time.Duration
}

type dbConfig struct {
	dsn string
}

func loadConfig() (config, error) {
	cfg := config{
		addr: ":" + env.Get("PORT", "8080"),
		db: dbConfig{
			// DATABASE_URL is the conventional name; fall back to the goose
			// variable so existing local setups keep working.
			dsn: env.Get("DATABASE_URL", env.Get("GOOSE_DBSTRING", "")),
		},
		resendApiKey:      env.Get("RESEND_API_KEY", ""),
		jwtSecretKey:      env.Get("JWT_SECRET_KEY", ""),
		frontendUrl:       env.Get("FRONTEND_URL", ""),
		paystackSecretKey: env.Get("PAYSTACK_SECRET_KEY", ""),
		corsAllowedOrigins: splitList(env.Get(
			"CORS_ALLOWED_ORIGINS",
			env.Get("FRONTEND_URL", ""),
		)),
		shutdownTimeout: 10 * time.Second,
	}

	required := []struct {
		key   string
		value string
	}{
		{"DATABASE_URL (or GOOSE_DBSTRING)", cfg.db.dsn},
		{"FRONTEND_URL", cfg.frontendUrl},
		{"RESEND_API_KEY", cfg.resendApiKey},
		{"JWT_SECRET_KEY", cfg.jwtSecretKey},
		{"PAYSTACK_SECRET_KEY", cfg.paystackSecretKey},
	}

	var missing []string
	for _, v := range required {
		if strings.TrimSpace(v.value) == "" {
			missing = append(missing, v.key)
		}
	}
	if len(missing) > 0 {
		return config{}, fmt.Errorf("missing required env: %s", strings.Join(missing, ", "))
	}

	if len(cfg.jwtSecretKey) < 32 {
		return config{}, fmt.Errorf("JWT_SECRET_KEY must be at least 32 characters")
	}

	return cfg, nil
}

func splitList(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

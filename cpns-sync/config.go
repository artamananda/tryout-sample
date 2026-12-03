package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// DefaultSourceURL is the SSCASN list of every formation of the 2026
// national CASN selection.
const DefaultSourceURL = "https://api-rekrutmen.bkn.go.id/portal/api/spf/01a1f6d0-b9de-7098-8ffc-ea929f5ad285"

// Config comes from environment variables (see .env.example).
type Config struct {
	Addr            string        // HTTP listen address, e.g. ":8090"
	DatabaseURL     string        // postgres://user:pass@host:5432/db?sslmode=disable
	SourceURL       string        // SSCASN formation list
	RefreshInterval time.Duration // how often to fetch from BKN
	AllowedOrigins  []string      // CORS: the TELISIK web and CMS addresses, or "*"
	JWTSecret       string        // same JWT_SECRET_KEY as the TELISIK backend (admin endpoints)
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadEnvFile reads KEY=VALUE lines from a .env file next to the binary (if
// any). Variables already set in the environment win.
func loadEnvFile(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, set := os.LookupEnv(key); !set {
			os.Setenv(key, value)
		}
	}
}

func loadConfig() (Config, error) {
	loadEnvFile(env("ENV_FILE", ".env"))
	interval, err := time.ParseDuration(env("REFRESH_INTERVAL", "6h"))
	if err != nil || interval < 10*time.Minute {
		return Config{}, fmt.Errorf("REFRESH_INTERVAL tidak valid (minimal 10m): %q", os.Getenv("REFRESH_INTERVAL"))
	}
	cfg := Config{
		Addr:            env("ADDR", ":8090"),
		DatabaseURL:     env("DATABASE_URL", ""),
		SourceURL:       env("SOURCE_URL", DefaultSourceURL),
		RefreshInterval: interval,
		JWTSecret:       env("JWT_SECRET_KEY", ""),
	}
	for _, origin := range strings.Split(env("ALLOWED_ORIGINS", "*"), ",") {
		if origin = strings.TrimRight(strings.TrimSpace(origin), "/"); origin != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}
	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("DATABASE_URL wajib diisi")
	}
	return cfg, nil
}

// Package config loads typed application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultPort  = "8080"
	minSecretLen = 32

	envProduction  = "production"
	envDevelopment = "development"
)

// devSecretMarkers identify placeholder secrets that must never run in production.
var devSecretMarkers = []string{"dev-only", "change-me"}

// Config holds the settings the API needs to start.
type Config struct {
	DatabaseURL       string
	JWTSecret         string
	AppEnv            string
	Port              string
	TrustForwardedFor bool
}

// Load reads settings through getenv so callers and tests control the source.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		DatabaseURL: getenv("DATABASE_URL"),
		JWTSecret:   getenv("JWT_SECRET"),
		Port:        getenv("PORT"),
	}

	switch v := getenv("APP_ENV"); v {
	case "", envProduction:
		cfg.AppEnv = envProduction
	case envDevelopment:
		cfg.AppEnv = envDevelopment
	default:
		return Config{}, fmt.Errorf("config: APP_ENV %q must be %q or %q", v, envProduction, envDevelopment)
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < minSecretLen {
		return Config{}, fmt.Errorf("config: JWT_SECRET must be at least %d bytes", minSecretLen)
	}
	if cfg.AppEnv != envDevelopment && hasDevSecretMarker(cfg.JWTSecret) {
		return Config{}, errors.New("config: JWT_SECRET looks like a development secret; set a real secret or APP_ENV=development")
	}
	if cfg.Port == "" {
		cfg.Port = defaultPort
	}
	if n, err := strconv.Atoi(cfg.Port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("config: PORT %q is not a valid port", cfg.Port)
	}
	switch v := getenv("TRUST_FORWARDED_FOR"); v {
	case "", "false":
	case "true":
		cfg.TrustForwardedFor = true
	default:
		return Config{}, fmt.Errorf("config: TRUST_FORWARDED_FOR %q must be \"true\" or \"false\"", v)
	}
	return cfg, nil
}

func hasDevSecretMarker(secret string) bool {
	lower := strings.ToLower(secret)
	for _, m := range devSecretMarkers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

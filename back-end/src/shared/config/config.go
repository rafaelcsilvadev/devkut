// Package config loads typed application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"strconv"
)

const (
	defaultPort  = "8080"
	minSecretLen = 32
)

// Config holds the settings the API needs to start.
type Config struct {
	DatabaseURL       string
	JWTSecret         string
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

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < minSecretLen {
		return Config{}, fmt.Errorf("config: JWT_SECRET must be at least %d bytes", minSecretLen)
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

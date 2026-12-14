package config_test

import (
	"strings"
	"testing"

	"devkurt/back-end/src/shared/config"
)

const validSecret = "0123456789abcdef0123456789abcdef" // 32 bytes

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadValid(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{
		"DATABASE_URL": "postgres://u:p@h/db",
		"JWT_SECRET":   validSecret,
		"PORT":         "9090",
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://u:p@h/db" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.JWTSecret != validSecret {
		t.Errorf("JWTSecret = %q", cfg.JWTSecret)
	}
	if cfg.Port != "9090" {
		t.Errorf("Port = %q, want 9090", cfg.Port)
	}
}

func TestLoadDefaultPort(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{
		"DATABASE_URL": "postgres://u:p@h/db",
		"JWT_SECRET":   validSecret,
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"missing database url", map[string]string{"JWT_SECRET": validSecret}, "DATABASE_URL"},
		{"missing jwt secret", map[string]string{"DATABASE_URL": "x"}, "JWT_SECRET"},
		{"short jwt secret", map[string]string{"DATABASE_URL": "x", "JWT_SECRET": "short"}, "JWT_SECRET"},
		{"secret 31 bytes", map[string]string{"DATABASE_URL": "x", "JWT_SECRET": validSecret[:31]}, "JWT_SECRET"},
		{"non numeric port", map[string]string{"DATABASE_URL": "x", "JWT_SECRET": validSecret, "PORT": "abc"}, "PORT"},
		{"port zero", map[string]string{"DATABASE_URL": "x", "JWT_SECRET": validSecret, "PORT": "0"}, "PORT"},
		{"port too high", map[string]string{"DATABASE_URL": "x", "JWT_SECRET": validSecret, "PORT": "65536"}, "PORT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(env(tt.env))
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not mention %q", err, tt.want)
			}
		})
	}
}

func TestLoadTrustForwardedFor(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"unset", "", false},
		{"false", "false", false},
		{"true", "true", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Load(env(map[string]string{
				"DATABASE_URL":        "x",
				"JWT_SECRET":          validSecret,
				"TRUST_FORWARDED_FOR": tt.value,
			}))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.TrustForwardedFor != tt.want {
				t.Errorf("TrustForwardedFor = %v, want %v", cfg.TrustForwardedFor, tt.want)
			}
		})
	}
}

func TestLoadTrustForwardedForInvalid(t *testing.T) {
	for _, value := range []string{"yes", "1", "TRUE"} {
		t.Run(value, func(t *testing.T) {
			_, err := config.Load(env(map[string]string{
				"DATABASE_URL":        "x",
				"JWT_SECRET":          validSecret,
				"TRUST_FORWARDED_FOR": value,
			}))
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "TRUST_FORWARDED_FOR") {
				t.Errorf("error %q does not mention TRUST_FORWARDED_FOR", err)
			}
		})
	}
}

const devSecret = "dev-only-secret-change-me-0123456789abcdef"

func devSecretEnv(appEnv, secret string) map[string]string {
	m := map[string]string{"DATABASE_URL": "x", "JWT_SECRET": secret}
	if appEnv != "" {
		m["APP_ENV"] = appEnv
	}
	return m
}

func TestLoadRejectsDevSecretOutsideDevelopment(t *testing.T) {
	tests := []struct {
		name   string
		appEnv string
		secret string
	}{
		{"unset env", "", devSecret},
		{"production", "production", devSecret},
		{"mixed case marker dev-only", "production", "Dev-Only-Secret-0123456789abcdef012345"},
		{"mixed case marker change-me", "", "Prod-CHANGE-ME-0123456789abcdef012345"},
		{"marker change-me only", "production", "change-me-0123456789abcdef0123456789"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(env(devSecretEnv(tt.appEnv, tt.secret)))
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "JWT_SECRET") {
				t.Errorf("error %q does not mention JWT_SECRET", err)
			}
			if strings.Contains(err.Error(), tt.secret) {
				t.Errorf("error %q leaks the secret value", err)
			}
		})
	}
}

func TestLoadAcceptsDevSecretInDevelopment(t *testing.T) {
	cfg, err := config.Load(env(devSecretEnv("development", devSecret)))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv = %q, want development", cfg.AppEnv)
	}
}

func TestLoadAppEnvDefaultsToProduction(t *testing.T) {
	cfg, err := config.Load(env(devSecretEnv("", validSecret)))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AppEnv != "production" {
		t.Errorf("AppEnv = %q, want production", cfg.AppEnv)
	}
}

func TestLoadRejectsInvalidAppEnv(t *testing.T) {
	for _, value := range []string{"staging", "Production", "Development", "prod"} {
		t.Run(value, func(t *testing.T) {
			_, err := config.Load(env(devSecretEnv(value, validSecret)))
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "APP_ENV") {
				t.Errorf("error %q does not mention APP_ENV", err)
			}
		})
	}
}

func TestLoadKeepsMinimumSecretLengthInEveryEnvironment(t *testing.T) {
	for _, appEnv := range []string{"", "production", "development"} {
		t.Run("env "+appEnv, func(t *testing.T) {
			_, err := config.Load(env(devSecretEnv(appEnv, validSecret[:31])))
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "JWT_SECRET") {
				t.Errorf("error %q does not mention JWT_SECRET", err)
			}
			if strings.Contains(err.Error(), validSecret[:31]) {
				t.Errorf("error %q leaks the secret value", err)
			}
		})
	}
}

func TestLoadShortDevSecretNeverStartsInProduction(t *testing.T) {
	_, err := config.Load(env(devSecretEnv("production", "dev-only")))
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("error %q does not mention JWT_SECRET", err)
	}
}

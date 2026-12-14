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

package config_test

import (
	"strings"
	"testing"

	"devkurt/front-end/src/shared/config"
)

func env(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestLoad_Defaults(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if cfg.Port != "3000" {
		t.Errorf("Port = %q, want %q", cfg.Port, "3000")
	}
	if got := cfg.APIURL.String(); got != "http://localhost:8080" {
		t.Errorf("APIURL = %q, want %q", got, "http://localhost:8080")
	}
}

func TestLoad_CustomPort(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"PORT": "4000"}))
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if cfg.Port != "4000" {
		t.Errorf("Port = %q, want %q", cfg.Port, "4000")
	}
}

func TestLoad_ValidAPIURL(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"API_URL": "https://api.example.com"}))
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if got := cfg.APIURL.String(); got != "https://api.example.com" {
		t.Errorf("APIURL = %q, want %q", got, "https://api.example.com")
	}
}

func TestLoad_EmptyAPIURLUsesDefault(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"API_URL": ""}))
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if got := cfg.APIURL.String(); got != "http://localhost:8080" {
		t.Errorf("APIURL = %q, want %q", got, "http://localhost:8080")
	}
}

func TestLoad_InvalidAPIURL(t *testing.T) {
	tests := map[string]string{
		"non-http scheme": "ftp://x",
		"missing scheme":  "localhost:8080",
		"no host":         "http://",
		"relative path":   "/api",
	}
	for name, value := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := config.Load(env(map[string]string{"API_URL": value}))
			if err == nil {
				t.Fatalf("Load(API_URL=%q) error = nil, want error", value)
			}
			if !strings.Contains(err.Error(), "API_URL") {
				t.Errorf("error %q does not name API_URL", err.Error())
			}
		})
	}
}

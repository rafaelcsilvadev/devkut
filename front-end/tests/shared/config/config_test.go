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

func TestLoad_CookieSecureValid(t *testing.T) {
	tests := map[string]struct {
		vars map[string]string
		want bool
	}{
		"unset": {nil, false},
		"empty": {map[string]string{"COOKIE_SECURE": ""}, false},
		"false": {map[string]string{"COOKIE_SECURE": "false"}, false},
		"true":  {map[string]string{"COOKIE_SECURE": "true"}, true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			cfg, err := config.Load(env(tc.vars))
			if err != nil {
				t.Fatalf("Load() error = %v, want nil", err)
			}
			if cfg.CookieSecure != tc.want {
				t.Errorf("CookieSecure = %v, want %v", cfg.CookieSecure, tc.want)
			}
		})
	}
}

func TestLoad_CookieSecureInvalid(t *testing.T) {
	for _, value := range []string{"maybe", "1", "TRUE", " true"} {
		t.Run(value, func(t *testing.T) {
			_, err := config.Load(env(map[string]string{"COOKIE_SECURE": value}))
			if err == nil {
				t.Fatalf("Load(COOKIE_SECURE=%q) error = nil, want error", value)
			}
			if !strings.Contains(err.Error(), "COOKIE_SECURE") {
				t.Errorf("error %q does not name COOKIE_SECURE", err.Error())
			}
		})
	}
}

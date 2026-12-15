package apiclient_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"devkurt/front-end/src/shared/apiclient"
)

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		xff        string
		want       string
	}{
		{"ipv4 with port", "203.0.113.7:5123", "", "203.0.113.7"},
		{"ipv6 with port", "[2001:db8::1]:5123", "", "2001:db8::1"},
		{"address without a port is returned unchanged", "203.0.113.7", "", "203.0.113.7"},
		{"X-Forwarded-For is ignored", "203.0.113.7:5123", "1.2.3.4", "203.0.113.7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tt.remoteAddr
			if tt.xff != "" {
				r.Header.Set("X-Forwarded-For", tt.xff)
			}
			if got := apiclient.ClientIP(r); got != tt.want {
				t.Errorf("ClientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

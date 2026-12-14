package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"devkurt/back-end/src/shared/httpx"
)

func newIPRequest(remoteAddr, forwarded string, setHeader bool) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = remoteAddr
	if setHeader {
		req.Header.Set("X-Forwarded-For", forwarded)
	}
	return req
}

func TestClientIPRemoteAddr(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		want       string
	}{
		{"ipv4 with port", "10.0.0.1:5555", "10.0.0.1"},
		{"address without port is returned whole", "10.0.0.1", "10.0.0.1"},
		{"ipv6 with port", "[::1]:80", "::1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := httpx.ClientIP(newIPRequest(tt.remoteAddr, "", false), false)
			if got != tt.want {
				t.Fatalf("ClientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestClientIPForwardedFor(t *testing.T) {
	tests := []struct {
		name      string
		trust     bool
		header    string
		setHeader bool
		want      string
	}{
		{"trust off ignores header", false, "1.1.1.1", true, "10.0.0.1"},
		{"trust on takes right-most entry", true, "a, b, c", true, "c"},
		{"trust on trims entries", true, "  1.1.1.1 ,   2.2.2.2  ", true, "2.2.2.2"},
		{"trust on with header absent falls back", true, "", false, "10.0.0.1"},
		{"trust on with header empty falls back", true, "", true, "10.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := httpx.ClientIP(newIPRequest("10.0.0.1:5555", tt.header, tt.setHeader), tt.trust)
			if got != tt.want {
				t.Fatalf("ClientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

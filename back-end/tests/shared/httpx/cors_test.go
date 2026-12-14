package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"devkurt/back-end/src/shared/httpx"
)

func newCORSRequest(method, origin string) *http.Request {
	req := httptest.NewRequest(method, "/auth/login", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	return req
}

func newPreflight(origin string) *http.Request {
	req := newCORSRequest(http.MethodOptions, origin)
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	return req
}

func hasAllowHeaders(h http.Header) bool {
	for name := range h {
		if strings.HasPrefix(name, "Access-Control-Allow-") {
			return true
		}
	}
	return false
}

func corsInner(status int, called *bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*called = true
		w.WriteHeader(status)
	})
}

func TestCORSAllowsLocalhostOrigins(t *testing.T) {
	allowed := []string{
		"http://localhost:3000",
		"https://localhost",
		"http://127.0.0.1:5173",
	}
	for _, origin := range allowed {
		var called bool
		handler := httpx.CORS()(corsInner(http.StatusOK, &called))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, newCORSRequest(http.MethodGet, origin))

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("origin %q: Allow-Origin = %q, want %q", origin, got, origin)
		}
		if got := rec.Header().Get("Vary"); got != "Origin" {
			t.Errorf("origin %q: Vary = %q, want %q", origin, got, "Origin")
		}
		if !called {
			t.Errorf("origin %q: inner handler was not called", origin)
		}
	}
}

func TestCORSRejectsOtherOrigins(t *testing.T) {
	rejected := []string{
		"http://localhost.evil.com",
		"http://evil.com",
		"null",
		"http://localhost@evil.com",
		"ftp://localhost",
		"",
	}
	for _, origin := range rejected {
		var called bool
		handler := httpx.CORS()(corsInner(http.StatusOK, &called))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, newCORSRequest(http.MethodGet, origin))

		if hasAllowHeaders(rec.Header()) {
			t.Errorf("origin %q: Access-Control-Allow-* present: %v", origin, rec.Header())
		}
		if !called {
			t.Errorf("origin %q: inner handler was not called", origin)
		}
	}
}

func TestCORSAnswersAllowedPreflight(t *testing.T) {
	var called bool
	handler := httpx.CORS()(corsInner(http.StatusTeapot, &called))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newPreflight("http://localhost:3000"))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	want := map[string]string{
		"Access-Control-Allow-Origin":  "http://localhost:3000",
		"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers": "Authorization, Content-Type",
		"Access-Control-Max-Age":       "600",
		"Vary":                         "Origin",
	}
	for name, value := range want {
		if got := rec.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if called {
		t.Error("inner handler was called for a preflight")
	}
}

func TestCORSAnswersDisallowedPreflightWithoutAllowHeaders(t *testing.T) {
	var called bool
	handler := httpx.CORS()(corsInner(http.StatusTeapot, &called))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newPreflight("http://localhost.evil.com"))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if hasAllowHeaders(rec.Header()) {
		t.Errorf("Access-Control-Allow-* present: %v", rec.Header())
	}
	if called {
		t.Error("inner handler was called for a preflight")
	}
}

func TestCORSOptionsWithoutRequestMethodIsNotAPreflight(t *testing.T) {
	var called bool
	handler := httpx.CORS()(corsInner(http.StatusUnauthorized, &called))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newCORSRequest(http.MethodOptions, "http://localhost:3000"))

	if !called {
		t.Error("inner handler was not called")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestCORSNeverAllowsCredentials(t *testing.T) {
	var called bool
	handler := httpx.CORS()(corsInner(http.StatusOK, &called))
	for _, req := range []*http.Request{
		newPreflight("http://localhost:3000"),
		newCORSRequest(http.MethodGet, "http://localhost:3000"),
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if _, present := rec.Header()["Access-Control-Allow-Credentials"]; present {
			t.Errorf("%s: Access-Control-Allow-Credentials is present", req.Method)
		}
	}
}

func TestCORSKeepsInnerStatusAndAddsHeaders(t *testing.T) {
	statuses := []int{
		http.StatusUnauthorized,
		http.StatusNotFound,
		http.StatusTooManyRequests,
	}
	for _, status := range statuses {
		var called bool
		handler := httpx.CORS()(corsInner(status, &called))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, newCORSRequest(http.MethodPost, "http://127.0.0.1:5173"))

		if rec.Code != status {
			t.Errorf("status = %d, want %d", rec.Code, status)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:5173" {
			t.Errorf("status %d: Allow-Origin = %q, want %q", status, got, "http://127.0.0.1:5173")
		}
		if !called {
			t.Errorf("status %d: inner handler was not called", status)
		}
	}
}

package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"devkurt/back-end/src/shared/httpx"
)

var requestIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func serveWithRequestID(t *testing.T, inbound string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var seen string
	handler := httpx.RequestID()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = httpx.RequestIDFrom(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if inbound != "" {
		req.Header.Set("X-Request-Id", inbound)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec, seen
}

func TestRequestIDHeaderIs32LowercaseHex(t *testing.T) {
	rec, _ := serveWithRequestID(t, "")

	if got := rec.Header().Get("X-Request-Id"); !requestIDPattern.MatchString(got) {
		t.Fatalf("X-Request-Id = %q, want 32 lowercase hex chars", got)
	}
}

func TestRequestIDDiffersBetweenRequests(t *testing.T) {
	first, _ := serveWithRequestID(t, "")
	second, _ := serveWithRequestID(t, "")

	if first.Header().Get("X-Request-Id") == second.Header().Get("X-Request-Id") {
		t.Fatalf("two requests got the same id %q", first.Header().Get("X-Request-Id"))
	}
}

func TestRequestIDIgnoresInboundHeader(t *testing.T) {
	rec, seen := serveWithRequestID(t, "attacker-value")

	got := rec.Header().Get("X-Request-Id")
	if got == "attacker-value" || !requestIDPattern.MatchString(got) {
		t.Fatalf("X-Request-Id = %q, want a server-generated id", got)
	}
	if seen == "attacker-value" {
		t.Fatalf("context id = %q, inbound value must be ignored", seen)
	}
}

func TestRequestIDFromReturnsTheResponseValue(t *testing.T) {
	rec, seen := serveWithRequestID(t, "")

	if want := rec.Header().Get("X-Request-Id"); seen != want {
		t.Fatalf("RequestIDFrom = %q, want %q", seen, want)
	}
}

func TestRequestIDFromIsEmptyWithoutMiddleware(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	if got := httpx.RequestIDFrom(req.Context()); got != "" {
		t.Fatalf("RequestIDFrom = %q, want empty string", got)
	}
}

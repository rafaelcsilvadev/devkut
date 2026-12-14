package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"devkurt/back-end/src/shared/httpx"
)

func TestSecurityHeadersAreSetOnEveryStatus(t *testing.T) {
	statuses := []int{
		http.StatusOK,
		http.StatusUnauthorized,
		http.StatusNotFound,
		http.StatusRequestEntityTooLarge,
		http.StatusTooManyRequests,
		http.StatusInternalServerError,
	}
	for _, status := range statuses {
		handler := httpx.SecurityHeaders()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		if rec.Code != status {
			t.Fatalf("status = %d, want %d", rec.Code, status)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("status %d: X-Content-Type-Options = %q, want %q", status, got, "nosniff")
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("status %d: Cache-Control = %q, want %q", status, got, "no-store")
		}
	}
}

func TestSecurityHeadersAreSetWhenHandlerWritesNothing(t *testing.T) {
	handler := httpx.SecurityHeaders()(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if got := rec.Result().Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want %q", got, "nosniff")
	}
	if got := rec.Result().Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want %q", got, "no-store")
	}
}

package controller_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"devkurt/back-end/src/app"
	authcontroller "devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/modules/ops/controller"
	"devkurt/back-end/tests/modules/auth/fakes"
)

var (
	jwtSecret = []byte("test-secret-test-secret-test-secret")
	now       = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	clock     = func() time.Time { return now }
)

// newRouter builds the real router with the health controller registered.
func newRouter(t *testing.T) http.Handler {
	t.Helper()
	repo := fakes.NewUserRepository()
	svc, err := service.NewAuthService(repo, fakes.Hasher{}, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return app.NewRouter(app.Deps{
		Auth:     authcontroller.NewAuthController(svc),
		Verifier: token.NewVerifier(jwtSecret, clock),
		Users:    repo,
		Routes: map[string]http.Handler{
			"GET /healthz": http.HandlerFunc(controller.NewHealthController().Health),
		},
	})
}

func get(h http.Handler, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// OPS-01: 200 with the exact body, without authentication.
func TestHealthReturnsOkWithoutToken(t *testing.T) {
	rec := get(newRouter(t), "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
		t.Fatalf("body = %q, want {\"status\":\"ok\"}", got)
	}
}

// OPS-01: still public when the caller sends an invalid token.
func TestHealthReturnsOkWithInvalidToken(t *testing.T) {
	rec := get(newRouter(t), "Bearer not-a-valid-token")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
		t.Fatalf("body = %q, want {\"status\":\"ok\"}", got)
	}
}

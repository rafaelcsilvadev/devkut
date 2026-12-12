package controller_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"devkurt/back-end/src/app"
	"devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/httpx"
	"devkurt/back-end/tests/modules/auth/fakes"
)

// newRouter builds the real router over real services and a fake repository.
// GET /stub is a protected route that echoes the authenticated user id;
// GET /healthz is a public route.
func newRouter(t *testing.T) http.Handler {
	t.Helper()
	repo := fakes.NewUserRepository()
	svc, err := service.NewAuthService(repo, fakes.Hasher{}, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return app.NewRouter(app.Deps{
		Auth:     controller.NewAuthController(svc),
		Verifier: token.NewVerifier(jwtSecret, clock),
		Users:    repo,
		Routes: map[string]http.Handler{
			"GET /stub": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				httpx.WriteJSON(w, http.StatusOK, map[string]string{"user_id": httpx.UserID(r.Context()).String()})
			}),
			"GET /healthz": http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		},
	})
}

func get(h http.Handler, path, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// AUTH-07: the public allowlist works without a token.
func TestRouterAllowlistedRoutesNeedNoToken(t *testing.T) {
	h := newRouter(t)

	if rec := post(h, "/auth/register", validRegister); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want 201", rec.Code)
	}
	if rec := post(h, "/auth/login", `{"email":"alice@example.com","password":"s3cretpw"}`); rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200", rec.Code)
	}
	if rec := get(h, "/healthz", ""); rec.Code != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", rec.Code)
	}
}

// AUTH-07: default deny for a path that is not registered at all.
func TestRouterUnregisteredPathWithoutTokenIs401(t *testing.T) {
	rec := get(newRouter(t), "/no/such/route", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if got := errorCode(t, rec); got != "unauthorized" {
		t.Fatalf("error code = %q, want unauthorized", got)
	}
}

// AUTH-07: a registered protected route without a token.
func TestRouterProtectedRouteWithoutTokenIs401(t *testing.T) {
	rec := get(newRouter(t), "/stub", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if got := errorCode(t, rec); got != "unauthorized" {
		t.Fatalf("error code = %q, want unauthorized", got)
	}
}

// AUTH-07: a public path under another method is not on the allowlist.
func TestRouterAllowlistIsMethodSpecific(t *testing.T) {
	rec := get(newRouter(t), "/auth/login", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

// AUTH-04 + AUTH-07: register, login, then reach a protected route.
func TestRouterRegisterLoginThenProtectedRouteIs200(t *testing.T) {
	h := newRouter(t)

	reg := post(h, "/auth/register", validRegister)
	if reg.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want 201", reg.Code)
	}
	userID, _ := decode(t, reg)["id"].(string)

	login := post(h, "/auth/login", `{"email":"alice@example.com","password":"s3cretpw"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200", login.Code)
	}
	tok, _ := decode(t, login)["token"].(string)

	rec := get(h, "/stub", "Bearer "+tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("protected status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(strings.NewReader(rec.Body.String())).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["user_id"] != userID {
		t.Fatalf("user_id = %q, want %q", body["user_id"], userID)
	}
}

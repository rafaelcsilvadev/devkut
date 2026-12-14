package controller_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/security"
	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/tests/modules/auth/fakes"
)

// INP-07: the real bcrypt hasher, not the fake, sees the over-long password.
func newBcryptMux(t *testing.T) *http.ServeMux {
	t.Helper()
	svc, err := service.NewAuthService(fakes.NewUserRepository(), security.NewBcryptHasher(bcrypt.MinCost), token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	c := controller.NewAuthController(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", c.Register)
	mux.HandleFunc("POST /auth/login", c.Login)
	return mux
}

// INP-07: bcrypt would truncate the 73-byte password to the registered
// 72-byte one and log in; the guard makes it a plain 401.
func TestLoginWithPasswordOneByteOverLimitIs401(t *testing.T) {
	mux := newBcryptMux(t)
	prefix := strings.Repeat("a", 72)
	post(mux, "/auth/register", `{"username":"alice","email":"alice@example.com","password":"`+prefix+`"}`)

	rec := post(mux, "/auth/login", `{"email":"alice@example.com","password":"`+prefix+`b"}`)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if got := errorCode(t, rec); got != "invalid_credentials" {
		t.Fatalf("code = %q, want invalid_credentials", got)
	}
}

func TestLoginWithOverLongPasswordIsIdentical401(t *testing.T) {
	mux := newBcryptMux(t)
	post(mux, "/auth/register", validRegister)

	long := strings.Repeat("a", 100)
	known := post(mux, "/auth/login", `{"email":"alice@example.com","password":"`+long+`"}`)
	unknown := post(mux, "/auth/login", `{"email":"nobody@example.com","password":"`+long+`"}`)

	for name, rec := range map[string]*httptest.ResponseRecorder{"known email": known, "unknown email": unknown} {
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: status = %d, want 401", name, rec.Code)
		}
		if got := errorCode(t, rec); got != "invalid_credentials" {
			t.Fatalf("%s: code = %q, want invalid_credentials", name, got)
		}
	}
	if known.Body.String() != unknown.Body.String() {
		t.Fatalf("bodies differ: %q vs %q", known.Body.String(), unknown.Body.String())
	}
}

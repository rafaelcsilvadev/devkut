package controller_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/tests/modules/auth/fakes"
)

var (
	jwtSecret = []byte("test-secret-test-secret-test-secret")
	now       = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
)

func clock() time.Time { return now }

func newMux(t *testing.T) *http.ServeMux {
	t.Helper()
	svc, err := service.NewAuthService(fakes.NewUserRepository(), fakes.Hasher{}, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	c := controller.NewAuthController(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", c.Register)
	mux.HandleFunc("POST /auth/login", c.Login)
	return mux
}

func post(mux http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return m
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	e, _ := decode(t, rec)["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

const validRegister = `{"username":"alice","email":"Alice@Example.com","password":"s3cretpw"}`

// AUTH-01
func TestRegisterReturns201WithoutPasswordData(t *testing.T) {
	rec := post(newMux(t), "/auth/register", validRegister)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	body := decode(t, rec)
	if body["id"] == "" || body["id"] == nil {
		t.Fatalf("id missing: %v", body)
	}
	if body["username"] != "alice" || body["email"] != "alice@example.com" {
		t.Fatalf("body = %v, want username alice and email alice@example.com", body)
	}
	if len(body) != 3 {
		t.Fatalf("body has keys %v, want only id, username, email", body)
	}
	if strings.Contains(rec.Body.String(), "s3cretpw") || strings.Contains(rec.Body.String(), "fake-hash") {
		t.Fatalf("body leaks password data: %s", rec.Body.String())
	}
}

// AUTH-02
func TestRegisterDuplicateReturns409(t *testing.T) {
	mux := newMux(t)
	post(mux, "/auth/register", validRegister)

	rec := post(mux, "/auth/register", validRegister)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	if got := errorCode(t, rec); got != "already_exists" {
		t.Fatalf("code = %q, want already_exists", got)
	}
}

// AUTH-03
func TestRegisterInvalidInputReturns422(t *testing.T) {
	cases := map[string]string{
		"missing email":      `{"username":"alice","password":"s3cretpw"}`,
		"short password":     `{"username":"alice","email":"a@example.com","password":"short"}`,
		"domain without dot": `{"username":"alice","email":"user@localhost","password":"s3cretpw"}`,
		"255-byte email":     `{"username":"alice","email":"` + strings.Repeat("a", 64) + "@" + strings.Repeat("d", 187) + `.co","password":"s3cretpw"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			rec := post(newMux(t), "/auth/register", body)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422", rec.Code)
			}
			if got := errorCode(t, rec); got != "validation_failed" {
				t.Fatalf("code = %q, want validation_failed", got)
			}
		})
	}
}

// AUTH-04
func TestLoginReturns200WithToken(t *testing.T) {
	mux := newMux(t)
	post(mux, "/auth/register", validRegister)

	rec := post(mux, "/auth/login", `{"email":"alice@example.com","password":"s3cretpw"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	tok, _ := decode(t, rec)["token"].(string)
	if _, err := token.NewVerifier(jwtSecret, clock).Verify(tok); err != nil {
		t.Fatalf("token %q does not verify: %v", tok, err)
	}
}

// AUTH-05
func TestLoginFailuresReturnIdentical401(t *testing.T) {
	mux := newMux(t)
	post(mux, "/auth/register", validRegister)

	wrongPassword := post(mux, "/auth/login", `{"email":"alice@example.com","password":"wrongpass"}`)
	unknownEmail := post(mux, "/auth/login", `{"email":"nobody@example.com","password":"s3cretpw"}`)

	for name, rec := range map[string]*httptest.ResponseRecorder{"wrong password": wrongPassword, "unknown email": unknownEmail} {
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: status = %d, want 401", name, rec.Code)
		}
		if got := errorCode(t, rec); got != "invalid_credentials" {
			t.Fatalf("%s: code = %q, want invalid_credentials", name, got)
		}
	}
	if wrongPassword.Body.String() != unknownEmail.Body.String() {
		t.Fatalf("bodies differ: %q vs %q", wrongPassword.Body.String(), unknownEmail.Body.String())
	}
}

// Edge case: invalid JSON -> 400 bad_request
func TestInvalidJSONReturns400(t *testing.T) {
	for _, path := range []string{"/auth/register", "/auth/login"} {
		t.Run(path, func(t *testing.T) {
			rec := post(newMux(t), path, `{not json`)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			if got := errorCode(t, rec); got != "bad_request" {
				t.Fatalf("code = %q, want bad_request", got)
			}
		})
	}
}

package controller_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/middleware"
	"devkurt/back-end/src/modules/auth/model"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/httpx"
	"devkurt/back-end/tests/modules/auth/fakes"
)

type protected struct {
	handler http.Handler
	reached *bool
	userID  *uuid.UUID
	issuer  *token.Issuer
	user    model.User
}

// newProtected wires the auth middleware around a handler that records the
// user id it sees. The repository holds one existing user.
func newProtected(t *testing.T) protected {
	t.Helper()
	repo := fakes.NewUserRepository()
	user := model.User{ID: uuid.New(), Username: "alice", Email: "alice@example.com", PasswordHash: "h"}
	if err := repo.Create(context.Background(), user); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	var reached bool
	var seen uuid.UUID
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		seen = httpx.UserID(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	return protected{
		handler: middleware.Auth(token.NewVerifier(jwtSecret, clock), repo)(next),
		reached: &reached,
		userID:  &seen,
		issuer:  token.NewIssuer(jwtSecret, clock),
		user:    user,
	}
}

func (p protected) call(authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/anything", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	p.handler.ServeHTTP(rec, req)
	return rec
}

func (p protected) assertUnauthorized(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if got := errorCode(t, rec); got != "unauthorized" {
		t.Fatalf("error code = %q, want unauthorized", got)
	}
	if *p.reached {
		t.Fatal("handler was reached, want it blocked")
	}
}

// AUTH-07: no Authorization header.
func TestMiddlewareRejectsMissingHeader(t *testing.T) {
	p := newProtected(t)
	p.assertUnauthorized(t, p.call(""))
}

// AUTH-07: scheme other than Bearer.
func TestMiddlewareRejectsWrongScheme(t *testing.T) {
	p := newProtected(t)
	tok, _ := p.issuer.Issue(p.user.ID)
	p.assertUnauthorized(t, p.call("Basic "+tok))
}

// AUTH-07: Bearer with no token and a token that is not a JWT.
func TestMiddlewareRejectsMalformedToken(t *testing.T) {
	for _, header := range []string{"Bearer", "Bearer ", "Bearer not-a-jwt"} {
		p := newProtected(t)
		p.assertUnauthorized(t, p.call(header))
	}
}

// AUTH-07: token issued more than 24h before the middleware clock.
func TestMiddlewareRejectsExpiredToken(t *testing.T) {
	p := newProtected(t)
	old := token.NewIssuer(jwtSecret, func() time.Time { return now.Add(-25 * time.Hour) })
	tok, _ := old.Issue(p.user.ID)
	p.assertUnauthorized(t, p.call("Bearer "+tok))
}

// AUTH-07: token signed with another secret.
func TestMiddlewareRejectsTamperedToken(t *testing.T) {
	p := newProtected(t)
	other := token.NewIssuer([]byte("another-secret-another-secret-123"), clock)
	tok, _ := other.Issue(p.user.ID)
	p.assertUnauthorized(t, p.call("Bearer "+tok))
}

// AUTH-07 edge: valid token whose user no longer exists.
func TestMiddlewareRejectsTokenForDeletedUser(t *testing.T) {
	p := newProtected(t)
	tok, _ := p.issuer.Issue(uuid.New())
	p.assertUnauthorized(t, p.call("Bearer "+tok))
}

// AUTH-07: unsigned token with alg none.
func TestMiddlewareRejectsNoneAlgToken(t *testing.T) {
	p := newProtected(t)
	tok, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject:   p.user.ID.String(),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none token: %v", err)
	}
	p.assertUnauthorized(t, p.call("Bearer "+tok))
}

// AUTH-07: valid token reaches the handler with the token's user id.
func TestMiddlewarePassesValidTokenWithUserID(t *testing.T) {
	p := newProtected(t)
	tok, _ := p.issuer.Issue(p.user.ID)

	rec := p.call("Bearer " + tok)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !*p.reached {
		t.Fatal("handler was not reached")
	}
	if *p.userID != p.user.ID {
		t.Fatalf("user id in context = %s, want %s", *p.userID, p.user.ID)
	}
}

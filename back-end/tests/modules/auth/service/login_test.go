package service_test

import (
	"context"
	"testing"

	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/tests/modules/auth/fakes"
)

// countingHasher wraps the fake hasher and counts Compare calls.
type countingHasher struct {
	fakes.Hasher
	compares int
}

func (h *countingHasher) Compare(hash, password string) bool {
	h.compares++
	return h.Hasher.Compare(hash, password)
}

func newLoginService(t *testing.T) (*service.AuthService, *countingHasher) {
	t.Helper()
	hasher := &countingHasher{}
	svc, err := service.NewAuthService(fakes.NewUserRepository(), hasher, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	if _, err := svc.Register(context.Background(), valid()); err != nil {
		t.Fatalf("register: %v", err)
	}
	return svc, hasher
}

// AUTH-04
func TestLoginReturnsTokenForTheUser(t *testing.T) {
	repo := fakes.NewUserRepository()
	svc, err := service.NewAuthService(repo, fakes.Hasher{}, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	user, err := svc.Register(context.Background(), valid())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	tok, err := svc.Login(context.Background(), "alice@example.com", "s3cretpw")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	id, err := token.NewVerifier(jwtSecret, clock).Verify(tok)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if id != user.ID {
		t.Fatalf("token subject = %s, want %s", id, user.ID)
	}
}

// AUTH-04: lookup uses the normalized email.
func TestLoginNormalizesEmail(t *testing.T) {
	svc, _ := newLoginService(t)

	if _, err := svc.Login(context.Background(), "  Alice@Example.COM ", "s3cretpw"); err != nil {
		t.Fatalf("login with unnormalized email: %v", err)
	}
}

// AUTH-05
func TestLoginFailuresReturnIdenticalError(t *testing.T) {
	svc, _ := newLoginService(t)

	_, wrongPassword := svc.Login(context.Background(), "alice@example.com", "wrong-password")
	_, unknownEmail := svc.Login(context.Background(), "nobody@example.com", "s3cretpw")

	if wrongPassword != apperr.ErrInvalidCredentials {
		t.Fatalf("wrong password: got %v, want ErrInvalidCredentials", wrongPassword)
	}
	if unknownEmail != apperr.ErrInvalidCredentials {
		t.Fatalf("unknown email: got %v, want ErrInvalidCredentials", unknownEmail)
	}
}

// AUTH-05: a dummy compare keeps the unknown-email path as costly as a wrong password.
func TestLoginComparesDummyHashOnUnknownEmail(t *testing.T) {
	svc, hasher := newLoginService(t)

	_, _ = svc.Login(context.Background(), "nobody@example.com", "s3cretpw")

	if hasher.compares != 1 {
		t.Fatalf("Compare calls on unknown email = %d, want 1", hasher.compares)
	}
}

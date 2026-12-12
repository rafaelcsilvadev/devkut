package token_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/apperr"
)

var (
	secret = []byte("0123456789abcdef0123456789abcdef")
	issued = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
)

func clockAt(t time.Time) func() time.Time { return func() time.Time { return t } }

func issue(t *testing.T, id uuid.UUID) string {
	t.Helper()
	tok, err := token.NewIssuer(secret, clockAt(issued)).Issue(id)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	return tok
}

func verifyAt(tok string, at time.Time, key []byte) (uuid.UUID, error) {
	return token.NewVerifier(key, clockAt(at)).Verify(tok)
}

func assertUnauthorized(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, apperr.ErrUnauthorized) {
		t.Fatalf("want apperr.ErrUnauthorized, got %v", err)
	}
}

func TestRoundTripReturnsUserID(t *testing.T) {
	id := uuid.New()
	got, err := verifyAt(issue(t, id), issued, secret)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if got != id {
		t.Fatalf("user id = %s, want %s", got, id)
	}
}

func TestIssueSetsHS256SubAndExpiry24h(t *testing.T) {
	id := uuid.New()
	var claims jwt.RegisteredClaims
	parsed, _, err := jwt.NewParser().ParseUnverified(issue(t, id), &claims)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.Method.Alg() != "HS256" {
		t.Fatalf("alg = %s, want HS256", parsed.Method.Alg())
	}
	if claims.Subject != id.String() {
		t.Fatalf("sub = %s, want %s", claims.Subject, id)
	}
	if want := issued.Add(24 * time.Hour); !claims.ExpiresAt.Time.Equal(want) {
		t.Fatalf("exp = %s, want %s", claims.ExpiresAt.Time, want)
	}
}

func TestExpiryBoundary(t *testing.T) {
	id := uuid.New()
	tok := issue(t, id)

	if got, err := verifyAt(tok, issued.Add(24*time.Hour-time.Second), secret); err != nil || got != id {
		t.Fatalf("just before 24h: got (%s, %v), want (%s, nil)", got, err, id)
	}
	_, err := verifyAt(tok, issued.Add(24*time.Hour+time.Second), secret)
	assertUnauthorized(t, err)
}

func TestTamperedSignatureRejected(t *testing.T) {
	tok := issue(t, uuid.New())
	sigStart := strings.LastIndex(tok, ".") + 1
	mid := sigStart + (len(tok)-sigStart)/2 // a middle char carries a full 6 bits
	flipped := byte('A')
	if tok[mid] == 'A' {
		flipped = 'B'
	}
	_, err := verifyAt(tok[:mid]+string(flipped)+tok[mid+1:], issued, secret)
	assertUnauthorized(t, err)
}

func TestTamperedPayloadRejected(t *testing.T) {
	a, b := issue(t, uuid.New()), issue(t, uuid.New())
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	_, err := verifyAt(pa[0]+"."+pb[1]+"."+pa[2], issued, secret)
	assertUnauthorized(t, err)
}

func TestWrongAlgRejected(t *testing.T) {
	claims := jwt.RegisteredClaims{
		Subject:   uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(issued.Add(time.Hour)),
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(secret)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	_, err = verifyAt(tok, issued, secret)
	assertUnauthorized(t, err)
}

func TestNoneAlgRejected(t *testing.T) {
	claims := jwt.RegisteredClaims{
		Subject:   uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(issued.Add(time.Hour)),
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	_, err = verifyAt(tok, issued, secret)
	assertUnauthorized(t, err)
}

func TestWrongSecretRejected(t *testing.T) {
	_, err := verifyAt(issue(t, uuid.New()), issued, []byte("another-secret-another-secret-123"))
	assertUnauthorized(t, err)
}

func TestMalformedTokenRejected(t *testing.T) {
	_, err := verifyAt("not-a-jwt", issued, secret)
	assertUnauthorized(t, err)
}

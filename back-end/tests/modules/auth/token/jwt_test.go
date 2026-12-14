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
	claims := validClaims()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(secret)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	_, err = verifyAt(tok, issued, secret)
	assertUnauthorized(t, err)
}

func TestNoneAlgRejected(t *testing.T) {
	claims := validClaims()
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

func validClaims() jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject:   uuid.NewString(),
		Issuer:    "devkurt-api",
		Audience:  jwt.ClaimStrings{"devkurt-web"},
		ExpiresAt: jwt.NewNumericDate(issued.Add(time.Hour)),
	}
}

func signHS256(t *testing.T, claims jwt.RegisteredClaims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return tok
}

// TOK-03 AC 1
func TestIssueSetsIssuerAndAudience(t *testing.T) {
	var claims jwt.RegisteredClaims
	if _, _, err := jwt.NewParser().ParseUnverified(issue(t, uuid.New()), &claims); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Issuer != "devkurt-api" {
		t.Fatalf("iss = %q, want devkurt-api", claims.Issuer)
	}
	if len(claims.Audience) != 1 || claims.Audience[0] != "devkurt-web" {
		t.Fatalf("aud = %v, want [devkurt-web]", claims.Audience)
	}
}

// TOK-04 AC 2 and 3
func TestIssuerAndAudienceMismatchRejected(t *testing.T) {
	cases := map[string]func(*jwt.RegisteredClaims){
		"missing iss":     func(c *jwt.RegisteredClaims) { c.Issuer = "" },
		"different iss":   func(c *jwt.RegisteredClaims) { c.Issuer = "other" },
		"missing aud":     func(c *jwt.RegisteredClaims) { c.Audience = nil },
		"aud without web": func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"other"} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			claims := validClaims()
			mutate(&claims)
			_, err := verifyAt(signHS256(t, claims), issued, secret)
			assertUnauthorized(t, err)
		})
	}
}

// TOK-04 AC 4
func TestAudienceListContainingWebVerifies(t *testing.T) {
	claims := validClaims()
	claims.Audience = jwt.ClaimStrings{"other", "devkurt-web"}
	want := uuid.MustParse(claims.Subject)
	got, err := verifyAt(signHS256(t, claims), issued, secret)
	if err != nil || got != want {
		t.Fatalf("got (%s, %v), want (%s, nil)", got, err, want)
	}
}

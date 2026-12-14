// Package token issues and verifies the HS256 JWTs used for authentication.
package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"devkurt/back-end/src/shared/apperr"
)

const (
	lifetime = 24 * time.Hour
	issuer   = "devkurt-api"
	audience = "devkurt-web"
)

// Issuer signs tokens for a user id.
type Issuer struct {
	secret []byte
	now    func() time.Time
}

// NewIssuer builds an Issuer; now is injectable so tests control the clock.
func NewIssuer(secret []byte, now func() time.Time) *Issuer {
	return &Issuer{secret: secret, now: now}
}

// Issue returns a token whose subject is userID and that expires in 24 hours.
func (i *Issuer) Issue(userID uuid.UUID) (string, error) {
	issuedAt := i.now()
	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    issuer,
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(issuedAt.Add(lifetime)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.secret)
}

// Verifier checks tokens and extracts the user id.
type Verifier struct {
	secret []byte
	now    func() time.Time
}

// NewVerifier builds a Verifier; now is injectable so tests control the clock.
func NewVerifier(secret []byte, now func() time.Time) *Verifier {
	return &Verifier{secret: secret, now: now}
}

// Verify returns the user id of a valid token. Any failure (bad signature,
// algorithm other than HS256, expired, malformed, wrong or missing
// issuer or audience) is apperr.ErrUnauthorized.
func (v *Verifier) Verify(tokenString string) (uuid.UUID, error) {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithTimeFunc(v.now),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
	)
	var claims jwt.RegisteredClaims
	_, err := parser.ParseWithClaims(tokenString, &claims, func(*jwt.Token) (any, error) {
		return v.secret, nil
	})
	if err != nil {
		return uuid.Nil, apperr.ErrUnauthorized
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, apperr.ErrUnauthorized
	}
	return id, nil
}

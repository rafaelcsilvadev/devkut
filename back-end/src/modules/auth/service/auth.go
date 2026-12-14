// Package service holds the business rules of the auth module.
package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/model"
	"devkurt/back-end/src/modules/auth/repository"
	"devkurt/back-end/src/modules/auth/security"
	"devkurt/back-end/src/shared/apperr"
)

const (
	minPasswordLength = 8
	// maxPasswordBytes is bcrypt's input limit; longer passwords are rejected up front.
	maxPasswordBytes = 72
	// maxEmailBytes is the RFC 5321 limit for an address.
	maxEmailBytes = 254
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

// RegisterInput is the raw data a visitor submits to create an account.
type RegisterInput struct {
	Username string
	Email    string
	Password string
}

// TokenIssuer signs the access token of a user.
type TokenIssuer interface {
	Issue(userID uuid.UUID) (string, error)
}

// AuthService registers and authenticates users.
type AuthService struct {
	users     repository.UserRepository
	hasher    security.Hasher
	issuer    TokenIssuer
	now       func() time.Time
	dummyHash string
}

// NewAuthService builds an AuthService; now is injectable so tests control the clock.
// It hashes a throwaway password once, so Login can spend the same compare cost
// when the email is unknown.
func NewAuthService(users repository.UserRepository, hasher security.Hasher, issuer TokenIssuer, now func() time.Time) (*AuthService, error) {
	dummy, err := hasher.Hash("dummy-password")
	if err != nil {
		return nil, fmt.Errorf("hash dummy password: %w", err)
	}
	return &AuthService{users: users, hasher: hasher, issuer: issuer, now: now, dummyHash: dummy}, nil
}

// Register validates and normalizes the input, hashes the password and stores
// the user. Rule violations are apperr.Validation; a taken email or username
// is apperr.ErrAlreadyExists.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (model.User, error) {
	username := strings.TrimSpace(in.Username)
	email := strings.ToLower(strings.TrimSpace(in.Email))

	if !usernamePattern.MatchString(username) {
		return model.User{}, apperr.Validation("username must have 3 to 30 characters: letters, digits or underscore")
	}
	if !validEmail(email) {
		return model.User{}, apperr.Validation("email is not valid")
	}
	if utf8.RuneCountInString(in.Password) < minPasswordLength {
		return model.User{}, apperr.Validation("password must have at least 8 characters")
	}
	if len(in.Password) > maxPasswordBytes {
		return model.User{}, apperr.Validation("password must have at most 72 bytes")
	}

	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return model.User{}, fmt.Errorf("hash password: %w", err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return model.User{}, fmt.Errorf("generate user id: %w", err)
	}

	user := model.User{
		ID:           id,
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		CreatedAt:    s.now(),
	}
	if err := s.users.Create(ctx, user); err != nil {
		return model.User{}, err
	}
	return user, nil
}

// Login checks the credentials and returns a signed token. An unknown email and
// a wrong password both return apperr.ErrInvalidCredentials, and the unknown
// email path still runs a hash compare so response time does not reveal it.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, apperr.ErrUserNotFound) {
		s.hasher.Compare(s.dummyHash, password)
		return "", apperr.ErrInvalidCredentials
	}
	if err != nil {
		return "", fmt.Errorf("get user by email: %w", err)
	}
	if !s.hasher.Compare(user.PasswordHash, password) {
		return "", apperr.ErrInvalidCredentials
	}
	tok, err := s.issuer.Issue(user.ID)
	if err != nil {
		return "", fmt.Errorf("issue token: %w", err)
	}
	return tok, nil
}

// validEmail accepts only a bare address of at most maxEmailBytes whose domain
// has a dot: net/mail must parse it back to itself, which rejects display-name
// forms such as "Name <a@b.co>".
func validEmail(email string) bool {
	if len(email) > maxEmailBytes {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	return strings.Contains(email[strings.LastIndex(email, "@")+1:], ".")
}

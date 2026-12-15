// Package auth holds the register, login and logout pages.
package auth

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxEmailLength   = 254
	minPasswordRunes = 8
	maxPasswordBytes = 72
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

// RegisterInput is the raw register form.
type RegisterInput struct {
	Username string
	Email    string
	Password string
}

// LoginInput is the raw login form.
type LoginInput struct {
	Email    string
	Password string
}

// FieldErrors maps a form field name to the catalog key of its error.
type FieldErrors map[string]string

// ValidateRegister checks the register form without calling the API.
func ValidateRegister(in RegisterInput) FieldErrors {
	errs := FieldErrors{}
	if !usernamePattern.MatchString(strings.TrimSpace(in.Username)) {
		errs["username"] = "auth.error.username_invalid"
	}
	if !validEmail(strings.TrimSpace(in.Email)) {
		errs["email"] = "auth.error.email_invalid"
	}
	if utf8.RuneCountInString(in.Password) < minPasswordRunes || len(in.Password) > maxPasswordBytes {
		errs["password"] = "auth.error.password_length"
	}
	return errs
}

// ValidateLogin checks that the login form has an e-mail and a password.
func ValidateLogin(in LoginInput) FieldErrors {
	errs := FieldErrors{}
	if strings.TrimSpace(in.Email) == "" {
		errs["email"] = "auth.error.email_required"
	}
	if in.Password == "" {
		errs["password"] = "auth.error.password_required"
	}
	return errs
}

func validEmail(email string) bool {
	if utf8.RuneCountInString(email) > maxEmailLength {
		return false
	}
	local, domain, found := strings.Cut(email, "@")
	return found && local != "" && strings.Contains(domain, ".")
}

// RegisterVM is what the register page renders. It has no password field, so
// a re-render can never echo the password back.
type RegisterVM struct {
	Username string
	Email    string
	Errors   FieldErrors
	// AlertKey is the catalog key of the form-level alert; empty shows none.
	AlertKey string
	// AlertSeconds fills the %d of a rate-limit alert.
	AlertSeconds int
}

// LoginVM is what the login page renders. Like RegisterVM it has no password
// field, so a re-render can never echo the password back.
type LoginVM struct {
	Email  string
	Errors FieldErrors
	// AlertKey is the catalog key of the form-level alert; empty shows none.
	AlertKey string
	// AlertSeconds fills the %d of a rate-limit alert.
	AlertSeconds int
	// Registered shows the "account created" toast after a successful register.
	Registered bool
}

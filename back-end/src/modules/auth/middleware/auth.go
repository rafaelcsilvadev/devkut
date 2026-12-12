// Package middleware holds the HTTP middleware of the auth module.
package middleware

import (
	"errors"
	"net/http"
	"strings"

	"devkurt/back-end/src/modules/auth/repository"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/src/shared/httpx"
)

const bearerPrefix = "Bearer "

// Auth requires a valid bearer token for an existing user and stores the user
// id in the request context (httpx.UserID). Every authentication failure,
// including a token for a deleted user, is 401 unauthorized.
func Auth(verifier *token.Verifier, users repository.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, bearerPrefix) {
				httpx.WriteError(w, apperr.ErrUnauthorized)
				return
			}
			id, err := verifier.Verify(strings.TrimPrefix(header, bearerPrefix))
			if err != nil {
				httpx.WriteError(w, apperr.ErrUnauthorized)
				return
			}
			if _, err := users.GetByID(r.Context(), id); err != nil {
				if errors.Is(err, apperr.ErrUserNotFound) {
					err = apperr.ErrUnauthorized
				}
				httpx.WriteError(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(httpx.WithUserID(r.Context(), id)))
		})
	}
}

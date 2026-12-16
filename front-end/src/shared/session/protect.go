package session

import (
	"context"
	"net/http"
)

const loginPath = "/login"

type tokenKey struct{}

// Redirect sends the browser to "to": 303 for a normal request, or 200 with
// HX-Redirect when the request comes from htmx, so htmx does a full
// navigation instead of swapping the login page into a fragment.
func Redirect(w http.ResponseWriter, r *http.Request, to string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", to)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// Protect runs next only for requests with a session cookie, passing the
// token through the request context. Anonymous requests go to /login. It
// does not call the API: a stale token is caught by the first API call.
func (m *Manager) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := m.Token(r)
		if !ok {
			Redirect(w, r, loginPath)
			return
		}
		ctx := context.WithValue(r.Context(), tokenKey{}, token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// TokenFrom returns the session token set by Protect, or "" when absent.
func TokenFrom(ctx context.Context) string {
	token, _ := ctx.Value(tokenKey{}).(string)
	return token
}

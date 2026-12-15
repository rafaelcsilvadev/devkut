// Package session owns the web session cookie. Only this package reads or
// writes it, so modules never depend on cookie details.
package session

import "net/http"

const (
	cookieName = "session"
	maxAge     = 24 * 60 * 60 // matches the 24 h API token lifetime
)

// Config holds the cookie settings that vary by environment.
type Config struct {
	// Secure adds the Secure attribute; off by default so plain
	// http://localhost works.
	Secure bool
}

// Manager reads and writes the session cookie.
type Manager struct {
	cfg Config
}

// New returns a Manager for cfg.
func New(cfg Config) *Manager {
	return &Manager{cfg: cfg}
}

// Set stores token in the session cookie.
func (m *Manager) Set(w http.ResponseWriter, token string) {
	http.SetCookie(w, m.cookie(token, maxAge))
}

// Clear expires the session cookie.
func (m *Manager) Clear(w http.ResponseWriter) {
	// http.Cookie writes Max-Age=0 only for MaxAge < 0.
	http.SetCookie(w, m.cookie("", -1))
}

// Token returns the session token, or ("", false) when the cookie is absent
// or empty.
func (m *Manager) Token(r *http.Request) (string, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	return c.Value, true
}

func (m *Manager) cookie(value string, age int) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   age,
		HttpOnly: true,
		Secure:   m.cfg.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

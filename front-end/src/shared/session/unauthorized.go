package session

import "net/http"

// Unauthorized ends the session after the API answered 401: it expires the
// cookie and sends the browser to /login.
func (m *Manager) Unauthorized(w http.ResponseWriter, r *http.Request) {
	m.Clear(w)
	Redirect(w, r, loginPath)
}

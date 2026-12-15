package auth

import (
	"net/http"

	"devkurt/front-end/src/shared/session"
)

// logout clears the session cookie and sends the visitor to the login page.
// It never calls the API: the token is only dropped from the browser.
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.session.Clear(w)
	session.Redirect(w, r, "/login")
}

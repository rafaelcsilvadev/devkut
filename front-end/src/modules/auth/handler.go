package auth

import (
	"errors"
	"net/http"
	"strings"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/src/shared/httpx"
	"devkurt/front-end/src/shared/session"
)

// maxFormBytes caps a POST body before it is parsed.
const maxFormBytes = 64 << 10

// Handler serves the auth pages. It validates forms, calls the Model and
// answers with a page or a redirect.
type Handler struct {
	model   *Model
	session *session.Manager
}

// NewHandler returns a Handler that calls m and reads the session from s.
func NewHandler(m *Model, s *session.Manager) *Handler {
	return &Handler{model: m, session: s}
}

// Routes returns the handlers keyed by ServeMux pattern.
func (h *Handler) Routes() map[string]http.Handler {
	return map[string]http.Handler{
		"GET /register":  http.HandlerFunc(h.registerPage),
		"POST /register": http.HandlerFunc(h.register),
		"GET /login":     http.HandlerFunc(h.loginPage),
		"POST /login":    http.HandlerFunc(h.login),
		"POST /logout":   http.HandlerFunc(h.logout),
	}
}

// readForm parses the POST body under the size cap. It answers the 413 page
// and returns false when the body is too large. A body that is not a form
// parses as an empty one, so validation reports the empty fields.
func (h *Handler) readForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	err := r.ParseForm()
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		errorpage.Write(w, r, http.StatusRequestEntityTooLarge)
		return false
	}
	return true
}

// redirectIfSignedIn sends a visitor with a session cookie home and reports
// whether it did.
func (h *Handler) redirectIfSignedIn(w http.ResponseWriter, r *http.Request) bool {
	if _, ok := h.session.Token(r); !ok {
		return false
	}
	session.Redirect(w, r, "/")
	return true
}

func (h *Handler) registerPage(w http.ResponseWriter, r *http.Request) {
	if h.redirectIfSignedIn(w, r) {
		return
	}
	httpx.Render(w, r, http.StatusOK, RegisterPage(RegisterVM{}))
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if !h.readForm(w, r) {
		return
	}
	in := RegisterInput{
		Username: strings.TrimSpace(r.PostFormValue("username")),
		Email:    strings.TrimSpace(r.PostFormValue("email")),
		Password: r.PostFormValue("password"),
	}
	vm := RegisterVM{Username: in.Username, Email: in.Email}

	if errs := ValidateRegister(in); len(errs) > 0 {
		vm.Errors = errs
		httpx.Render(w, r, http.StatusUnprocessableEntity, RegisterPage(vm))
		return
	}

	ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
	if err := h.model.Register(ctx, in); err != nil {
		alert, handled := AlertForError(err)
		if !handled {
			errorpage.Fail(w, r, err)
			return
		}
		vm.AlertKey = alert.Key
		vm.AlertSeconds = alert.RetryAfter
		httpx.Render(w, r, alert.Status, RegisterPage(vm))
		return
	}
	session.Redirect(w, r, "/login?registered=1")
}

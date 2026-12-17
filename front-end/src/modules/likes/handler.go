package likes

import (
	"context"
	"net/http"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/session"
)

// Handler serves the like and unlike actions. It calls the Model and answers
// 204 for htmx, or a redirect back to the post when the form is posted plain.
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
		"POST /posts/{id}/like":   h.action((*Model).Like),
		"POST /posts/{id}/unlike": h.action((*Model).Unlike),
	}
}

// action builds the handler of one call. Every answer is no-store.
func (h *Handler) action(call func(*Model, context.Context, string, string) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id := r.PathValue("id")
		ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
		if err := call(h.model, ctx, session.TokenFrom(r.Context()), id); err != nil {
			return
		}
		if r.Header.Get("HX-Request") == "true" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Redirect(w, r, "/#post-"+id, http.StatusSeeOther)
	})
}

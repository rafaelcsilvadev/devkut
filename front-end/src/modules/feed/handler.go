package feed

import (
	"net/http"
	"time"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/src/shared/httpx"
	"devkurt/front-end/src/shared/session"
)

// Handler serves the feed. It reads the cursor, calls the Model and answers
// with a page.
type Handler struct {
	model   *Model
	session *session.Manager
}

// NewHandler returns a Handler that calls m and reads the session from s.
func NewHandler(m *Model, s *session.Manager) *Handler {
	return &Handler{model: m, session: s}
}

// Routes returns the handlers keyed by ServeMux pattern. The pattern is the
// exact root: a bare "GET /" would swallow every unknown path.
func (h *Handler) Routes() map[string]http.Handler {
	return map[string]http.Handler{
		"GET /{$}": http.HandlerFunc(h.feed),
	}
}

func (h *Handler) feed(w http.ResponseWriter, r *http.Request) {
	ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
	page, err := h.model.GetFeed(ctx, session.TokenFrom(r.Context()), r.URL.Query().Get("cursor"))
	if err != nil {
		errorpage.Fail(w, r, err)
		return
	}
	httpx.Render(w, r, http.StatusOK, FeedPage(NewViewModel(page, time.Now())))
}

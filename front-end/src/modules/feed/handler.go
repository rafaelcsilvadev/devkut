package feed

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/src/shared/httpx"
	"devkurt/front-end/src/shared/session"
)

const codeInvalidCursor = "invalid_cursor"

// Handler serves the feed. It reads the cursor, calls the Model and answers
// with a page, or with a fragment when htmx loads more.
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
		"GET /{$}":    http.HandlerFunc(h.feed),
		"POST /posts": http.HandlerFunc(h.create),
	}
}

func (h *Handler) feed(w http.ResponseWriter, r *http.Request) {
	ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
	page, err := h.model.GetFeed(ctx, session.TokenFrom(r.Context()), r.URL.Query().Get("cursor"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	vm := NewViewModel(page, time.Now())
	if isLoadMore(r) {
		httpx.Render(w, r, http.StatusOK, Fragment(vm))
		return
	}
	httpx.Render(w, r, http.StatusOK, FeedPage(vm))
}

// fail answers a Model error: an expired session goes to /login, a rejected
// cursor goes back to the first page, anything else is "unavailable": the 503
// page, or a retry alert when htmx was loading more.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *apiclient.APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.Status == http.StatusUnauthorized:
			h.session.Unauthorized(w, r)
			return
		case apiErr.Status == http.StatusBadRequest && apiErr.Code == codeInvalidCursor:
			session.Redirect(w, r, "/")
			return
		}
	}
	slog.ErrorContext(r.Context(), "feed request failed", "error", err, "path", r.URL.Path)
	if isLoadMore(r) {
		href := "/?cursor=" + url.QueryEscape(r.URL.Query().Get("cursor"))
		httpx.Render(w, r, http.StatusOK, LoadMoreFailed(href))
		return
	}
	errorpage.Write(w, r, http.StatusServiceUnavailable)
}

// isLoadMore reports whether r is htmx asking for the next page: the exact
// header value "true" and a non-empty cursor. The first page is never a
// fragment.
func isLoadMore(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true" && r.URL.Query().Get("cursor") != ""
}

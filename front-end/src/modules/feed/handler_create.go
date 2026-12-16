package feed

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/src/shared/httpx"
	"devkurt/front-end/src/shared/session"
)

// maxFormBytes caps a POST body before it is parsed.
const maxFormBytes = 64 << 10

// create publishes the posted text. htmx gets the new post card, a plain form
// post goes back to the feed.
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	if !readForm(w, r) {
		return
	}
	typed := r.PostFormValue("text")
	text, errKey := ValidatePost(typed)
	if errKey != "" {
		h.invalid(w, r, typed, errKey)
		return
	}

	ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
	post, err := h.model.CreatePost(ctx, session.TokenFrom(r.Context()), text)
	if err != nil {
		h.createFailed(w, r, typed, err)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		httpx.Render(w, r, http.StatusOK, CreatedFragment(newPostVM(post, time.Now())))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// createFailed answers a failed create call. A 401 ends the session. Any other
// failure is "unavailable": htmx gets the composer back with the typed text and
// a generic alert, a plain form gets the 503 page. The API message is never shown.
func (h *Handler) createFailed(w http.ResponseWriter, r *http.Request, typed string, err error) {
	var apiErr *apiclient.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized {
		h.session.Unauthorized(w, r)
		return
	}
	slog.ErrorContext(r.Context(), "create post failed", "error", err, "path", r.URL.Path)
	w.Header().Set("Cache-Control", "no-store")
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Retarget", "#composer")
		w.Header().Set("HX-Reswap", "outerHTML")
		httpx.Render(w, r, http.StatusOK, Composer(NewComposerVM(typed, "", "post.alert.failed")))
		return
	}
	errorpage.Write(w, r, http.StatusServiceUnavailable)
}

// invalid answers a text that failed validation without calling the create
// endpoint. htmx gets the composer swapped in place; a plain form gets the 422
// feed page with the composer showing the error and the typed text.
func (h *Handler) invalid(w http.ResponseWriter, r *http.Request, typed, errKey string) {
	w.Header().Set("Cache-Control", "no-store")
	composer := NewComposerVM(typed, errKey, "")
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Retarget", "#composer")
		w.Header().Set("HX-Reswap", "outerHTML")
		httpx.Render(w, r, http.StatusOK, Composer(composer))
		return
	}
	ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
	page, err := h.model.GetFeed(ctx, session.TokenFrom(r.Context()), "")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	vm := NewViewModel(page, time.Now())
	vm.Composer = composer
	httpx.Render(w, r, http.StatusUnprocessableEntity, FeedPage(vm))
}

// readForm parses the POST body under the size cap. It answers the 413 page
// and returns false when the body is too large. A body that is not a form
// parses as an empty one.
func readForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	err := r.ParseForm()
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		w.Header().Set("Cache-Control", "no-store")
		errorpage.Write(w, r, http.StatusRequestEntityTooLarge)
		return false
	}
	return true
}

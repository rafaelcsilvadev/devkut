package feed

import (
	"errors"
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
	text, _ := ValidatePost(r.PostFormValue("text"))

	ctx := apiclient.WithClientIP(r.Context(), apiclient.ClientIP(r))
	post, err := h.model.CreatePost(ctx, session.TokenFrom(r.Context()), text)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		httpx.Render(w, r, http.StatusOK, CreatedFragment(newPostVM(post, time.Now())))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/", http.StatusSeeOther)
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

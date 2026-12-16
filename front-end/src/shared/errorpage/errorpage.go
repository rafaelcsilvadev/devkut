// Package errorpage renders the localized 404, 413, 500 and 503 pages.
package errorpage

import (
	"errors"
	"log/slog"
	"net/http"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/httpx"
)

// ViewModel is what the error page needs: the status and two catalog keys.
type ViewModel struct {
	Status     int
	TitleKey   string
	MessageKey string
}

var viewModels = map[int]ViewModel{
	http.StatusNotFound:              {http.StatusNotFound, "error.404.title", "error.404.message"},
	http.StatusRequestEntityTooLarge: {http.StatusRequestEntityTooLarge, "error.413.title", "error.413.message"},
	http.StatusInternalServerError:   {http.StatusInternalServerError, "error.500.title", "error.500.message"},
	http.StatusServiceUnavailable:    {http.StatusServiceUnavailable, "error.503.title", "error.503.message"},
}

// Write answers with the error page for status. Any status other than 404,
// 413, 500 and 503 renders as 500.
func Write(w http.ResponseWriter, r *http.Request, status int) {
	vm, ok := viewModels[status]
	if !ok {
		vm = viewModels[http.StatusInternalServerError]
	}
	httpx.Render(w, r, vm.Status, page(vm))
}

// Fail answers for a handler error: ErrUnavailable becomes 503, anything else
// becomes 500 and is logged. The error text never reaches the body.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, apiclient.ErrUnavailable) {
		Write(w, r, http.StatusServiceUnavailable)
		return
	}
	slog.ErrorContext(r.Context(), "request failed", "error", err, "path", r.URL.Path)
	Write(w, r, http.StatusInternalServerError)
}

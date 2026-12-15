// Package app wires the web: routes, middleware chain and server.
package app

import (
	"log/slog"
	"net/http"

	frontend "devkurt/front-end"
	"devkurt/front-end/src/modules/ops"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/src/shared/httpx"
)

// Deps holds what the router needs to build the HTTP surface.
type Deps struct {
	Logger *slog.Logger
	// Routes are the handlers keyed by ServeMux pattern ("GET /healthz").
	Routes map[string]http.Handler
}

// Routes returns the module handlers keyed by ServeMux pattern. NewRouter
// uses it, and tests can add routes before building the router.
func Routes(o *ops.Handler) map[string]http.Handler {
	return map[string]http.Handler{
		"GET /healthz": http.HandlerFunc(o.Health),
	}
}

// NewRouter registers Deps.Routes, GET /static/ and a catch-all that answers
// the 404 page, wrapped in RequestID → Logger → Recover → SecurityHeaders.
func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()
	for pattern, h := range d.Routes {
		mux.Handle(pattern, h)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", frontend.Static()))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		errorpage.Write(w, r, http.StatusNotFound)
	})

	onPanic := func(w http.ResponseWriter, r *http.Request) {
		errorpage.Write(w, r, http.StatusInternalServerError)
	}

	var h http.Handler = mux
	h = httpx.SecurityHeaders(h)
	h = httpx.Recover(d.Logger, onPanic)(h)
	h = httpx.Logger(d.Logger)(h)
	return httpx.RequestID(h)
}

// Package ops exposes the operational endpoints of the web.
package ops

import (
	"net/http"
)

// Handler serves the liveness endpoint.
type Handler struct{}

// NewHandler builds a Handler. It takes no dependencies: health must not
// depend on the API.
func NewHandler() *Handler {
	return &Handler{}
}

// Health answers 200 {"status":"ok"}. It is a liveness check only and does
// not call the API.
func (*Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

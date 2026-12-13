// Package controller exposes the ops module over HTTP.
package controller

import (
	"net/http"

	"devkurt/back-end/src/shared/httpx"
)

// HealthController serves the liveness endpoint.
type HealthController struct{}

// NewHealthController builds a HealthController.
func NewHealthController() *HealthController {
	return &HealthController{}
}

// Health answers 200 {"status":"ok"}. It is a liveness check only and does
// not touch the database.
func (*HealthController) Health(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

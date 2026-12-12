package app

import (
	"net/http"

	"devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/middleware"
	"devkurt/back-end/src/modules/auth/repository"
	"devkurt/back-end/src/modules/auth/token"
)

// publicRoutes is the allowlist of routes served without a token. Every other
// request, including unknown paths, goes through the auth middleware.
var publicRoutes = map[string]bool{
	"POST /auth/register": true,
	"POST /auth/login":    true,
	"GET /healthz":        true,
}

// Deps holds what the router needs to build the HTTP surface.
type Deps struct {
	Auth     *controller.AuthController
	Verifier *token.Verifier
	Users    repository.UserRepository
	// Routes are extra handlers keyed by ServeMux pattern ("GET /posts").
	// They are protected unless the pattern is on the public allowlist.
	Routes map[string]http.Handler
}

// NewRouter registers the auth routes and Deps.Routes, and denies by default:
// only the public allowlist is served without a valid bearer token.
func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", d.Auth.Register)
	mux.HandleFunc("POST /auth/login", d.Auth.Login)
	for pattern, h := range d.Routes {
		mux.Handle(pattern, h)
	}

	protected := middleware.Auth(d.Verifier, d.Users)(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if publicRoutes[r.Method+" "+r.URL.Path] {
			mux.ServeHTTP(w, r)
			return
		}
		protected.ServeHTTP(w, r)
	})
}

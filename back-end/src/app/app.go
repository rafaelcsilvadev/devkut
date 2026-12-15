// Package app wires the API together and runs it.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/repository/postgres"
	"devkurt/back-end/src/modules/auth/security"
	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	likecontroller "devkurt/back-end/src/modules/likes/controller"
	likepostgres "devkurt/back-end/src/modules/likes/repository/postgres"
	likeservice "devkurt/back-end/src/modules/likes/service"
	opscontroller "devkurt/back-end/src/modules/ops/controller"
	postcontroller "devkurt/back-end/src/modules/posts/controller"
	postpostgres "devkurt/back-end/src/modules/posts/repository/postgres"
	postservice "devkurt/back-end/src/modules/posts/service"
	"devkurt/back-end/src/shared/config"
	"devkurt/back-end/src/shared/db"
	"devkurt/back-end/src/shared/httpx"
	"devkurt/back-end/src/shared/migrations"
	"devkurt/back-end/src/shared/ratelimit"
)

const (
	shutdownTimeout = 10 * time.Second
	loginLimit      = 10 // per email and client IP, per minute
	loginIPLimit    = 30 // per client IP across all emails, per minute
	registerLimit   = 5  // per client IP, per minute
)

// APIRoutes returns the ServeMux handlers served besides the auth routes,
// keyed by pattern. Run uses it, and tests read its keys to compare the router
// with openapi.yaml; handlers are method values, so nil controllers are safe
// as long as nothing is served.
func APIRoutes(health *opscontroller.HealthController, posts *postcontroller.PostController, likes *likecontroller.LikeController) map[string]http.Handler {
	return map[string]http.Handler{
		"GET /healthz": http.HandlerFunc(health.Health),

		"POST /posts": http.HandlerFunc(posts.Create),
		"GET /feed":   http.HandlerFunc(posts.Feed),

		"PUT /posts/{id}/like":    http.HandlerFunc(likes.Like),
		"DELETE /posts/{id}/like": http.HandlerFunc(likes.Unlike),
	}
}

// Run connects to the database, applies migrations, serves HTTP on cfg.Port
// and shuts down gracefully when ctx is cancelled. It returns nil after a
// clean shutdown.
func Run(ctx context.Context, cfg config.Config) error {
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	if err := db.Migrate(cfg.DatabaseURL, migrations.FS, "."); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	secret := []byte(cfg.JWTSecret)
	users := postgres.NewUserRepository(pool)
	authSvc, err := service.NewAuthService(users, security.NewBcryptHasher(bcrypt.DefaultCost), token.NewIssuer(secret, time.Now), time.Now)
	if err != nil {
		return fmt.Errorf("auth service: %w", err)
	}
	posts := postcontroller.NewPostController(postservice.NewPostService(postpostgres.NewPostRepository(pool), time.Now))
	likes := likecontroller.NewLikeController(likeservice.NewLikeService(likepostgres.NewLikeRepository(pool)))
	health := opscontroller.NewHealthController()
	router := NewRouter(Deps{
		Auth: controller.NewAuthController(authSvc, controller.WithRateLimits(controller.RateLimits{
			LoginIP:  ratelimit.New(loginIPLimit, time.Minute, time.Now),
			Login:    ratelimit.New(loginLimit, time.Minute, time.Now),
			Register: ratelimit.New(registerLimit, time.Minute, time.Now),
			ClientIP: func(r *http.Request) string { return httpx.ClientIP(r, cfg.TrustForwardedFor) },
		})),
		Verifier: token.NewVerifier(secret, time.Now),
		Users:    users,
		Routes:   APIRoutes(health, posts, likes),
	})

	// RequestID is outermost so every log line and response carries the id;
	// Logging wraps the rest so requests rejected by auth are logged too.
	handler := httpx.RequestID()(
		httpx.Logging(slog.Default())(
			httpx.SecurityHeaders()(
				httpx.CORS()(
					httpx.MaxBody(httpx.MaxBodyBytes)(router)))))

	srv := NewServer(net.JoinHostPort("", cfg.Port), handler, DefaultTimeouts)

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	slog.Info("server listening", "port", cfg.Port)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/src/modules/ops"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/config"
	"devkurt/front-end/src/shared/session"
)

// shutdownTimeout is how long in-flight requests get to finish after the
// context is cancelled.
const shutdownTimeout = 10 * time.Second

// Timeouts bounds how long the server waits on a client.
type Timeouts struct {
	ReadHeader time.Duration
	Read       time.Duration
	Write      time.Duration
	Idle       time.Duration
}

// DefaultTimeouts are the limits the web runs with.
var DefaultTimeouts = Timeouts{
	ReadHeader: 5 * time.Second,
	Read:       10 * time.Second,
	Write:      15 * time.Second,
	Idle:       60 * time.Second,
}

// Option customises Run.
type Option func(*runOptions)

type runOptions struct {
	routes map[string]http.Handler
}

// WithRoutes adds handlers, keyed by ServeMux pattern, to the routes Run serves.
func WithRoutes(routes map[string]http.Handler) Option {
	return func(o *runOptions) {
		for pattern, h := range routes {
			o.routes[pattern] = h
		}
	}
}

// NewAuthClient builds the API client the auth module uses: cfg.APIURL with
// apiclient.DefaultTimeout. Run builds its client only here, so the timeout
// budget is the one tests pin.
//
// SPEC_DEVIATION: the design names this newAuthClient; it is exported because
// tests live in tests/, outside this package.
// Reason: the project keeps tests apart from production code.
func NewAuthClient(cfg config.Config) *apiclient.Client {
	return apiclient.New(cfg.APIURL.String(), apiclient.DefaultTimeout)
}

// NewFeedClient builds the API client the feed module uses: cfg.APIURL with
// apiclient.DefaultTimeout. Run builds the feed client only here, so the
// timeout budget is the one tests pin.
func NewFeedClient(cfg config.Config) *apiclient.Client {
	return apiclient.New(cfg.APIURL.String(), apiclient.DefaultTimeout)
}

// Run serves the web on cfg.Port until ctx is cancelled, then shuts down
// within shutdownTimeout. It returns nil after a clean shutdown.
func Run(ctx context.Context, cfg config.Config, opts ...Option) error {
	o := runOptions{routes: Routes(ops.NewHandler())}
	sessions := session.New(session.Config{Secure: cfg.CookieSecure})
	authHandler := auth.NewHandler(auth.NewModel(NewAuthClient(cfg)), sessions)
	for pattern, h := range authHandler.Routes() {
		o.routes[pattern] = h
	}
	feedHandler := feed.NewHandler(feed.NewModel(NewFeedClient(cfg)), sessions)
	for pattern, h := range feedHandler.Routes() {
		o.routes[pattern] = sessions.Protect(h)
	}
	likesHandler := likes.NewHandler(likes.NewModel(NewFeedClient(cfg)), sessions)
	for pattern, h := range likesHandler.Routes() {
		o.routes[pattern] = sessions.Protect(h)
	}
	for _, opt := range opts {
		opt(&o)
	}

	handler := NewRouter(Deps{Logger: slog.Default(), Routes: o.routes})
	srv := &http.Server{
		Addr:              net.JoinHostPort("", cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: DefaultTimeouts.ReadHeader,
		ReadTimeout:       DefaultTimeouts.Read,
		WriteTimeout:      DefaultTimeouts.Write,
		IdleTimeout:       DefaultTimeouts.Idle,
	}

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

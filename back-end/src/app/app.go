// Package app wires the API together and runs it.
package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"

	"devkurt/back-end/src/shared/config"
	"devkurt/back-end/src/shared/db"
	"devkurt/back-end/src/shared/migrations"
)

const shutdownTimeout = 10 * time.Second

// Run connects to the database, applies migrations, serves HTTP on cfg.Port
// and shuts down gracefully when ctx is cancelled. It returns nil after a
// clean shutdown.
func Run(ctx context.Context, cfg config.Config) error {
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Skip until the first real migration lands: golang-migrate cannot open an empty source.
	if sql, _ := fs.Glob(migrations.FS, "*.sql"); len(sql) > 0 {
		if err := db.Migrate(cfg.DatabaseURL, migrations.FS, "."); err != nil {
			return err
		}
	}

	srv := &http.Server{
		Addr:              net.JoinHostPort("", cfg.Port),
		Handler:           http.NewServeMux(),
		ReadHeaderTimeout: 5 * time.Second,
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

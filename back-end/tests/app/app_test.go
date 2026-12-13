package app_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"devkurt/back-end/src/app"
	"devkurt/back-end/src/shared/config"
	"devkurt/back-end/src/shared/db"
	"devkurt/back-end/tests/testdb"
)

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func TestRunServesAndReturnsNilAfterContextCancel(t *testing.T) {
	port := freePort(t)
	cfg := config.Config{
		DatabaseURL: testdb.URL(t),
		JWTSecret:   "0123456789abcdef0123456789abcdef",
		Port:        port,
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, cfg) }()

	// Any HTTP answer proves the server listens on cfg.Port; no route exists yet.
	addr := "http://127.0.0.1:" + port + "/"
	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get(addr)
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("server did not answer on port %s: %v", port, err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run after cancel = %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return after context cancel")
	}
}

func TestRunReturnsConnectErrorAndDoesNotListenWhenDatabaseUnreachable(t *testing.T) {
	port := freePort(t)
	cfg := config.Config{
		DatabaseURL: "postgres://nobody:nope@127.0.0.1:1/none?sslmode=disable&connect_timeout=2",
		JWTSecret:   "0123456789abcdef0123456789abcdef",
		Port:        port,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := app.Run(ctx, cfg)
	if err == nil {
		t.Fatal("Run returned nil with unreachable database")
	}
	if !strings.HasPrefix(err.Error(), "connect database: ") {
		t.Fatalf("Run error = %q, want prefix %q", err, "connect database: ")
	}
	if conn, derr := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), time.Second); derr == nil {
		conn.Close()
		t.Fatalf("port %s is listening after startup failure", port)
	}
}

func TestRunReturnsMigrationsErrorWhenMigrationFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	baseURL := testdb.URL(t)
	admin, err := db.NewPool(ctx, baseURL)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, "CREATE DATABASE failing_migration"); err != nil {
		t.Fatalf("create database: %v", err)
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	u.Path = "/failing_migration"
	failingURL := u.String()

	// A dirty schema_migrations row makes golang-migrate refuse to apply anything.
	pool, err := db.NewPool(ctx, failingURL)
	if err != nil {
		t.Fatalf("NewPool failing db: %v", err)
	}
	defer pool.Close()
	for _, q := range []string{
		"CREATE TABLE schema_migrations (version bigint NOT NULL PRIMARY KEY, dirty boolean NOT NULL)",
		"INSERT INTO schema_migrations VALUES (1, true)",
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	port := freePort(t)
	err = app.Run(ctx, config.Config{
		DatabaseURL: failingURL,
		JWTSecret:   "0123456789abcdef0123456789abcdef",
		Port:        port,
	})
	if err == nil {
		t.Fatal("Run returned nil with a failing migration")
	}
	if !strings.HasPrefix(err.Error(), "run migrations: ") {
		t.Fatalf("Run error = %q, want prefix %q", err, "run migrations: ")
	}
	if conn, derr := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), time.Second); derr == nil {
		conn.Close()
		t.Fatalf("port %s is listening after startup failure", port)
	}
}

func TestMainExitsWithCodeOneOnInvalidConfig(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "api")
	if out, err := exec.Command("go", "build", "-o", bin, "../../src/cmd/api").CombinedOutput(); err != nil {
		t.Fatalf("build api: %v\n%s", err, out)
	}

	cmd := exec.Command(bin)
	cmd.Env = []string{} // no DATABASE_URL or JWT_SECRET: config.Load must fail
	err := cmd.Run()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("api exit = %v, want exit code 1", err)
	}
}

func TestRunAppliesUsersMigration(t *testing.T) {
	cfg := config.Config{
		DatabaseURL: testdb.URL(t),
		JWTSecret:   "0123456789abcdef0123456789abcdef",
		Port:        freePort(t),
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, cfg) }()
	defer func() {
		cancel()
		<-done
	}()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	deadline := time.Now().Add(15 * time.Second)
	for {
		var exists bool
		if err := pool.QueryRow(ctx, "SELECT to_regclass('public.users') IS NOT NULL").Scan(&exists); err != nil {
			t.Fatalf("query: %v", err)
		}
		if exists {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("table users does not exist after app.Run")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

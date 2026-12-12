package app_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strconv"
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

func TestRunReturnsErrorWhenDatabaseUnreachable(t *testing.T) {
	cfg := config.Config{
		DatabaseURL: "postgres://nobody:nope@127.0.0.1:1/none?sslmode=disable&connect_timeout=2",
		JWTSecret:   "0123456789abcdef0123456789abcdef",
		Port:        freePort(t),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Run(ctx, cfg); err == nil {
		t.Fatal("Run returned nil with unreachable database")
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

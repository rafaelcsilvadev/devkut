package app_test

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"devkurt/back-end/src/app"
	"devkurt/back-end/src/config"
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
	if err := app.Run(context.Background(), cfg); err == nil {
		t.Fatal("Run returned nil with unreachable database")
	}
}

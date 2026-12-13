package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"devkurt/back-end/src/app"
	"devkurt/back-end/src/shared/config"
	"devkurt/back-end/src/shared/db"
	"devkurt/back-end/tests/testdb"
)

// OPS-04: with an unreachable database the binary exits with code 1 and logs
// one structured error line that names the cause.
func TestMainExitsWithCodeOneAndLogsCauseWhenDatabaseUnreachable(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "api")
	if out, err := exec.Command("go", "build", "-o", bin, "../../src/cmd/api").CombinedOutput(); err != nil {
		t.Fatalf("build api: %v\n%s", err, out)
	}

	var stdout bytes.Buffer
	cmd := exec.Command(bin)
	cmd.Env = []string{
		"DATABASE_URL=postgres://nobody:nope@127.0.0.1:1/none?sslmode=disable&connect_timeout=2",
		"JWT_SECRET=0123456789abcdef0123456789abcdef",
		"PORT=" + freePort(t),
	}
	cmd.Stdout = &stdout
	err := cmd.Run()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("api exit = %v, want exit code 1", err)
	}

	var logged map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &logged); err != nil {
		t.Fatalf("stdout is not one JSON log line: %v (%q)", err, stdout.String())
	}
	if logged["level"] != "ERROR" {
		t.Errorf("level = %v, want ERROR", logged["level"])
	}
	if msg, _ := logged["error"].(string); !strings.HasPrefix(msg, "connect database: ") {
		t.Errorf("error = %q, want prefix %q", msg, "connect database: ")
	}
}

// OPS-02: migrations are applied before the first request is served. The
// database is created fresh, so a table that exists the moment the server
// first answers can only come from this start.
func TestRunAppliesMigrationsBeforeServing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	baseURL := testdb.URL(t)
	admin, err := db.NewPool(ctx, baseURL)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, "CREATE DATABASE migrate_before_serve"); err != nil {
		t.Fatalf("create database: %v", err)
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	u.Path = "/migrate_before_serve"
	freshURL := u.String()

	port := freePort(t)
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- app.Run(runCtx, config.Config{
			DatabaseURL: freshURL,
			JWTSecret:   "0123456789abcdef0123456789abcdef",
			Port:        port,
		})
	}()
	defer func() {
		stop()
		<-done
	}()

	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get("http://127.0.0.1:" + port + "/healthz")
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not answer on port %s: %v", port, err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	pool, err := db.NewPool(ctx, freshURL)
	if err != nil {
		t.Fatalf("NewPool fresh db: %v", err)
	}
	defer pool.Close()
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('public.users') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatalf("query: %v", err)
	}
	if !exists {
		t.Fatal("table users does not exist when the server first answered")
	}
}

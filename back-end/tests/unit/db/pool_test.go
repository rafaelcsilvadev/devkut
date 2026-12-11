package db_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"devkurt/back-end/src/platform/db"
	"devkurt/back-end/tests/testdb"
)

func TestNewPoolValidURLReturnsWorkingPool(t *testing.T) {
	ctx := context.Background()
	pool, err := db.NewPool(ctx, testdb.URL(t))
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	var got int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&got); err != nil {
		t.Fatalf("query: %v", err)
	}
	if got != 1 {
		t.Fatalf("SELECT 1 = %d, want 1", got)
	}
}

func TestNewPoolUnreachableURLReturnsErrorWithCause(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, "postgres://u:p@127.0.0.1:1/db?sslmode=disable&connect_timeout=2")
	if err == nil {
		pool.Close()
		t.Fatal("NewPool returned nil error for unreachable database")
	}
	if !strings.Contains(err.Error(), "connect") {
		t.Fatalf("error %q does not contain the cause (want substring %q)", err, "connect")
	}
}

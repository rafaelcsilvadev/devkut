package db_test

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"devkurt/back-end/src/platform/db"
	"devkurt/back-end/tests/testdb"
)

// migrationsURL isolates each test in its own migrations table, so tests that
// share the container do not see each other's version history.
func migrationsURL(t *testing.T, table string) string {
	t.Helper()
	sep := "?"
	if strings.Contains(testdb.URL(t), "?") {
		sep = "&"
	}
	return testdb.URL(t) + sep + "x-migrations-table=" + table
}

func TestMigrateAppliesOnceAndSecondCallIsNoOp(t *testing.T) {
	url := migrationsURL(t, "migrate_once")
	fsys := fstest.MapFS{
		"migrations/000001_create_widgets.up.sql":   {Data: []byte("CREATE TABLE widgets (id int PRIMARY KEY);")},
		"migrations/000001_create_widgets.down.sql": {Data: []byte("DROP TABLE widgets;")},
	}

	if err := db.Migrate(url, fsys, "migrations"); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, testdb.URL(t))
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	var exists bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('public.widgets') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatalf("query: %v", err)
	}
	if !exists {
		t.Fatal("table widgets does not exist after first Migrate")
	}

	// Re-running CREATE TABLE would fail, so nil here proves a no-op.
	if err := db.Migrate(url, fsys, "migrations"); err != nil {
		t.Fatalf("second Migrate = %v, want nil (no change)", err)
	}
}

func TestMigrateBrokenSQLReturnsError(t *testing.T) {
	url := migrationsURL(t, "migrate_broken")
	fsys := fstest.MapFS{
		"migrations/000001_broken.up.sql":   {Data: []byte("CREATE TABEL nope (id int);")},
		"migrations/000001_broken.down.sql": {Data: []byte("SELECT 1;")},
	}

	if err := db.Migrate(url, fsys, "migrations"); err == nil {
		t.Fatal("Migrate returned nil error for broken SQL")
	}
}

package repository_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"devkurt/back-end/src/modules/auth/model"
	"devkurt/back-end/src/modules/auth/repository"
	"devkurt/back-end/src/modules/auth/repository/postgres"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/src/shared/db"
	"devkurt/back-end/src/shared/migrations"
	"devkurt/back-end/tests/testdb"
)

var dbSeq int

// freshDB creates an empty database in the shared container and returns its
// URL, so each test starts from a clean schema.
func freshDB(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	admin, err := db.NewPool(ctx, testdb.URL(t))
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	dbSeq++
	name := fmt.Sprintf("users_test_%d", dbSeq)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	u, err := url.Parse(testdb.URL(t))
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

func newPool(t *testing.T, dbURL string) *pgxpool.Pool {
	t.Helper()
	pool, err := db.NewPool(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func newRepo(t *testing.T) repository.UserRepository {
	t.Helper()
	dbURL := freshDB(t)
	if err := db.Migrate(dbURL, migrations.FS, "."); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return postgres.NewUserRepository(newPool(t, dbURL))
}

func user(username, email string) model.User {
	return model.User{
		ID:           uuid.Must(uuid.NewV7()),
		Username:     username,
		Email:        email,
		PasswordHash: "hash-" + username,
		CreatedAt:    time.Now().UTC().Truncate(time.Microsecond),
	}
}

func assertSame(t *testing.T, got, want model.User) {
	t.Helper()
	if got.ID != want.ID || got.Username != want.Username || got.Email != want.Email ||
		got.PasswordHash != want.PasswordHash || !got.CreatedAt.Equal(want.CreatedAt) {
		t.Fatalf("user = %+v, want %+v", got, want)
	}
}

func TestCreateThenGetByEmailAndByID(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(t)
	want := user("alice", "alice@example.com")

	if err := repo.Create(ctx, want); err != nil {
		t.Fatalf("Create: %v", err)
	}
	byEmail, err := repo.GetByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	assertSame(t, byEmail, want)

	byID, err := repo.GetByID(ctx, want.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	assertSame(t, byID, want)
}

func TestCreateDuplicateEmailReturnsAlreadyExists(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(t)
	if err := repo.Create(ctx, user("alice", "same@example.com")); err != nil {
		t.Fatalf("Create first: %v", err)
	}
	err := repo.Create(ctx, user("bob", "same@example.com"))
	if !errors.Is(err, apperr.ErrAlreadyExists) {
		t.Fatalf("err = %v, want ErrAlreadyExists", err)
	}
}

func TestCreateDuplicateUsernameDifferentCaseReturnsAlreadyExists(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(t)
	if err := repo.Create(ctx, user("Alice", "a@example.com")); err != nil {
		t.Fatalf("Create first: %v", err)
	}
	err := repo.Create(ctx, user("aLICE", "b@example.com"))
	if !errors.Is(err, apperr.ErrAlreadyExists) {
		t.Fatalf("err = %v, want ErrAlreadyExists", err)
	}
}

func TestGetUnknownReturnsUserNotFound(t *testing.T) {
	ctx := context.Background()
	repo := newRepo(t)

	if _, err := repo.GetByID(ctx, uuid.Must(uuid.NewV7())); !errors.Is(err, apperr.ErrUserNotFound) {
		t.Fatalf("GetByID err = %v, want ErrUserNotFound", err)
	}
	if _, err := repo.GetByEmail(ctx, "nobody@example.com"); !errors.Is(err, apperr.ErrUserNotFound) {
		t.Fatalf("GetByEmail err = %v, want ErrUserNotFound", err)
	}
}

// Closes the T1 criterion: the users migration applies up, down and up again.
// Later migrations depend on users, so they are reverted first and reapplied after.
func TestUsersMigrationUpDownUp(t *testing.T) {
	ctx := context.Background()
	dbURL := freshDB(t)
	if err := db.Migrate(dbURL, migrations.FS, "."); err != nil {
		t.Fatalf("up: %v", err)
	}
	pool := newPool(t, dbURL)

	exists := func(table string) bool {
		var ok bool
		if err := pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", "public."+table).Scan(&ok); err != nil {
			t.Fatalf("query: %v", err)
		}
		return ok
	}
	run := func(file string) {
		t.Helper()
		sql, err := fs.ReadFile(migrations.FS, file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	if !exists("users") {
		t.Fatal("users table missing after up")
	}

	run("0002_posts_likes.down.sql")
	run("0001_users.down.sql")
	if exists("users") {
		t.Fatal("users table still present after down")
	}

	run("0001_users.up.sql")
	run("0002_posts_likes.up.sql")
	for _, table := range []string{"users", "posts", "likes"} {
		if !exists(table) {
			t.Fatalf("%s table missing after second up", table)
		}
	}
}

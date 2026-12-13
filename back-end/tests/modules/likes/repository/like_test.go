package repository_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"devkurt/back-end/src/modules/likes/repository"
	"devkurt/back-end/src/modules/likes/repository/postgres"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/src/shared/db"
	"devkurt/back-end/src/shared/migrations"
	"devkurt/back-end/tests/testdb"
)

var dbSeq int

// freshDB creates an empty database in the shared container and returns its URL.
func freshDB(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	admin, err := db.NewPool(ctx, testdb.URL(t))
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	dbSeq++
	name := fmt.Sprintf("likes_test_%d", dbSeq)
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

type env struct {
	repo repository.LikeRepository
	pool *pgxpool.Pool
}

func newEnv(t *testing.T) env {
	t.Helper()
	dbURL := freshDB(t)
	if err := db.Migrate(dbURL, migrations.FS, "."); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool, err := db.NewPool(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(pool.Close)
	return env{repo: postgres.NewLikeRepository(pool), pool: pool}
}

func (e env) user(t *testing.T, username string) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO users (id, username, email, password_hash) VALUES ($1, $2, $3, 'x')`,
		id, username, username+"@example.com"); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return id
}

func (e env) post(t *testing.T, author uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO posts (id, author_id, text) VALUES ($1, $2, 'hello')`, id, author); err != nil {
		t.Fatalf("insert post: %v", err)
	}
	return id
}

func (e env) rows(t *testing.T, postID uuid.UUID) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM likes WHERE post_id = $1`, postID).Scan(&n); err != nil {
		t.Fatalf("count likes: %v", err)
	}
	return n
}

// LIKE-01, LIKE-02: adding twice leaves one row.
func TestAddTwiceLeavesOneRow(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	alice := e.user(t, "alice")
	post := e.post(t, alice)

	for i := 0; i < 2; i++ {
		if err := e.repo.Add(ctx, alice, post); err != nil {
			t.Fatalf("Add #%d: %v", i+1, err)
		}
	}
	if got := e.rows(t, post); got != 1 {
		t.Fatalf("like rows = %d, want 1", got)
	}
}

// LIKE-03: removing an existing like and a missing one both succeed.
func TestRemoveExistingAndMissing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	alice := e.user(t, "alice")
	post := e.post(t, alice)
	if err := e.repo.Add(ctx, alice, post); err != nil {
		t.Fatalf("Add: %v", err)
	}

	if err := e.repo.Remove(ctx, alice, post); err != nil {
		t.Fatalf("Remove existing: %v", err)
	}
	if got := e.rows(t, post); got != 0 {
		t.Fatalf("like rows after remove = %d, want 0", got)
	}
	if err := e.repo.Remove(ctx, alice, post); err != nil {
		t.Fatalf("Remove missing: %v", err)
	}
}

// LIKE-04: an unknown post returns post_not_found.
func TestAddUnknownPostReturnsPostNotFound(t *testing.T) {
	e := newEnv(t)
	alice := e.user(t, "alice")

	err := e.repo.Add(context.Background(), alice, uuid.Must(uuid.NewV7()))
	if !errors.Is(err, apperr.ErrPostNotFound) {
		t.Fatalf("Add unknown post err = %v, want ErrPostNotFound", err)
	}
}

func TestStateUnknownPostReturnsPostNotFound(t *testing.T) {
	e := newEnv(t)
	alice := e.user(t, "alice")

	_, err := e.repo.State(context.Background(), alice, uuid.Must(uuid.NewV7()))
	if !errors.Is(err, apperr.ErrPostNotFound) {
		t.Fatalf("State unknown post err = %v, want ErrPostNotFound", err)
	}
}

// LIKE-01, LIKE-03: State reports the count and the viewer's own like.
func TestStateCountsAndViewer(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	alice, bob := e.user(t, "alice"), e.user(t, "bob")
	post := e.post(t, alice)

	st, err := e.repo.State(ctx, bob, post)
	if err != nil {
		t.Fatalf("State empty: %v", err)
	}
	if st.LikeCount != 0 || st.LikedByMe {
		t.Fatalf("empty state = %+v, want {0 false}", st)
	}

	if err := e.repo.Add(ctx, alice, post); err != nil {
		t.Fatalf("Add alice: %v", err)
	}
	if err := e.repo.Add(ctx, bob, post); err != nil {
		t.Fatalf("Add bob: %v", err)
	}
	st, err = e.repo.State(ctx, bob, post)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if st.LikeCount != 2 || !st.LikedByMe {
		t.Fatalf("state for bob = %+v, want {2 true}", st)
	}

	if err := e.repo.Remove(ctx, bob, post); err != nil {
		t.Fatalf("Remove bob: %v", err)
	}
	st, err = e.repo.State(ctx, bob, post)
	if err != nil {
		t.Fatalf("State after remove: %v", err)
	}
	if st.LikeCount != 1 || st.LikedByMe {
		t.Fatalf("state for bob after remove = %+v, want {1 false}", st)
	}
}

// LIKE-05: 50 distinct users liking the same post in parallel.
func TestConcurrentLikesFromDistinctUsers(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	author := e.user(t, "author")
	post := e.post(t, author)

	const n = 50
	users := make([]uuid.UUID, n)
	for i := range users {
		users[i] = e.user(t, fmt.Sprintf("user%02d", i))
	}
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for _, u := range users {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- e.repo.Add(ctx, u, post)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Add: %v", err)
		}
	}

	st, err := e.repo.State(ctx, author, post)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if st.LikeCount != n {
		t.Fatalf("like_count = %d, want %d", st.LikeCount, n)
	}
}

// LIKE-05: the same user liking 20 times in parallel counts once.
func TestConcurrentLikesFromSameUser(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	alice := e.user(t, "alice")
	post := e.post(t, alice)

	const n = 20
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- e.repo.Add(ctx, alice, post)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Add: %v", err)
		}
	}

	st, err := e.repo.State(ctx, alice, post)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if st.LikeCount != 1 {
		t.Fatalf("like_count = %d, want 1", st.LikeCount)
	}
}

// LIKE-06: the primary key rejects a duplicate (user_id, post_id).
func TestDuplicateInsertFailsOnPrimaryKey(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	alice := e.user(t, "alice")
	post := e.post(t, alice)
	const q = `INSERT INTO likes (user_id, post_id) VALUES ($1, $2)`
	if _, err := e.pool.Exec(ctx, q, alice, post); err != nil {
		t.Fatalf("first insert: %v", err)
	}

	_, err := e.pool.Exec(ctx, q, alice, post)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != "likes_pkey" {
		t.Fatalf("duplicate insert err = %v, want unique violation 23505 on likes_pkey", err)
	}
}

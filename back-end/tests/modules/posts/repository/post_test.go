package repository_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/repository"
	"devkurt/back-end/src/modules/posts/repository/postgres"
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
	name := fmt.Sprintf("posts_test_%d", dbSeq)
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
	repo repository.PostRepository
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
	return env{repo: postgres.NewPostRepository(pool), pool: pool}
}

func (e env) user(t *testing.T, username string) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	_, err := e.pool.Exec(context.Background(),
		`INSERT INTO users (id, username, email, password_hash) VALUES ($1, $2, $3, 'x')`,
		id, username, username+"@example.com")
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return id
}

func (e env) like(t *testing.T, userID, postID uuid.UUID) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO likes (user_id, post_id) VALUES ($1, $2)`, userID, postID); err != nil {
		t.Fatalf("insert like: %v", err)
	}
}

func (e env) post(t *testing.T, author uuid.UUID, text string, at time.Time) model.Post {
	t.Helper()
	p := model.Post{ID: uuid.Must(uuid.NewV7()), AuthorID: author, Text: text, CreatedAt: at}
	if err := e.repo.Create(context.Background(), p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	return p
}

func cursorOf(p model.PostView) *model.FeedCursor {
	return &model.FeedCursor{CreatedAt: p.CreatedAt, ID: p.ID}
}

func TestFeedPagesWithoutDuplicatesOrGaps(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	author := e.user(t, "alice")
	base := time.Now().UTC().Truncate(time.Microsecond)
	for i := 0; i < 25; i++ {
		e.post(t, author, fmt.Sprintf("post %02d", i), base.Add(time.Duration(i)*time.Second))
	}

	page1, err := e.repo.Feed(ctx, author, nil, 20)
	if err != nil {
		t.Fatalf("Feed page 1: %v", err)
	}
	if len(page1) != 20 {
		t.Fatalf("page 1 len = %d, want 20", len(page1))
	}
	page2, err := e.repo.Feed(ctx, author, cursorOf(page1[19]), 20)
	if err != nil {
		t.Fatalf("Feed page 2: %v", err)
	}
	if len(page2) != 5 {
		t.Fatalf("page 2 len = %d, want 5", len(page2))
	}

	all := append(page1, page2...)
	for i, p := range all {
		if want := fmt.Sprintf("post %02d", 24-i); p.Text != want {
			t.Fatalf("position %d text = %q, want %q (newest first, no gaps, no duplicates)", i, p.Text, want)
		}
	}
	if all[0].Author.Username != "alice" || all[0].Author.ID != author {
		t.Fatalf("author = %+v, want alice/%s", all[0].Author, author)
	}
}

func TestFeedOrdersIdenticalCreatedAtByIDDescending(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	author := e.user(t, "alice")
	at := time.Now().UTC().Truncate(time.Microsecond)
	var ids []uuid.UUID
	for i := 0; i < 5; i++ {
		ids = append(ids, e.post(t, author, fmt.Sprintf("same %d", i), at).ID)
	}

	var got []uuid.UUID
	var cursor *model.FeedCursor
	for {
		page, err := e.repo.Feed(ctx, author, cursor, 2)
		if err != nil {
			t.Fatalf("Feed: %v", err)
		}
		if len(page) == 0 {
			break
		}
		for _, p := range page {
			got = append(got, p.ID)
		}
		cursor = cursorOf(page[len(page)-1])
	}

	if len(got) != 5 {
		t.Fatalf("collected %d posts across pages, want 5 (no repeats, no gaps)", len(got))
	}
	for i := range got {
		if want := ids[4-i]; got[i] != want {
			t.Fatalf("position %d id = %s, want %s (id descending)", i, got[i], want)
		}
	}
}

func TestFeedLikeDataForViewer(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	author := e.user(t, "alice")
	bob := e.user(t, "bob")
	carol := e.user(t, "carol")
	base := time.Now().UTC().Truncate(time.Microsecond)
	liked := e.post(t, author, "liked by bob and carol", base)
	plain := e.post(t, author, "no likes", base.Add(time.Second))
	e.like(t, bob, liked.ID)
	e.like(t, carol, liked.ID)

	forBob, err := e.repo.Feed(ctx, bob, nil, 20)
	if err != nil {
		t.Fatalf("Feed bob: %v", err)
	}
	if forBob[0].ID != plain.ID || forBob[0].LikeCount != 0 || forBob[0].LikedByMe {
		t.Fatalf("plain post for bob = %+v, want count 0 and liked_by_me false", forBob[0])
	}
	if forBob[1].ID != liked.ID || forBob[1].LikeCount != 2 || !forBob[1].LikedByMe {
		t.Fatalf("liked post for bob = %+v, want count 2 and liked_by_me true", forBob[1])
	}

	forAuthor, err := e.repo.Feed(ctx, author, nil, 20)
	if err != nil {
		t.Fatalf("Feed author: %v", err)
	}
	if forAuthor[1].LikeCount != 2 || forAuthor[1].LikedByMe {
		t.Fatalf("liked post for author = %+v, want count 2 and liked_by_me false", forAuthor[1])
	}
}

func TestFeedEmptyReturnsEmptySliceNotNil(t *testing.T) {
	e := newEnv(t)
	got, err := e.repo.Feed(context.Background(), uuid.Must(uuid.NewV7()), nil, 20)
	if err != nil {
		t.Fatalf("Feed: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("Feed = %#v, want empty non-nil slice", got)
	}
}

func TestGetViewReturnsStoredPostWithLikeData(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	author := e.user(t, "alice")
	bob := e.user(t, "bob")
	p := e.post(t, author, "hello", time.Now().UTC().Truncate(time.Microsecond))
	e.like(t, bob, p.ID)

	got, err := e.repo.GetView(ctx, p.ID, bob)
	if err != nil {
		t.Fatalf("GetView: %v", err)
	}
	if got.ID != p.ID || got.Text != "hello" || got.Author.Username != "alice" ||
		!got.CreatedAt.Equal(p.CreatedAt) || got.LikeCount != 1 || !got.LikedByMe {
		t.Fatalf("GetView = %+v, want stored post with count 1 and liked_by_me true", got)
	}
}

func TestGetViewUnknownIDReturnsPostNotFound(t *testing.T) {
	e := newEnv(t)
	_, err := e.repo.GetView(context.Background(), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()))
	if !errors.Is(err, apperr.ErrPostNotFound) {
		t.Fatalf("GetView error = %v, want ErrPostNotFound", err)
	}
}

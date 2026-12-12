package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/repository"
	"devkurt/back-end/src/modules/posts/service"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/tests/modules/posts/fakes"
)

// feedSpy records the arguments the service passes to Feed.
type feedSpy struct {
	repository.PostRepository
	calls int
	after *model.FeedCursor
	limit int
}

func (s *feedSpy) Feed(ctx context.Context, viewer uuid.UUID, after *model.FeedCursor, limit int) ([]model.PostView, error) {
	s.calls++
	s.after = after
	s.limit = limit
	return s.PostRepository.Feed(ctx, viewer, after, limit)
}

func newFeedService(t *testing.T, n int) (*service.PostService, *feedSpy, uuid.UUID, []model.Post) {
	t.Helper()
	repo := fakes.NewPostRepository()
	author := uuid.New()
	repo.SeedUser(author, "alice")
	posts := make([]model.Post, 0, n)
	for i := 0; i < n; i++ {
		p := model.Post{
			ID:        uuid.Must(uuid.NewV7()),
			AuthorID:  author,
			Text:      "post",
			CreatedAt: postNow.Add(time.Duration(i) * time.Second),
		}
		if err := repo.Create(context.Background(), p); err != nil {
			t.Fatalf("seed: %v", err)
		}
		posts = append(posts, p)
	}
	spy := &feedSpy{PostRepository: repo}
	return service.NewPostService(spy, func() time.Time { return postNow }), spy, author, posts
}

// POST-03, POST-05
func TestFeedExactlyOnePageHasNoNextCursor(t *testing.T) {
	svc, _, viewer, _ := newFeedService(t, 20)

	page, err := svc.Feed(context.Background(), viewer, "")
	if err != nil {
		t.Fatalf("feed: %v", err)
	}
	if len(page.Posts) != 20 {
		t.Fatalf("posts = %d, want 20", len(page.Posts))
	}
	if page.NextCursor != nil {
		t.Fatalf("next_cursor = %q, want nil", *page.NextCursor)
	}
}

// POST-04
func TestFeedWithExtraRowReturns20AndCursorOfThe20th(t *testing.T) {
	svc, spy, viewer, seeded := newFeedService(t, 21)

	page, err := svc.Feed(context.Background(), viewer, "")
	if err != nil {
		t.Fatalf("feed: %v", err)
	}
	if len(page.Posts) != 20 {
		t.Fatalf("posts = %d, want 20", len(page.Posts))
	}
	if spy.limit != 21 {
		t.Fatalf("repo limit = %d, want 21", spy.limit)
	}
	if page.NextCursor == nil {
		t.Fatal("next_cursor is nil, want a cursor")
	}
	last := page.Posts[19]
	want := service.EncodeCursor(model.FeedCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	if *page.NextCursor != want {
		t.Fatalf("next_cursor = %q, want cursor of the 20th post %q", *page.NextCursor, want)
	}
	oldest := seeded[0]
	for _, p := range page.Posts {
		if p.ID == oldest.ID {
			t.Fatalf("the 21st (oldest) post %s must not be on page 1", oldest.ID)
		}
	}
}

// POST-03, POST-04
func TestFeedSecondPageFollowsWithoutRepeatsOrGaps(t *testing.T) {
	svc, _, viewer, _ := newFeedService(t, 25)

	first, err := svc.Feed(context.Background(), viewer, "")
	if err != nil || first.NextCursor == nil {
		t.Fatalf("page 1: %v, cursor %v", err, first.NextCursor)
	}
	second, err := svc.Feed(context.Background(), viewer, *first.NextCursor)
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if len(second.Posts) != 5 {
		t.Fatalf("page 2 posts = %d, want 5", len(second.Posts))
	}
	if second.NextCursor != nil {
		t.Fatalf("page 2 next_cursor = %q, want nil", *second.NextCursor)
	}
	seen := map[uuid.UUID]bool{}
	all := append(append([]model.PostView{}, first.Posts...), second.Posts...)
	for i, p := range all {
		if seen[p.ID] {
			t.Fatalf("post %s repeated", p.ID)
		}
		seen[p.ID] = true
		if i > 0 && !all[i-1].CreatedAt.After(p.CreatedAt) {
			t.Fatalf("not newest first at index %d", i)
		}
	}
	if len(seen) != 25 {
		t.Fatalf("distinct posts = %d, want 25", len(seen))
	}
}

// POST-04
func TestFeedPassesTheDecodedCursorToTheRepository(t *testing.T) {
	svc, spy, viewer, _ := newFeedService(t, 3)
	want := model.FeedCursor{CreatedAt: postNow.Add(time.Second), ID: uuid.Must(uuid.NewV7())}

	if _, err := svc.Feed(context.Background(), viewer, service.EncodeCursor(want)); err != nil {
		t.Fatalf("feed: %v", err)
	}
	if spy.after == nil || !spy.after.CreatedAt.Equal(want.CreatedAt) || spy.after.ID != want.ID {
		t.Fatalf("repo cursor = %+v, want %+v", spy.after, want)
	}
}

// POST-04 (first page): no cursor means no keyset filter.
func TestFeedWithoutCursorPassesNilToTheRepository(t *testing.T) {
	svc, spy, viewer, _ := newFeedService(t, 1)

	if _, err := svc.Feed(context.Background(), viewer, ""); err != nil {
		t.Fatalf("feed: %v", err)
	}
	if spy.after != nil {
		t.Fatalf("repo cursor = %+v, want nil", spy.after)
	}
}

// POST-06
func TestFeedRejectsMalformedCursorWithoutQueryingTheRepository(t *testing.T) {
	svc, spy, viewer, _ := newFeedService(t, 3)

	_, err := svc.Feed(context.Background(), viewer, "not-a-cursor!")
	if !errors.Is(err, apperr.ErrInvalidCursor) {
		t.Fatalf("err = %v, want invalid_cursor", err)
	}
	if spy.calls != 0 {
		t.Fatalf("repo called %d times, want 0", spy.calls)
	}
}

// POST-07
func TestFeedEmptyReturnsEmptyListNotNil(t *testing.T) {
	svc, _, viewer, _ := newFeedService(t, 0)

	page, err := svc.Feed(context.Background(), viewer, "")
	if err != nil {
		t.Fatalf("feed: %v", err)
	}
	if page.Posts == nil || len(page.Posts) != 0 {
		t.Fatalf("posts = %#v, want empty non-nil slice", page.Posts)
	}
	if page.NextCursor != nil {
		t.Fatalf("next_cursor = %q, want nil", *page.NextCursor)
	}
}

// POST-03: like data is computed for the caller.
func TestFeedCarriesLikeDataForTheViewer(t *testing.T) {
	repo := fakes.NewPostRepository()
	author, viewer, other := uuid.New(), uuid.New(), uuid.New()
	repo.SeedUser(author, "alice")
	p := model.Post{ID: uuid.Must(uuid.NewV7()), AuthorID: author, Text: "hi", CreatedAt: postNow}
	if err := repo.Create(context.Background(), p); err != nil {
		t.Fatalf("seed: %v", err)
	}
	repo.SeedLike(viewer, p.ID)
	repo.SeedLike(other, p.ID)
	svc := service.NewPostService(repo, func() time.Time { return postNow })

	page, err := svc.Feed(context.Background(), viewer, "")
	if err != nil || len(page.Posts) != 1 {
		t.Fatalf("feed: %v, %d posts", err, len(page.Posts))
	}
	if page.Posts[0].LikeCount != 2 || !page.Posts[0].LikedByMe {
		t.Fatalf("like data = %d/%v, want 2/true", page.Posts[0].LikeCount, page.Posts[0].LikedByMe)
	}
}

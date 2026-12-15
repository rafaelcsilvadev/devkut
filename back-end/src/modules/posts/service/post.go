package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/repository"
	"devkurt/back-end/src/shared/apperr"
)

const (
	maxPostLength = 280
	feedPageSize  = 20
)

// PostService creates posts and reads the feed.
type PostService struct {
	posts repository.PostRepository
	now   func() time.Time
}

// NewPostService builds a PostService; now is injectable so tests control the clock.
func NewPostService(posts repository.PostRepository, now func() time.Time) *PostService {
	return &PostService{posts: posts, now: now}
}

// Create trims the text, requires 1 to 280 characters (Unicode code points,
// not bytes), rejects unsafe characters and stores the post. Rule violations are apperr.Validation and
// nothing is stored. The returned view is read back from the repository, so
// created_at carries the stored precision.
func (s *PostService) Create(ctx context.Context, authorID uuid.UUID, text string) (model.PostView, error) {
	text = strings.TrimSpace(text)
	if n := utf8.RuneCountInString(text); n < 1 || n > maxPostLength {
		return model.PostView{}, apperr.Validation("text must have 1 to 280 characters")
	}
	if err := validatePostText(text); err != nil {
		return model.PostView{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return model.PostView{}, fmt.Errorf("generate post id: %w", err)
	}
	post := model.Post{ID: id, AuthorID: authorID, Text: text, CreatedAt: s.now()}
	if err := s.posts.Create(ctx, post); err != nil {
		return model.PostView{}, fmt.Errorf("create post: %w", err)
	}
	view, err := s.posts.GetView(ctx, id, authorID)
	if err != nil {
		return model.PostView{}, fmt.Errorf("read created post: %w", err)
	}
	return view, nil
}

// Feed returns one page of the global feed for the viewer. An empty cursor
// starts at the newest post; a malformed one is apperr.ErrInvalidCursor. It
// asks the repository for one row more than a page: when that row exists the
// page is trimmed to 20 and NextCursor points at the last returned post.
func (s *PostService) Feed(ctx context.Context, viewerID uuid.UUID, cursor string) (model.FeedPage, error) {
	var after *model.FeedCursor
	if cursor != "" {
		c, err := DecodeCursor(cursor)
		if err != nil {
			return model.FeedPage{}, err
		}
		after = &c
	}
	posts, err := s.posts.Feed(ctx, viewerID, after, feedPageSize+1)
	if err != nil {
		return model.FeedPage{}, fmt.Errorf("read feed: %w", err)
	}
	page := model.FeedPage{Posts: posts}
	if len(posts) > feedPageSize {
		page.Posts = posts[:feedPageSize]
		last := page.Posts[feedPageSize-1]
		next := EncodeCursor(model.FeedCursor{CreatedAt: last.CreatedAt, ID: last.ID})
		page.NextCursor = &next
	}
	return page, nil
}

// validatePostText rejects U+FFFD (what invalid UTF-8 decodes to), NUL and
// other control characters (except tab, LF and CR) and the bidi
// override/isolate characters, which spoof display. It also requires one rune
// outside whitespace, Unicode Cf and Cc, so text of only invisible characters
// is refused. ZWJ and variation selectors are never rejected on their own, so
// emoji sequences pass.
func validatePostText(text string) error {
	visible := false
	for _, r := range text {
		if r == utf8.RuneError {
			return apperr.Validation("text contains invalid characters")
		}
		if unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r' {
			return apperr.Validation("text contains invalid characters")
		}
		if (r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069') {
			return apperr.Validation("text contains invalid characters")
		}
		if !unicode.IsSpace(r) && !unicode.Is(unicode.Cf, r) && !unicode.IsControl(r) {
			visible = true
		}
	}
	if !visible {
		return apperr.Validation("text must contain a visible character")
	}
	return nil
}

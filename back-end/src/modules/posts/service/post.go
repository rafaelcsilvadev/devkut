package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/repository"
	"devkurt/back-end/src/shared/apperr"
)

const maxPostLength = 280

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
// not bytes) and stores the post. Rule violations are apperr.Validation and
// nothing is stored. The returned view is read back from the repository, so
// created_at carries the stored precision.
func (s *PostService) Create(ctx context.Context, authorID uuid.UUID, text string) (model.PostView, error) {
	text = strings.TrimSpace(text)
	if n := utf8.RuneCountInString(text); n < 1 || n > maxPostLength {
		return model.PostView{}, apperr.Validation("text must have 1 to 280 characters")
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

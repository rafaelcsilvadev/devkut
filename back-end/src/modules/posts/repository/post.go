// Package repository declares the persistence contracts of the posts module.
package repository

import (
	"context"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/model"
)

// PostRepository stores posts and reads them with like data for a viewer.
//
// GetView returns apperr.ErrPostNotFound when no post matches. Feed returns
// posts ordered by (created_at, id) descending, starting strictly after the
// cursor when one is given, and at most limit rows. The result is never nil.
type PostRepository interface {
	Create(ctx context.Context, post model.Post) error
	GetView(ctx context.Context, postID, viewerID uuid.UUID) (model.PostView, error)
	Feed(ctx context.Context, viewerID uuid.UUID, after *model.FeedCursor, limit int) ([]model.PostView, error)
}

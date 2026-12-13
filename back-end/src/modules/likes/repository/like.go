// Package repository declares the persistence contracts of the likes module.
package repository

import (
	"context"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/likes/model"
)

// LikeRepository stores likes, one per (user, post).
//
// Add is idempotent: liking twice leaves one like. It returns
// apperr.ErrPostNotFound when the post does not exist. Remove is a plain
// delete: it succeeds when no like exists and does not check the post.
// State returns the like count of the post and whether userID liked it, or
// apperr.ErrPostNotFound when the post does not exist.
type LikeRepository interface {
	Add(ctx context.Context, userID, postID uuid.UUID) error
	Remove(ctx context.Context, userID, postID uuid.UUID) error
	State(ctx context.Context, userID, postID uuid.UUID) (model.LikeState, error)
}

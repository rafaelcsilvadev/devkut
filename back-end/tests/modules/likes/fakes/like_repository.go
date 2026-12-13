// Package fakes holds in-memory test doubles for the likes module.
package fakes

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/likes/model"
	"devkurt/back-end/src/modules/likes/repository"
	"devkurt/back-end/src/shared/apperr"
)

var _ repository.LikeRepository = (*LikeRepository)(nil)

type likeKey struct{ userID, postID uuid.UUID }

// LikeRepository is an in-memory repository with its own posts and likes
// sets, mirroring the Postgres rules: Add is idempotent and fails for an
// unknown post, Remove never fails.
type LikeRepository struct {
	mu    sync.Mutex
	posts map[uuid.UUID]struct{}
	likes map[likeKey]struct{}
}

func NewLikeRepository() *LikeRepository {
	return &LikeRepository{posts: map[uuid.UUID]struct{}{}, likes: map[likeKey]struct{}{}}
}

// SeedPost registers a post so it can be liked.
func (r *LikeRepository) SeedPost(postID uuid.UUID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.posts[postID] = struct{}{}
}

func (r *LikeRepository) Add(_ context.Context, userID, postID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.posts[postID]; !ok {
		return apperr.ErrPostNotFound
	}
	r.likes[likeKey{userID, postID}] = struct{}{}
	return nil
}

func (r *LikeRepository) Remove(_ context.Context, userID, postID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.likes, likeKey{userID, postID})
	return nil
}

func (r *LikeRepository) State(_ context.Context, userID, postID uuid.UUID) (model.LikeState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.posts[postID]; !ok {
		return model.LikeState{}, apperr.ErrPostNotFound
	}
	count := 0
	for k := range r.likes {
		if k.postID == postID {
			count++
		}
	}
	_, liked := r.likes[likeKey{userID, postID}]
	return model.LikeState{LikeCount: count, LikedByMe: liked}, nil
}

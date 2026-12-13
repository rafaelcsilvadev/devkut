// Package service holds the like rules.
package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/likes/model"
	"devkurt/back-end/src/modules/likes/repository"
)

// LikeService likes and unlikes posts.
type LikeService struct {
	likes repository.LikeRepository
}

func NewLikeService(likes repository.LikeRepository) *LikeService {
	return &LikeService{likes: likes}
}

// Like records the like of userID on postID and returns the resulting state.
// Liking again is a no-op. A missing post is apperr.ErrPostNotFound.
func (s *LikeService) Like(ctx context.Context, userID, postID uuid.UUID) (model.LikeState, error) {
	if err := s.likes.Add(ctx, userID, postID); err != nil {
		return model.LikeState{}, fmt.Errorf("add like: %w", err)
	}
	state, err := s.likes.State(ctx, userID, postID)
	if err != nil {
		return model.LikeState{}, fmt.Errorf("read like state: %w", err)
	}
	return state, nil
}

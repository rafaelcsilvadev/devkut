package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/likes/model"
	"devkurt/back-end/src/modules/likes/service"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/tests/modules/likes/fakes"
)

func newLikeService(t *testing.T) (*service.LikeService, uuid.UUID) {
	t.Helper()
	repo := fakes.NewLikeRepository()
	postID := uuid.New()
	repo.SeedPost(postID)
	return service.NewLikeService(repo), postID
}

func TestLikeFirstLikeReturnsCountOneAndLikedByMe(t *testing.T) {
	svc, postID := newLikeService(t)

	got, err := svc.Like(context.Background(), uuid.New(), postID)
	if err != nil {
		t.Fatalf("Like: %v", err)
	}
	if want := (model.LikeState{LikeCount: 1, LikedByMe: true}); got != want {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
}

func TestLikeRepeatedByTheSameUserKeepsCountAtOne(t *testing.T) {
	svc, postID := newLikeService(t)
	user := uuid.New()
	if _, err := svc.Like(context.Background(), user, postID); err != nil {
		t.Fatalf("first Like: %v", err)
	}

	got, err := svc.Like(context.Background(), user, postID)
	if err != nil {
		t.Fatalf("second Like: %v", err)
	}
	if want := (model.LikeState{LikeCount: 1, LikedByMe: true}); got != want {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
}

func TestLikeByTwoUsersGivesCountTwo(t *testing.T) {
	svc, postID := newLikeService(t)
	if _, err := svc.Like(context.Background(), uuid.New(), postID); err != nil {
		t.Fatalf("first user Like: %v", err)
	}

	got, err := svc.Like(context.Background(), uuid.New(), postID)
	if err != nil {
		t.Fatalf("second user Like: %v", err)
	}
	if want := (model.LikeState{LikeCount: 2, LikedByMe: true}); got != want {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
}

func TestLikeUnknownPostReturnsPostNotFound(t *testing.T) {
	svc, _ := newLikeService(t)

	got, err := svc.Like(context.Background(), uuid.New(), uuid.New())

	if !errors.Is(err, apperr.ErrPostNotFound) {
		t.Fatalf("err = %v, want ErrPostNotFound", err)
	}
	if got != (model.LikeState{}) {
		t.Fatalf("state = %+v, want zero value", got)
	}
}

func TestUnlikeDropsCountAndClearsLikedByMe(t *testing.T) {
	svc, postID := newLikeService(t)
	user := uuid.New()
	if _, err := svc.Like(context.Background(), user, postID); err != nil {
		t.Fatalf("Like: %v", err)
	}
	if _, err := svc.Like(context.Background(), uuid.New(), postID); err != nil {
		t.Fatalf("other Like: %v", err)
	}

	got, err := svc.Unlike(context.Background(), user, postID)
	if err != nil {
		t.Fatalf("Unlike: %v", err)
	}
	if want := (model.LikeState{LikeCount: 1, LikedByMe: false}); got != want {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
}

func TestUnlikeWithoutLikeSucceedsAndKeepsCount(t *testing.T) {
	svc, postID := newLikeService(t)
	if _, err := svc.Like(context.Background(), uuid.New(), postID); err != nil {
		t.Fatalf("Like: %v", err)
	}

	got, err := svc.Unlike(context.Background(), uuid.New(), postID)
	if err != nil {
		t.Fatalf("Unlike: %v", err)
	}
	if want := (model.LikeState{LikeCount: 1, LikedByMe: false}); got != want {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
}

func TestUnlikeUnknownPostReturnsPostNotFound(t *testing.T) {
	svc, _ := newLikeService(t)

	got, err := svc.Unlike(context.Background(), uuid.New(), uuid.New())

	if !errors.Is(err, apperr.ErrPostNotFound) {
		t.Fatalf("err = %v, want ErrPostNotFound", err)
	}
	if got != (model.LikeState{}) {
		t.Fatalf("state = %+v, want zero value", got)
	}
}

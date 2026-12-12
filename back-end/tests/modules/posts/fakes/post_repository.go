// Package fakes holds in-memory test doubles for the posts module.
package fakes

import (
	"bytes"
	"context"
	"sort"
	"sync"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/repository"
	"devkurt/back-end/src/shared/apperr"
)

var _ repository.PostRepository = (*PostRepository)(nil)

type likeKey struct{ userID, postID uuid.UUID }

// PostRepository is an in-memory repository that mirrors the Postgres feed
// rules: newest first by (created_at, id), keyset cursor, like data per viewer.
type PostRepository struct {
	mu    sync.Mutex
	posts []model.Post
	users map[uuid.UUID]string
	likes map[likeKey]struct{}
}

func NewPostRepository() *PostRepository {
	return &PostRepository{users: map[uuid.UUID]string{}, likes: map[likeKey]struct{}{}}
}

// SeedUser registers the username shown as the author of that user's posts.
func (r *PostRepository) SeedUser(id uuid.UUID, username string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[id] = username
}

// SeedLike records that userID liked postID (a set: repeats are ignored).
func (r *PostRepository) SeedLike(userID, postID uuid.UUID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.likes[likeKey{userID, postID}] = struct{}{}
}

func (r *PostRepository) Create(_ context.Context, post model.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.posts = append(r.posts, post)
	return nil
}

func (r *PostRepository) GetView(_ context.Context, postID, viewerID uuid.UUID) (model.PostView, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.posts {
		if p.ID == postID {
			return r.view(p, viewerID), nil
		}
	}
	return model.PostView{}, apperr.ErrPostNotFound
}

func (r *PostRepository) Feed(_ context.Context, viewerID uuid.UUID, after *model.FeedCursor, limit int) ([]model.PostView, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	sorted := make([]model.Post, len(r.posts))
	copy(sorted, r.posts)
	sort.Slice(sorted, func(i, j int) bool { return newer(sorted[i], sorted[j]) })

	views := []model.PostView{}
	for _, p := range sorted {
		if len(views) == limit {
			break
		}
		if after != nil && !before(p, *after) {
			continue
		}
		views = append(views, r.view(p, viewerID))
	}
	return views, nil
}

// view builds the API shape; the caller must hold the lock.
func (r *PostRepository) view(p model.Post, viewerID uuid.UUID) model.PostView {
	count := 0
	for k := range r.likes {
		if k.postID == p.ID {
			count++
		}
	}
	_, liked := r.likes[likeKey{viewerID, p.ID}]
	return model.PostView{
		ID:        p.ID,
		Text:      p.Text,
		Author:    model.Author{ID: p.AuthorID, Username: r.users[p.AuthorID]},
		CreatedAt: p.CreatedAt,
		LikeCount: count,
		LikedByMe: liked,
	}
}

// newer reports whether a sorts before b in the feed (descending order).
func newer(a, b model.Post) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	return bytes.Compare(a.ID[:], b.ID[:]) > 0
}

// before reports whether p comes strictly after the cursor in feed order.
func before(p model.Post, c model.FeedCursor) bool {
	if !p.CreatedAt.Equal(c.CreatedAt) {
		return p.CreatedAt.Before(c.CreatedAt)
	}
	return bytes.Compare(p.ID[:], c.ID[:]) < 0
}

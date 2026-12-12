package model

import (
	"time"

	"github.com/google/uuid"
)

// Post is a stored post, as written by the repository.
type Post struct {
	ID        uuid.UUID
	AuthorID  uuid.UUID
	Text      string
	CreatedAt time.Time
}

// Author is the public identity shown next to a post.
type Author struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
}

// PostView is a post as returned by the API, including like data for the viewer.
type PostView struct {
	ID        uuid.UUID `json:"id"`
	Text      string    `json:"text"`
	Author    Author    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	LikeCount int       `json:"like_count"`
	LikedByMe bool      `json:"liked_by_me"`
}

// FeedCursor is the keyset position of the last post of a page.
type FeedCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// FeedPage is one page of the feed. NextCursor is nil on the last page.
type FeedPage struct {
	Posts      []PostView `json:"posts"`
	NextCursor *string    `json:"next_cursor"`
}

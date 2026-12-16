package feed

import (
	"context"
	"net/http"
	"time"
)

type createPostRequest struct {
	Text string `json:"text"`
}

type createPostResponse struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Author struct {
		Username string `json:"username"`
	} `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	LikeCount int       `json:"like_count"`
	LikedByMe bool      `json:"liked_by_me"`
}

// CreatePost publishes text as a new post and returns the post the API
// created. The caller sends the already validated and trimmed text. API and
// availability errors come back unchanged.
func (m *Model) CreatePost(ctx context.Context, token, text string) (Post, error) {
	var out createPostResponse
	if err := m.client.Do(ctx, http.MethodPost, "/posts", token, createPostRequest{Text: text}, &out); err != nil {
		return Post{}, err
	}
	return Post{
		ID:        out.ID,
		Text:      out.Text,
		Username:  out.Author.Username,
		CreatedAt: out.CreatedAt,
		LikeCount: out.LikeCount,
		LikedByMe: out.LikedByMe,
	}, nil
}

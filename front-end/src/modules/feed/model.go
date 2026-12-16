package feed

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"devkurt/front-end/src/shared/apiclient"
)

// Post is one post of the feed.
type Post struct {
	ID        string
	Text      string
	Username  string
	CreatedAt time.Time
	LikeCount int
	LikedByMe bool
}

// Page is one page of the feed. NextCursor is the opaque value the API gave;
// it is empty when HasMore is false.
type Page struct {
	Posts      []Post
	NextCursor string
	HasMore    bool
}

// Model calls the feed endpoint of the back-end API.
type Model struct {
	client *apiclient.Client
}

// NewModel returns a Model that talks to the API through c.
func NewModel(c *apiclient.Client) *Model {
	return &Model{client: c}
}

type feedResponse struct {
	Posts []struct {
		ID     string `json:"id"`
		Text   string `json:"text"`
		Author struct {
			Username string `json:"username"`
		} `json:"author"`
		CreatedAt time.Time `json:"created_at"`
		LikeCount int       `json:"like_count"`
		LikedByMe bool      `json:"liked_by_me"`
	} `json:"posts"`
	NextCursor *string `json:"next_cursor"`
}

// GetFeed returns one page of the feed. An empty cursor asks for the first
// page; any other cursor is sent as the API gave it, URL-encoded. API and
// availability errors come back unchanged.
func (m *Model) GetFeed(ctx context.Context, token, cursor string) (Page, error) {
	path := "/feed"
	if cursor != "" {
		path += "?cursor=" + url.QueryEscape(cursor)
	}

	var out feedResponse
	if err := m.client.Do(ctx, http.MethodGet, path, token, nil, &out); err != nil {
		return Page{}, err
	}

	page := Page{Posts: make([]Post, 0, len(out.Posts))}
	for _, p := range out.Posts {
		page.Posts = append(page.Posts, Post{
			ID:        p.ID,
			Text:      p.Text,
			Username:  p.Author.Username,
			CreatedAt: p.CreatedAt,
			LikeCount: p.LikeCount,
			LikedByMe: p.LikedByMe,
		})
	}
	if out.NextCursor != nil {
		page.NextCursor = *out.NextCursor
		page.HasMore = true
	}
	return page, nil
}

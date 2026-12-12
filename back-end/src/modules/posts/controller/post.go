// Package controller exposes the posts module over HTTP.
package controller

import (
	"net/http"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/service"
	"devkurt/back-end/src/shared/httpx"
)

// PostController serves post creation and the feed.
type PostController struct {
	svc *service.PostService
}

// NewPostController builds a PostController on top of svc.
func NewPostController(svc *service.PostService) *PostController {
	return &PostController{svc: svc}
}

type createRequest struct {
	Text string `json:"text"`
}

// Create handles POST /posts: 201 with the created post.
func (c *PostController) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	view, err := c.svc.Create(r.Context(), httpx.UserID(r.Context()), req.Text)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, view)
}

// Feed handles GET /feed?cursor=: 200 with one page of posts. The posts list
// is always an array, never null.
func (c *PostController) Feed(w http.ResponseWriter, r *http.Request) {
	page, err := c.svc.Feed(r.Context(), httpx.UserID(r.Context()), r.URL.Query().Get("cursor"))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if page.Posts == nil {
		page.Posts = []model.PostView{}
	}
	httpx.WriteJSON(w, http.StatusOK, page)
}

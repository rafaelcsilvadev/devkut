// Package controller exposes the likes module over HTTP.
package controller

import (
	"net/http"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/likes/model"
	"devkurt/back-end/src/modules/likes/service"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/src/shared/httpx"
)

// LikeController serves liking and unliking posts.
type LikeController struct {
	svc *service.LikeService
}

// NewLikeController builds a LikeController on top of svc.
func NewLikeController(svc *service.LikeService) *LikeController {
	return &LikeController{svc: svc}
}

type stateResponse struct {
	LikeCount int  `json:"like_count"`
	LikedByMe bool `json:"liked_by_me"`
}

func newStateResponse(s model.LikeState) stateResponse {
	return stateResponse{LikeCount: s.LikeCount, LikedByMe: s.LikedByMe}
}

// Like handles PUT /posts/{id}/like: 200 with the post's like state.
func (c *LikeController) Like(w http.ResponseWriter, r *http.Request) {
	postID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, apperr.ErrPostNotFound)
		return
	}
	state, err := c.svc.Like(r.Context(), httpx.UserID(r.Context()), postID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newStateResponse(state))
}

// Unlike handles DELETE /posts/{id}/like: 200 with the post's like state,
// also when the user had not liked it.
func (c *LikeController) Unlike(w http.ResponseWriter, r *http.Request) {
	postID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, apperr.ErrPostNotFound)
		return
	}
	state, err := c.svc.Unlike(r.Context(), httpx.UserID(r.Context()), postID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newStateResponse(state))
}

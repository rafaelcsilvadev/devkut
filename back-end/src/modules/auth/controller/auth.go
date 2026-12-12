// Package controller exposes the auth module over HTTP.
package controller

import (
	"net/http"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/shared/httpx"
)

// AuthController serves the public register and login routes.
type AuthController struct {
	svc *service.AuthService
}

// NewAuthController builds an AuthController on top of svc.
func NewAuthController(svc *service.AuthService) *AuthController {
	return &AuthController{svc: svc}
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

// Register handles POST /auth/register: 201 with the created user.
func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	user, err := c.svc.Register(r.Context(), service.RegisterInput{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, registerResponse{ID: user.ID, Username: user.Username, Email: user.Email})
}

// Login handles POST /auth/login: 200 with the access token.
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	tok, err := c.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, loginResponse{Token: tok})
}

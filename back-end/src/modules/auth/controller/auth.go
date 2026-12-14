// Package controller exposes the auth module over HTTP.
package controller

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/src/shared/httpx"
	"devkurt/back-end/src/shared/ratelimit"
)

// AuthController serves the public register and login routes.
type AuthController struct {
	svc    *service.AuthService
	limits *RateLimits
}

// RateLimits throttles the public routes. Register is keyed by client IP,
// LoginIP by client IP alone and Login by the pair of normalized email and
// client IP.
type RateLimits struct {
	LoginIP  *ratelimit.Limiter
	Login    *ratelimit.Limiter
	Register *ratelimit.Limiter
	ClientIP func(*http.Request) string
}

// Option customizes an AuthController.
type Option func(*AuthController)

// WithRateLimits enables throttling. Without it the controller never throttles.
func WithRateLimits(limits RateLimits) Option {
	return func(c *AuthController) { c.limits = &limits }
}

// NewAuthController builds an AuthController on top of svc.
func NewAuthController(svc *service.AuthService, opts ...Option) *AuthController {
	c := &AuthController{svc: svc}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// clientIP resolves the caller address the same way the limiters do.
func (c *AuthController) clientIP(r *http.Request) string {
	if c.limits != nil {
		return c.limits.ClientIP(r)
	}
	return httpx.ClientIP(r, false)
}

// throttle counts one request on limiter under key. When denied it writes the
// 429 response and returns false.
func (c *AuthController) throttle(w http.ResponseWriter, r *http.Request, limiter *ratelimit.Limiter, key string) bool {
	ok, retryAfter := limiter.Allow(key)
	if ok {
		return true
	}
	slog.Warn("rate_limited",
		"request_id", httpx.RequestIDFrom(r.Context()),
		"route", r.URL.Path,
		"client_ip", c.clientIP(r))
	secs := max(int(math.Ceil(retryAfter.Seconds())), 1)
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	httpx.WriteError(w, apperr.ErrRateLimited)
	return false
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
	if c.limits != nil && !c.throttle(w, r, c.limits.Register, c.limits.ClientIP(r)) {
		return
	}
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
	if c.limits != nil {
		ip := c.limits.ClientIP(r)
		if c.limits.LoginIP != nil && !c.throttle(w, r, c.limits.LoginIP, ip) {
			return
		}
		key := strings.ToLower(strings.TrimSpace(req.Email)) + "|" + ip
		if !c.throttle(w, r, c.limits.Login, key) {
			return
		}
	}
	tok, err := c.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, apperr.ErrInvalidCredentials) {
			slog.Warn("login_failed",
				"request_id", httpx.RequestIDFrom(r.Context()),
				"client_ip", c.clientIP(r))
		}
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, loginResponse{Token: tok})
}

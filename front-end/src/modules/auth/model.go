package auth

import (
	"context"
	"errors"
	"net/http"

	"devkurt/front-end/src/shared/apiclient"
)

// ErrMissingToken means the API answered a login without a token.
var ErrMissingToken = errors.New("login response has no token")

// Model calls the auth endpoints of the back-end API.
type Model struct {
	client *apiclient.Client
}

// NewModel returns a Model that talks to the API through c.
func NewModel(c *apiclient.Client) *Model {
	return &Model{client: c}
}

type registerBody struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register creates an account. API and availability errors come back unchanged.
func (m *Model) Register(ctx context.Context, in RegisterInput) error {
	body := registerBody{Username: in.Username, Email: in.Email, Password: in.Password}
	return m.client.Do(ctx, http.MethodPost, "/auth/register", "", body, nil)
}

// Login returns the session token. API and availability errors come back
// unchanged; a 2xx answer without a token returns ErrMissingToken.
func (m *Model) Login(ctx context.Context, in LoginInput) (string, error) {
	var out struct {
		Token string `json:"token"`
	}
	body := loginBody{Email: in.Email, Password: in.Password}
	if err := m.client.Do(ctx, http.MethodPost, "/auth/login", "", body, &out); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", ErrMissingToken
	}
	return out.Token, nil
}

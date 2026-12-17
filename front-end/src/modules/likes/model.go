// Package likes lets a signed-in visitor like and unlike posts.
package likes

import (
	"context"
	"net/http"

	"devkurt/front-end/src/shared/apiclient"
)

// Model calls the like endpoints of the back-end API.
type Model struct {
	client *apiclient.Client
}

// NewModel returns a Model that talks to the API through c.
func NewModel(c *apiclient.Client) *Model {
	return &Model{client: c}
}

// Like marks the post as liked by the token's user. The answer body is not
// read. API and availability errors come back unchanged.
func (m *Model) Like(ctx context.Context, token, id string) error {
	return m.client.Do(ctx, http.MethodPut, "/posts/"+id+"/like", token, nil, nil)
}

// Unlike removes the like of the token's user. The answer body is not read.
// API and availability errors come back unchanged.
func (m *Model) Unlike(ctx context.Context, token, id string) error {
	return m.client.Do(ctx, http.MethodDelete, "/posts/"+id+"/like", token, nil, nil)
}

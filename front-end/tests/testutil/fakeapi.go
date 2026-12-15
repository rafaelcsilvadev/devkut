package testutil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// APICall is one request the fake API received.
type APICall struct {
	Method        string
	Path          string
	Body          string
	Authorization string
	ForwardedFor  string
}

// FakeAPI is a stand-in for the back-end API. It records every call and
// answers with the configured handler.
type FakeAPI struct {
	Server *httptest.Server

	mu    sync.Mutex
	calls []APICall
}

// NewFakeAPI starts a fake API that answers every request with respond.
func NewFakeAPI(t *testing.T, respond http.HandlerFunc) *FakeAPI {
	t.Helper()
	f := &FakeAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.calls = append(f.calls, APICall{
			Method:        r.Method,
			Path:          r.URL.Path,
			Body:          string(body),
			Authorization: r.Header.Get("Authorization"),
			ForwardedFor:  r.Header.Get("X-Forwarded-For"),
		})
		f.mu.Unlock()
		respond(w, r)
	}))
	t.Cleanup(f.Server.Close)
	return f
}

// URL is the base URL of the fake API.
func (f *FakeAPI) URL() string { return f.Server.URL }

// Calls returns a copy of the recorded calls.
func (f *FakeAPI) Calls() []APICall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]APICall(nil), f.calls...)
}

// WriteAPIError answers with the documented API error shape.
func WriteAPIError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, `{"error":{"code":"`+code+`","message":"`+message+`"}}`)
}

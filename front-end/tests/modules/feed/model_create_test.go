package feed_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/tests/testutil"
)

const createdPost = `{"id":"7b0c1c52-0000-4000-8000-000000000002","text":"hi there","author":{"id":"u1","username":"bob_1"},"created_at":"2026-12-16T11:30:00Z","like_count":0,"liked_by_me":false}`

func fakeCreate(t *testing.T, timeout time.Duration, respond http.HandlerFunc) (*feed.Model, *testutil.FakeAPI) {
	t.Helper()
	api := testutil.NewFakeAPI(t, respond)
	return feed.NewModel(apiclient.New(api.URL(), timeout)), api
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestCreatePost_SendsPostWithBearerJSONAndExactBody(t *testing.T) {
	var contentType string
	m, api := fakeCreate(t, time.Second, func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		answer(201, createdPost)(w, r)
	})
	if _, err := m.CreatePost(context.Background(), "tok-1", "hi there"); err != nil {
		t.Fatalf("CreatePost error = %v", err)
	}
	calls := api.Calls()
	if len(calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(calls))
	}
	c := calls[0]
	if c.Method != http.MethodPost || c.Path != "/posts" {
		t.Errorf("request = %s %s, want POST /posts", c.Method, c.Path)
	}
	if c.Authorization != "Bearer tok-1" {
		t.Errorf("Authorization = %q, want Bearer tok-1", c.Authorization)
	}
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
	if c.Body != `{"text":"hi there"}` {
		t.Errorf("body = %q, want {\"text\":\"hi there\"}", c.Body)
	}
}

func TestCreatePost_MapsCreatedBodyToPost(t *testing.T) {
	m, _ := fakeCreate(t, time.Second, answer(201, createdPost))
	p, err := m.CreatePost(context.Background(), "tok", "hi there")
	if err != nil {
		t.Fatalf("CreatePost error = %v", err)
	}
	want := feed.Post{
		ID:        "7b0c1c52-0000-4000-8000-000000000002",
		Text:      "hi there",
		Username:  "bob_1",
		CreatedAt: time.Date(2026, 12, 16, 11, 30, 0, 0, time.UTC),
		LikeCount: 0,
		LikedByMe: false,
	}
	if p != want {
		t.Errorf("post = %+v, want %+v", p, want)
	}
}

func TestCreatePost_APIErrorComesBackUnchanged(t *testing.T) {
	cases := []struct {
		status  int
		code    string
		message string
	}{
		{422, "validation_failed", "text must not be blank"},
		{401, "unauthorized", "missing token"},
		{500, "internal", "boom"},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			m, _ := fakeCreate(t, time.Second, func(w http.ResponseWriter, _ *http.Request) {
				testutil.WriteAPIError(w, tc.status, tc.code, tc.message)
			})
			_, err := m.CreatePost(context.Background(), "tok", "hi")
			var apiErr *apiclient.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want *apiclient.APIError", err)
			}
			if apiErr.Status != tc.status || apiErr.Code != tc.code || apiErr.Message != tc.message {
				t.Errorf("APIError = %d/%s/%q, want %d/%s/%q",
					apiErr.Status, apiErr.Code, apiErr.Message, tc.status, tc.code, tc.message)
			}
		})
	}
}

func TestCreatePost_HangingServerIsUnavailable(t *testing.T) {
	m, _ := fakeCreate(t, 50*time.Millisecond, func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	_, err := m.CreatePost(context.Background(), "tok", "hi")
	if !errors.Is(err, apiclient.ErrUnavailable) {
		t.Errorf("error = %v, want ErrUnavailable", err)
	}
}

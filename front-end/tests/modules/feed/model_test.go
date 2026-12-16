package feed_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/tests/testutil"
)

const onePost = `{"posts":[{"id":"7b0c1c52-0000-4000-8000-000000000001","text":"hello","author":{"id":"u1","username":"bob_1"},"created_at":"2026-12-16T10:00:00Z","like_count":3,"liked_by_me":true}],"next_cursor":"abc"}`

func fakeFeed(t *testing.T, status int, body string) (*feed.Model, *testutil.FakeAPI, *rawQuery) {
	t.Helper()
	q := &rawQuery{}
	api := testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		q.raw, q.decoded, q.has = r.URL.RawQuery, r.URL.Query().Get("cursor"), r.URL.Query().Has("cursor")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	return feed.NewModel(apiclient.New(api.URL(), time.Second)), api, q
}

type rawQuery struct {
	raw, decoded string
	has          bool
}

func TestGetFeed_DecodesPost(t *testing.T) {
	m, api, _ := fakeFeed(t, 200, onePost)
	page, err := m.GetFeed(context.Background(), "tok", "")
	if err != nil {
		t.Fatalf("GetFeed error = %v", err)
	}
	if len(page.Posts) != 1 {
		t.Fatalf("posts = %d, want 1", len(page.Posts))
	}
	p := page.Posts[0]
	if p.ID != "7b0c1c52-0000-4000-8000-000000000001" || p.Text != "hello" || p.Username != "bob_1" ||
		p.LikeCount != 3 || !p.LikedByMe || !p.CreatedAt.Equal(time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("post = %+v", p)
	}
	if c := api.Calls(); len(c) != 1 || c[0].Method != http.MethodGet || c[0].Path != "/feed" {
		t.Errorf("calls = %+v, want one GET /feed", c)
	}
}

func TestGetFeed_EmptyCursorSendsNoQuery(t *testing.T) {
	m, _, q := fakeFeed(t, 200, onePost)
	if _, err := m.GetFeed(context.Background(), "tok", ""); err != nil {
		t.Fatal(err)
	}
	if q.has || q.raw != "" {
		t.Errorf("query = %q, want none", q.raw)
	}
}

func TestGetFeed_CursorArrivesDecodedOnce(t *testing.T) {
	for _, cursor := range []string{"abc", "a+b", "a/b", "a=b==", "a&b=c", "a b", "%41"} {
		t.Run(cursor, func(t *testing.T) {
			m, _, q := fakeFeed(t, 200, onePost)
			if _, err := m.GetFeed(context.Background(), "tok", cursor); err != nil {
				t.Fatal(err)
			}
			if !q.has || q.decoded != cursor {
				t.Errorf("cursor at API = %q (raw query %q), want %q", q.decoded, q.raw, cursor)
			}
		})
	}
}

func TestGetFeed_SendsTokenAndClientIP(t *testing.T) {
	m, api, _ := fakeFeed(t, 200, onePost)
	ctx := apiclient.WithClientIP(context.Background(), "203.0.113.9")
	if _, err := m.GetFeed(ctx, "tok-1", ""); err != nil {
		t.Fatal(err)
	}
	c := api.Calls()[0]
	if c.Authorization != "Bearer tok-1" {
		t.Errorf("Authorization = %q, want Bearer tok-1", c.Authorization)
	}
	if c.ForwardedFor != "203.0.113.9" {
		t.Errorf("X-Forwarded-For = %q, want 203.0.113.9", c.ForwardedFor)
	}
}

func TestGetFeed_NullPostsIsEmptySlice(t *testing.T) {
	m, _, _ := fakeFeed(t, 200, `{"posts":null,"next_cursor":null}`)
	page, err := m.GetFeed(context.Background(), "tok", "")
	if err != nil {
		t.Fatal(err)
	}
	if page.Posts == nil || len(page.Posts) != 0 {
		t.Errorf("posts = %#v, want empty non-nil slice", page.Posts)
	}
}

func TestGetFeed_NullNextCursorMeansNoMore(t *testing.T) {
	m, _, _ := fakeFeed(t, 200, `{"posts":[],"next_cursor":null}`)
	page, err := m.GetFeed(context.Background(), "tok", "")
	if err != nil {
		t.Fatal(err)
	}
	if page.HasMore || page.NextCursor != "" {
		t.Errorf("HasMore=%v NextCursor=%q, want false and empty", page.HasMore, page.NextCursor)
	}
}

func TestGetFeed_StringNextCursorUnchanged(t *testing.T) {
	m, _, _ := fakeFeed(t, 200, `{"posts":[],"next_cursor":"a+b/c=&d"}`)
	page, err := m.GetFeed(context.Background(), "tok", "")
	if err != nil {
		t.Fatal(err)
	}
	if !page.HasMore || page.NextCursor != "a+b/c=&d" {
		t.Errorf("HasMore=%v NextCursor=%q, want true and a+b/c=&d", page.HasMore, page.NextCursor)
	}
}

func TestGetFeed_APIErrorKeepsStatusAndCode(t *testing.T) {
	cases := []struct {
		status int
		code   string
	}{{401, "unauthorized"}, {400, "invalid_cursor"}, {400, "bad_request"}, {500, "internal"}}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			m, _, _ := fakeFeed(t, tc.status, `{"error":{"code":"`+tc.code+`","message":"m"}}`)
			_, err := m.GetFeed(context.Background(), "tok", "")
			var apiErr *apiclient.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want *apiclient.APIError", err)
			}
			if apiErr.Status != tc.status || apiErr.Code != tc.code {
				t.Errorf("status/code = %d/%s, want %d/%s", apiErr.Status, apiErr.Code, tc.status, tc.code)
			}
		})
	}
}

func TestGetFeed_DeadServerIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	m := feed.NewModel(apiclient.New(url, time.Second))
	_, err := m.GetFeed(context.Background(), "tok", "")
	if !errors.Is(err, apiclient.ErrUnavailable) {
		t.Errorf("error = %v, want ErrUnavailable", err)
	}
}

func TestGetFeed_NonJSONBodyIsNeitherAPIErrorNorUnavailable(t *testing.T) {
	m, _, _ := fakeFeed(t, 200, `<html>not json</html>`)
	_, err := m.GetFeed(context.Background(), "tok", "")
	var apiErr *apiclient.APIError
	if err == nil || errors.As(err, &apiErr) || errors.Is(err, apiclient.ErrUnavailable) {
		t.Errorf("error = %v, want a decode error that is neither APIError nor ErrUnavailable", err)
	}
}

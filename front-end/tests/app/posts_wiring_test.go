package app_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"devkurt/front-end/tests/testutil"
)

const createdPostJSON = `{"id":"p1","text":"hello wiring","author":{"username":"neo"},"created_at":"2026-12-16T10:00:00Z","like_count":0,"liked_by_me":false}`

// postsAPI answers POST /posts with 201 and GET /feed with an empty page.
func postsAPI(t *testing.T) *testutil.FakeAPI {
	t.Helper()
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/posts":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(createdPostJSON))
		case r.Method == http.MethodGet && r.URL.Path == "/feed":
			_, _ = w.Write([]byte(`{"posts":[],"next_cursor":null}`))
		default:
			http.NotFound(w, r)
		}
	})
}

func postForm(t *testing.T, web, text, cookie string, headers map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, web+"/posts", strings.NewReader(url.Values{"text": {text}}.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: cookie})
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := noRedirectClient().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp, readBody(t, resp)
}

// POST-20: without a session cookie, or with an empty one, POST /posts goes to
// /login and the API is never called.
func TestPostWithoutSessionRedirectsAndSkipsAPI(t *testing.T) {
	t.Parallel()
	for name, cookies := range map[string][]*http.Cookie{
		"no cookie":    nil,
		"empty cookie": {{Name: "session", Value: ""}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := postsAPI(t)
			web := startWeb(t, api.URL(), false)

			req, err := http.NewRequest(http.MethodPost, web+"/posts", strings.NewReader("text=hi"))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			for _, c := range cookies {
				req.AddCookie(c)
			}
			resp, err := noRedirectClient().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = readBody(t, resp)

			if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
				t.Errorf("status = %d Location %q, want 303 /login", resp.StatusCode, resp.Header.Get("Location"))
			}
			if n := len(api.Calls()); n != 0 {
				t.Errorf("API hits = %d, want 0", n)
			}
		})
	}
}

// POST-02, POST-03, POST-07: with a session, a valid post reaches the API with
// the Bearer token and answers the card (htmx) or 303 / (plain).
func TestPostWithSessionReachesAPI(t *testing.T) {
	t.Parallel()
	api := postsAPI(t)
	web := startWeb(t, api.URL(), false)

	resp, body := postForm(t, web, "hello wiring", feedToken, map[string]string{"HX-Request": "true"})
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "hello wiring") || !strings.Contains(body, "<article") {
		t.Errorf("htmx = %d, want 200 with the new card; body %q", resp.StatusCode, body)
	}
	resp, _ = postForm(t, web, "hello wiring", feedToken, nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/" {
		t.Errorf("plain = %d %q, want 303 /", resp.StatusCode, resp.Header.Get("Location"))
	}

	calls := api.Calls()
	if len(calls) != 2 {
		t.Fatalf("API calls = %+v, want 2", calls)
	}
	for _, c := range calls {
		if c.Method != http.MethodPost || c.Path != "/posts" || c.Authorization != "Bearer "+feedToken || c.Body != `{"text":"hello wiring"}` {
			t.Errorf("call = %+v, want POST /posts with Bearer %s and the text", c, feedToken)
		}
	}
}

// POST-01: GET / through the real router carries the composer.
func TestFeedPageCarriesComposer(t *testing.T) {
	t.Parallel()
	web := startWeb(t, postsAPI(t).URL(), false)

	resp, body := feedGet(t, web, "/", true, nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(body, `id="composer"`) || !strings.Contains(body, `hx-post="/posts"`) || !strings.Contains(body, `name="text"`) {
		t.Errorf("GET / has no composer: %q", body)
	}
}

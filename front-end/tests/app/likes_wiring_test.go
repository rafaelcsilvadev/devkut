package app_test

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"devkurt/front-end/tests/testutil"
)

const (
	likeWireID1 = "11111111-1111-4111-8111-111111111111"
	likeWireID2 = "22222222-2222-4222-8222-222222222222"
	likeWireNew = "33333333-3333-4333-8333-333333333333"
)

// likesAPI serves a two-post feed, a created post, and 204 on like and unlike.
func likesAPI(t *testing.T) *testutil.FakeAPI {
	t.Helper()
	post := func(id string) string {
		return fmt.Sprintf(`{"id":"%s","text":"post %s","author":{"username":"neo"},"created_at":"2026-12-16T10:00:00Z","like_count":2,"liked_by_me":false}`, id, id[:2])
	}
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/feed" && r.URL.Query().Get("cursor") == "":
			_, _ = io.WriteString(w, `{"posts":[`+post(likeWireID1)+`],"next_cursor":"c1"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/feed" && r.URL.Query().Get("cursor") == "c1":
			_, _ = io.WriteString(w, `{"posts":[`+post(likeWireID1)+`,`+post(likeWireID2)+`],"next_cursor":null}`)
		case r.Method == http.MethodPost && r.URL.Path == "/posts":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"`+likeWireNew+`","text":"fresh","author":{"username":"neo"},"created_at":"2026-12-16T10:00:00Z","like_count":0,"liked_by_me":false}`)
		case r.URL.Path == "/posts/"+likeWireID1+"/like":
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{"like_count":3,"liked_by_me":true}`)
		default:
			http.NotFound(w, r)
		}
	})
}

func likePost(t *testing.T, web, path string, withCookie bool, headers map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, web+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if withCookie {
		req.AddCookie(&http.Cookie{Name: "session", Value: feedToken})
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

// LIKE-24: without a cookie, or with an empty one, both routes go to /login and
// the API is never called.
func TestLikeWithoutSessionRedirectsAndSkipsAPI(t *testing.T) {
	t.Parallel()
	for _, action := range []string{"like", "unlike"} {
		for name, cookie := range map[string]string{"no cookie": "", "empty cookie": "set-empty"} {
			t.Run(action+" "+name, func(t *testing.T) {
				t.Parallel()
				api := likesAPI(t)
				web := startWeb(t, api.URL(), false)
				path := "/posts/" + likeWireID1 + "/" + action

				do := func(headers map[string]string) *http.Response {
					req, err := http.NewRequest(http.MethodPost, web+path, nil)
					if err != nil {
						t.Fatal(err)
					}
					if cookie != "" {
						req.AddCookie(&http.Cookie{Name: "session", Value: ""})
					}
					for k, v := range headers {
						req.Header.Set(k, v)
					}
					resp, err := noRedirectClient().Do(req)
					if err != nil {
						t.Fatal(err)
					}
					_ = readBody(t, resp)
					return resp
				}

				plain := do(nil)
				if plain.StatusCode != http.StatusSeeOther || plain.Header.Get("Location") != "/login" {
					t.Errorf("plain = %d %q, want 303 /login", plain.StatusCode, plain.Header.Get("Location"))
				}
				hx := do(map[string]string{"HX-Request": "true"})
				if hx.StatusCode != http.StatusOK || hx.Header.Get("HX-Redirect") != "/login" {
					t.Errorf("htmx = %d HX-Redirect %q, want 200 /login", hx.StatusCode, hx.Header.Get("HX-Redirect"))
				}
				if n := len(api.Calls()); n != 0 {
					t.Errorf("API hits = %d, want 0", n)
				}
			})
		}
	}
}

// LIKE-24, LIKE-04, LIKE-09: with a session, htmx reaches the API with the Bearer token and gets 204.
func TestLikeWithSessionReachesAPI(t *testing.T) {
	t.Parallel()
	for action, method := range map[string]string{"like": http.MethodPut, "unlike": http.MethodDelete} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			api := likesAPI(t)
			web := startWeb(t, api.URL(), false)

			resp, body := likePost(t, web, "/posts/"+likeWireID1+"/"+action, true, map[string]string{"HX-Request": "true"})

			if resp.StatusCode != http.StatusNoContent || body != "" {
				t.Errorf("status = %d body %q, want 204 with an empty body", resp.StatusCode, body)
			}
			calls := api.Calls()
			if len(calls) != 1 || calls[0].Method != method || calls[0].Path != "/posts/"+likeWireID1+"/like" || calls[0].Authorization != "Bearer "+feedToken {
				t.Errorf("API calls = %+v, want one %s /posts/%s/like with Bearer %s", calls, method, likeWireID1, feedToken)
			}
		})
	}
}

func likeFormFor(body, id string) bool {
	return strings.Contains(body, `id="like-`+id+`"`) && strings.Contains(body, `hx-post="/posts/`+id+`/like"`)
}

// LIKE-11, LIKE-12: through the real router, the page, the load-more fragment
// and the created card all carry the like form.
func TestLikeFormReachesEveryCardThroughRouter(t *testing.T) {
	t.Parallel()
	web := startWeb(t, likesAPI(t).URL(), false)

	t.Run("page", func(t *testing.T) {
		t.Parallel()
		resp, body := feedGet(t, web, "/", true, nil)
		if resp.StatusCode != http.StatusOK || !likeFormFor(body, likeWireID1) {
			t.Errorf("GET / = %d, want a card with the like form for %s: %q", resp.StatusCode, likeWireID1, body)
		}
	})

	t.Run("load more fragment", func(t *testing.T) {
		t.Parallel()
		resp, body := feedGet(t, web, "/?cursor=c1", true, map[string]string{"HX-Request": "true"})
		if resp.StatusCode != http.StatusOK || strings.Contains(body, "<html") {
			t.Fatalf("fragment = %d, want a 200 fragment", resp.StatusCode)
		}
		for _, id := range []string{likeWireID1, likeWireID2} {
			if !likeFormFor(body, id) {
				t.Errorf("fragment has no like form for %s: %q", id, body)
			}
		}
	})

	t.Run("created card", func(t *testing.T) {
		t.Parallel()
		resp, body := postForm(t, web, "fresh", feedToken, map[string]string{"HX-Request": "true"})
		if resp.StatusCode != http.StatusOK || !likeFormFor(body, likeWireNew) {
			t.Fatalf("POST /posts = %d, want the card with the like form for %s: %q", resp.StatusCode, likeWireNew, body)
		}
		if !strings.Contains(body, `aria-pressed="false"`) || !strings.Contains(body, `<span class="like__count">0</span>`) {
			t.Errorf("created card is not unpressed with count 0: %q", body)
		}
	})
}

// Method guard: GET on a like route never reaches the API.
func TestLikeRoutesRejectGET(t *testing.T) {
	t.Parallel()
	for _, action := range []string{"like", "unlike"} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			api := likesAPI(t)
			web := startWeb(t, api.URL(), false)

			resp, _ := feedGet(t, web, "/posts/"+likeWireID1+"/"+action, true, nil)

			if resp.StatusCode != http.StatusMethodNotAllowed && resp.StatusCode != http.StatusNotFound {
				t.Errorf("GET = %d, want 405 or 404", resp.StatusCode)
			}
			if n := len(api.Calls()); n != 0 {
				t.Errorf("API hits = %d, want 0", n)
			}
		})
	}
}

// LIKE-14: the feed page loads likes.js with no inline script and no hx-on attribute.
func TestFeedPageLoadsLikesScriptWithoutInlineScriptOrHxOn(t *testing.T) {
	t.Parallel()
	web := startWeb(t, likesAPI(t).URL(), false)

	resp, body := feedGet(t, web, "/", true, nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", resp.StatusCode)
	}
	htmxAt := strings.Index(body, `<script src="/static/htmx.min.js" defer></script>`)
	likesAt := strings.Index(body, `<script src="/static/likes.js" defer></script>`)
	if htmxAt < 0 || likesAt < 0 || likesAt < htmxAt {
		t.Errorf("head scripts: htmx at %d, likes at %d; want likes.js after htmx", htmxAt, likesAt)
	}
	if n := strings.Count(body, "<script"); n != 2 {
		t.Errorf("page has %d <script> tags, want 2 (no inline script)", n)
	}
	if strings.Contains(body, "hx-on") {
		t.Error("page holds an hx-on attribute")
	}
}

// LIKE-14: the router serves likes.js as JavaScript under the unchanged CSP.
func TestRouterServesLikesScriptUnderTheSameCSP(t *testing.T) {
	t.Parallel()
	want, err := os.ReadFile("../../static/likes.js")
	if err != nil {
		t.Fatal(err)
	}
	web := startWeb(t, likesAPI(t).URL(), false)

	resp, body := feedGet(t, web, "/static/likes.js", false, nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /static/likes.js = %d, want 200", resp.StatusCode)
	}
	if body != string(want) {
		t.Error("/static/likes.js body differs from static/likes.js")
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("Content-Type = %q, want a JavaScript type", ct)
	}
	const csp = "default-src 'self'; style-src 'self' 'unsafe-inline'"
	if got := resp.Header.Get("Content-Security-Policy"); got != csp {
		t.Errorf("Content-Security-Policy = %q, want %q", got, csp)
	}
}

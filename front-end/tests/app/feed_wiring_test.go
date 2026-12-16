package app_test

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"devkurt/front-end/src/app"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/config"
	"devkurt/front-end/tests/testutil"
)

const feedToken = "feed-tok-xyz"

var (
	postTextRe = regexp.MustCompile(`post-(\d\d) text`)
	hxGetRe    = regexp.MustCompile(`hx-get="([^"]*)"`)
	linkRe     = regexp.MustCompile(`<a[^>]*href="(/\?cursor=[^"]*)"`)
)

// pagedFeedAPI serves 45 posts in pages of 20, 20 and 5, keyed by cursor.
func pagedFeedAPI(t *testing.T) *testutil.FakeAPI {
	t.Helper()
	pages := map[string]struct {
		from, to int
		next     string
	}{
		"":   {0, 20, `"c1"`},
		"c1": {20, 40, `"c2"`},
		"c2": {40, 45, `null`},
	}
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/feed" {
			http.NotFound(w, r)
			return
		}
		p, ok := pages[r.URL.Query().Get("cursor")]
		if !ok {
			testutil.WriteAPIError(w, http.StatusBadRequest, "invalid_cursor", "bad")
			return
		}
		var posts []string
		for i := p.from; i < p.to; i++ {
			posts = append(posts, fmt.Sprintf(
				`{"id":"%d","text":"post-%02d text","author":{"username":"neo"},"created_at":"2026-12-16T10:00:00Z","like_count":0,"liked_by_me":false}`, i, i))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"posts":[`+strings.Join(posts, ",")+`],"next_cursor":`+p.next+`}`)
	})
}

func feedGet(t *testing.T, web, path string, withCookie bool, headers map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, web+path, nil)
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

func postNumbers(body string) []string {
	var out []string
	for _, m := range postTextRe.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

// FEED-22: the client Run uses carries apiclient.DefaultTimeout and cfg.APIURL.
func TestNewFeedClientUsesDefaultTimeoutAndAPIURL(t *testing.T) {
	t.Parallel()
	api := slowAPI(t)
	u, _ := url.Parse(api.URL())
	client := app.NewFeedClient(config.Config{APIURL: u})

	start := time.Now()
	err := client.Do(context.Background(), http.MethodGet, "/feed", "", nil, nil)
	elapsed := time.Since(start)

	if err == nil || !strings.Contains(err.Error(), apiclient.ErrUnavailable.Error()) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	if elapsed < apiclient.DefaultTimeout-200*time.Millisecond || elapsed > apiclient.DefaultTimeout+1500*time.Millisecond {
		t.Errorf("gave up after %v, want about %v", elapsed, apiclient.DefaultTimeout)
	}
	if len(api.Calls()) != 1 {
		t.Errorf("API hits = %d, want 1 (cfg.APIURL used)", len(api.Calls()))
	}
}

// FEED-22: a fake API slower than the budget, through Run, gets the 503 page.
func TestSlowAPIAnswers503OnFeed(t *testing.T) {
	t.Parallel()
	web := startWeb(t, slowAPI(t).URL(), false)

	resp, body := feedGet(t, web, "/", true, nil)

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}
	if !strings.Contains(body, "Serviço indisponível") || !strings.Contains(body, `lang="pt-BR"`) {
		t.Errorf("body is not the Portuguese error page: %q", body)
	}
}

// FEED-23: no cookie → 303 /login (plain) or 200 + HX-Redirect (htmx); no API call.
func TestFeedWithoutSessionRedirectsAndSkipsAPI(t *testing.T) {
	t.Parallel()
	api := pagedFeedAPI(t)
	web := startWeb(t, api.URL(), false)

	resp, _ := feedGet(t, web, "/", false, nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
		t.Errorf("plain = %d %q, want 303 /login", resp.StatusCode, resp.Header.Get("Location"))
	}

	resp, _ = feedGet(t, web, "/", false, map[string]string{"HX-Request": "true"})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("HX-Redirect") != "/login" {
		t.Errorf("htmx = %d HX-Redirect %q, want 200 /login", resp.StatusCode, resp.Header.Get("HX-Redirect"))
	}

	if n := len(api.Calls()); n != 0 {
		t.Errorf("API hits = %d, want 0", n)
	}
}

// FEED-22, FEED-06, FEED-13: the cookie token reaches the API as Bearer and
// the feed page is no-store.
func TestFeedWithSessionReachesHandlerAndAPI(t *testing.T) {
	t.Parallel()
	api := pagedFeedAPI(t)
	web := startWeb(t, api.URL(), false)

	resp, body := feedGet(t, web, "/", true, nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := len(postNumbers(body)); got != 20 {
		t.Errorf("posts on page 1 = %d, want 20", got)
	}
	calls := api.Calls()
	if len(calls) != 1 || calls[0].Path != "/feed" || calls[0].Authorization != "Bearer "+feedToken {
		t.Errorf("API calls = %+v, want one GET /feed with Bearer %s", calls, feedToken)
	}
}

// Success criteria 1 and 2: 45 posts in three pages, by htmx and by plain links.
func TestFeedJourneyLoadsAllPostsInOrder(t *testing.T) {
	t.Parallel()
	want := make([]string, 45)
	for i := range want {
		want[i] = fmt.Sprintf("%02d", i)
	}

	t.Run("htmx", func(t *testing.T) {
		t.Parallel()
		web := startWeb(t, pagedFeedAPI(t).URL(), false)
		resp, body := feedGet(t, web, "/", true, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("page 1 status = %d", resp.StatusCode)
		}
		got := postNumbers(body)
		for page := 2; page <= 3; page++ {
			m := hxGetRe.FindStringSubmatch(body)
			if m == nil {
				t.Fatalf("no hx-get before page %d", page)
			}
			resp, body = feedGet(t, web, html.UnescapeString(m[1]), true, map[string]string{"HX-Request": "true"})
			if resp.StatusCode != http.StatusOK || strings.Contains(body, "<html") {
				t.Fatalf("page %d = %d, want a 200 fragment", page, resp.StatusCode)
			}
			got = append(got, postNumbers(body)...)
		}
		assertPosts(t, got, want)
		if hxGetRe.MatchString(body) {
			t.Error("last page still has a load more control")
		}
	})

	t.Run("plain links", func(t *testing.T) {
		t.Parallel()
		web := startWeb(t, pagedFeedAPI(t).URL(), false)
		_, body := feedGet(t, web, "/", true, nil)
		got := postNumbers(body)
		for page := 2; page <= 3; page++ {
			m := linkRe.FindStringSubmatch(body)
			if m == nil {
				t.Fatalf("no link before page %d", page)
			}
			resp, b := feedGet(t, web, html.UnescapeString(m[1]), true, nil)
			if resp.StatusCode != http.StatusOK || !strings.Contains(b, "<html") {
				t.Fatalf("page %d = %d, want the full page", page, resp.StatusCode)
			}
			body = b
			got = append(got, postNumbers(body)...)
		}
		assertPosts(t, got, want)
		if linkRe.MatchString(body) {
			t.Error("last page still has a load more link")
		}
	})
}

func assertPosts(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("posts = %v, want 45 distinct posts in order %v", got, want)
	}
}

// The exact-root route does not swallow unknown paths: the 404 page stays.
func TestFeedRouteKeeps404ForUnknownPaths(t *testing.T) {
	t.Parallel()
	web := startWeb(t, pagedFeedAPI(t).URL(), false)

	resp, body := feedGet(t, web, "/nope", true, nil)

	if resp.StatusCode != http.StatusNotFound || !strings.Contains(body, `lang="pt-BR"`) {
		t.Errorf("/nope = %d, want the 404 page", resp.StatusCode)
	}
}

// FEED-28: the real router serves htmx from /static/.
func TestRouterServesHTMX(t *testing.T) {
	t.Parallel()
	web := startWeb(t, pagedFeedAPI(t).URL(), false)

	resp, body := feedGet(t, web, "/static/htmx.min.js", false, nil)

	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "htmx") {
		t.Errorf("/static/htmx.min.js = %d, want 200 with htmx", resp.StatusCode)
	}
}

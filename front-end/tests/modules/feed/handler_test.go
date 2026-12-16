package feed_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"devkurt/front-end/src/app"
	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/modules/ops"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/i18n"
	"devkurt/front-end/src/shared/session"
	"devkurt/front-end/tests/testutil"
)

const (
	pageOne    = `{"posts":[{"id":"1","text":"first post","author":{"id":"u1","username":"ana"},"created_at":"2020-01-02T10:00:00Z","like_count":1,"liked_by_me":false},{"id":"2","text":"second post","author":{"id":"u2","username":"bob"},"created_at":"2020-01-01T10:00:00Z","like_count":0,"liked_by_me":false}],"next_cursor":"c1"}`
	emptyFeed  = `{"posts":[],"next_cursor":null}`
	cookieName = "session"
)

// feedAPI is a fake back-end that records the raw query of every call.
type feedAPI struct {
	*testutil.FakeAPI
	mu      sync.Mutex
	queries []string
	cursors []string
}

func (f *feedAPI) rawQueries() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.queries...)
}

func (f *feedAPI) seenCursors() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.cursors...)
}

func newFeedAPI(t *testing.T, body string) *feedAPI {
	t.Helper()
	f := &feedAPI{}
	f.FakeAPI = testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.queries = append(f.queries, r.URL.RawQuery)
		f.cursors = append(f.cursors, r.URL.Query().Get("cursor"))
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	})
	return f
}

func feedHandler(api *feedAPI) (*feed.Handler, *session.Manager) {
	sess := session.New(session.Config{})
	model := feed.NewModel(apiclient.New(api.URL(), 2*time.Second))
	return feed.NewHandler(model, sess), sess
}

// newFeedMux wires the feed routes behind session.Protect, as the app does.
func newFeedMux(api *feedAPI) http.Handler {
	h, sess := feedHandler(api)
	mux := http.NewServeMux()
	for pattern, handler := range h.Routes() {
		mux.Handle(pattern, sess.Protect(handler))
	}
	return mux
}

func getFeed(mux http.Handler, target string, mutate ...func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "tok-9"})
	for _, m := range mutate {
		m(req)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestHandler_RoutesIsTheExactRoot(t *testing.T) {
	h, _ := feedHandler(newFeedAPI(t, pageOne))
	routes := h.Routes()
	if _, ok := routes["GET /{$}"]; !ok || len(routes) != 1 {
		t.Errorf("routes = %v, want only \"GET /{$}\"", routes)
	}
}

func TestHandler_FirstPageAnswersTheFullPage(t *testing.T) {
	api := newFeedAPI(t, pageOne)
	w := getFeed(newFeedMux(api), "/")

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	body := w.Body.String()
	if !strings.Contains(body, "<html") {
		t.Error("body has no <html>: not the full page")
	}
	first, second := strings.Index(body, "first post"), strings.Index(body, "second post")
	if first < 0 || second < 0 || first > second {
		t.Errorf("post order: first at %d, second at %d, want API order", first, second)
	}
	calls := api.Calls()
	if len(calls) != 1 || calls[0].Method != http.MethodGet || calls[0].Path != "/feed" {
		t.Fatalf("API calls = %+v, want one GET /feed", calls)
	}
	if calls[0].Authorization != "Bearer tok-9" {
		t.Errorf("Authorization = %q, want Bearer tok-9", calls[0].Authorization)
	}
	if q := api.rawQueries(); len(q) != 1 || q[0] != "" {
		t.Errorf("API query = %q, want none", q)
	}
}

func TestHandler_CursorReachesTheAPIDecodedOnce(t *testing.T) {
	cases := []struct {
		name, target, wantCursor string
		wantQuery                bool
	}{
		{"plain cursor", "/?cursor=abc", "abc", true},
		{"empty cursor is the first page", "/?cursor=", "", false},
		{"no query is the first page", "/", "", false},
		{"special characters", "/?cursor=a+b%2Fc%3D%26x", "a b/c=&x", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := newFeedAPI(t, pageOne)
			w := getFeed(newFeedMux(api), tc.target)
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			q, c := api.rawQueries(), api.seenCursors()
			if len(q) != 1 {
				t.Fatalf("API calls = %d, want 1", len(q))
			}
			if hasCursor := q[0] != ""; hasCursor != tc.wantQuery {
				t.Errorf("API query = %q, want cursor present = %v", q[0], tc.wantQuery)
			}
			if c[0] != tc.wantCursor {
				t.Errorf("API decoded cursor = %q, want %q", c[0], tc.wantCursor)
			}
		})
	}
}

func TestHandler_CursorRequestWithoutHXAnswersThePageOfThatPageOnly(t *testing.T) {
	api := newFeedAPI(t, `{"posts":[{"id":"9","text":"older post","author":{"id":"u1","username":"ana"},"created_at":"2020-01-01T10:00:00Z","like_count":0,"liked_by_me":false}],"next_cursor":null}`)
	w := getFeed(newFeedMux(api), "/?cursor=c1")

	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "<html") {
		t.Fatalf("status = %d, html = %v, want 200 with the full page", w.Code, strings.Contains(body, "<html"))
	}
	if !strings.Contains(body, "older post") {
		t.Error("page lacks the post of the cursor page")
	}
	if strings.Contains(body, "first post") {
		t.Error("page shows posts of another page")
	}
}

func TestHandler_BrowserIPReachesTheAPIAndForgedHeaderDoesNot(t *testing.T) {
	api := newFeedAPI(t, pageOne)
	getFeed(newFeedMux(api), "/", func(r *http.Request) {
		r.RemoteAddr = "203.0.113.7:5555"
		r.Header.Set("X-Forwarded-For", "6.6.6.6")
	})

	calls := api.Calls()
	if len(calls) != 1 {
		t.Fatalf("API calls = %d, want 1", len(calls))
	}
	if calls[0].ForwardedFor != "203.0.113.7" {
		t.Errorf("X-Forwarded-For at the API = %q, want 203.0.113.7", calls[0].ForwardedFor)
	}
}

func TestHandler_EmptyFeedShowsTheEmptyStateWithoutControl(t *testing.T) {
	w := getFeed(newFeedMux(newFeedAPI(t, emptyFeed)), "/")

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, `class="empty"`) {
		t.Error("no empty-state element")
	}
	if strings.Contains(body, "<article") || strings.Contains(body, "cursor=") {
		t.Error("empty feed rendered a post or a load-more control")
	}
}

func TestRouter_UnknownPathStillAnswersThe404Page(t *testing.T) {
	api := newFeedAPI(t, pageOne)
	h, sess := feedHandler(api)
	routes := app.Routes(ops.NewHandler())
	for pattern, handler := range h.Routes() {
		routes[pattern] = sess.Protect(handler)
	}
	server := httptest.NewServer(app.NewRouter(app.Deps{Logger: slog.New(slog.DiscardHandler), Routes: routes}))
	t.Cleanup(server.Close)

	req, _ := http.NewRequest(http.MethodGet, server.URL+"/x", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "tok-9"})
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET /x status = %d, want 404", resp.StatusCode)
	}
	if title := i18n.Default()["error.404.title"]; title == "" || !strings.Contains(string(body), title) {
		t.Errorf("GET /x body lacks the 404 title %q", title)
	}
	if strings.Contains(string(body), "first post") {
		t.Error("GET /x body shows feed posts")
	}
	if n := len(api.Calls()); n != 0 {
		t.Errorf("GET /x reached the feed API %d times, want 0", n)
	}
}

func hx(value string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set("HX-Request", value) }
}

func TestHandler_HTMXCursorRequestAnswersTheFragment(t *testing.T) {
	api := newFeedAPI(t, pageOne)
	w := getFeed(newFeedMux(api), "/?cursor=c0", hx("true"))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	body := w.Body.String()
	if strings.Contains(body, "<html") || strings.Contains(body, "topbar") {
		t.Error("fragment carries the layout (<html> or topbar)")
	}
	if n := strings.Count(body, "<article"); n != 2 {
		t.Errorf("articles = %d, want 2", n)
	}
	first, second := strings.Index(body, "first post"), strings.Index(body, "second post")
	if first < 0 || second < first {
		t.Errorf("post order: first at %d, second at %d, want API order", first, second)
	}
	open := body[strings.Index(body, "<article"):]
	open = open[:strings.Index(open, ">")]
	if !strings.Contains(open, `tabindex="-1"`) || !strings.Contains(open, "autofocus") {
		t.Errorf("first article tag = %q, want tabindex=\"-1\" and autofocus", open)
	}
	if n := strings.Count(body, "autofocus"); n != 1 {
		t.Errorf("autofocus count = %d, want 1 (first article only)", n)
	}
	if !strings.Contains(body, `href="/?cursor=c1"`) || !strings.Contains(body, `hx-get="/?cursor=c1"`) {
		t.Error("fragment lacks the next load-more control for cursor c1")
	}
	if c := api.seenCursors(); len(c) != 1 || c[0] != "c0" {
		t.Errorf("API cursors = %q, want [c0]", c)
	}
}

func TestHandler_HTMXFragmentOfTheLastPageHasNoControl(t *testing.T) {
	api := newFeedAPI(t, `{"posts":[{"id":"9","text":"older post","author":{"id":"u1","username":"ana"},"created_at":"2020-01-01T10:00:00Z","like_count":0,"liked_by_me":false}],"next_cursor":null}`)
	w := getFeed(newFeedMux(api), "/?cursor=c1", hx("true"))

	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "older post") {
		t.Fatalf("status = %d, want 200 with the post", w.Code)
	}
	if strings.Contains(body, "load-more") || strings.Contains(body, "cursor=") {
		t.Error("last-page fragment renders a load-more control")
	}
}

func TestHandler_HTMXWithoutCursorAnswersTheFullPage(t *testing.T) {
	for _, target := range []string{"/", "/?cursor="} {
		t.Run(target, func(t *testing.T) {
			w := getFeed(newFeedMux(newFeedAPI(t, pageOne)), target, hx("true"))
			if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<html") {
				t.Errorf("status = %d, html = %v, want 200 with the full page", w.Code, strings.Contains(w.Body.String(), "<html"))
			}
		})
	}
}

func TestHandler_OnlyExactTrueHXRequestAnswersTheFragment(t *testing.T) {
	for _, value := range []string{"false", "", "True", "TRUE", "1", "yes", "true "} {
		t.Run("HX-Request="+value, func(t *testing.T) {
			w := getFeed(newFeedMux(newFeedAPI(t, pageOne)), "/?cursor=c0", hx(value))
			if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<html") {
				t.Errorf("status = %d, html = %v, want 200 with the full page", w.Code, strings.Contains(w.Body.String(), "<html"))
			}
		})
	}
}

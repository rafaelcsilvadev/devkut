package feed_test

import (
	"bytes"
	"context"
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

func TestHandler_RoutesAreTheExactRootAndPostCreate(t *testing.T) {
	h, _ := feedHandler(newFeedAPI(t, pageOne))
	routes := h.Routes()
	_, hasRoot := routes["GET /{$}"]
	_, hasCreate := routes["POST /posts"]
	if !hasRoot || !hasCreate || len(routes) != 2 {
		t.Errorf("routes = %v, want only \"GET /{$}\" and \"POST /posts\"", routes)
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

// failingAPI answers every call with the given status and body.
func failingAPI(t *testing.T, status int, body string) *feedAPI {
	t.Helper()
	f := &feedAPI{}
	f.FakeAPI = testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})
	return f
}

func apiError(code string) string {
	return `{"error":{"code":"` + code + `","message":"api text"}}`
}

func expiredSessionCookie(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == cookieName {
			if c.MaxAge >= 0 || c.Value != "" {
				t.Errorf("session cookie = %+v, want expired", c)
			}
			return
		}
	}
	t.Error("no Set-Cookie for the session cookie")
}

func TestHandler_API401EndsTheSession(t *testing.T) {
	t.Run("plain request redirects to login", func(t *testing.T) {
		w := getFeed(newFeedMux(failingAPI(t, http.StatusUnauthorized, apiError("unauthorized"))), "/")
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
			t.Errorf("status = %d, Location = %q, want 303 to /login", w.Code, w.Header().Get("Location"))
		}
		expiredSessionCookie(t, w)
	})
	t.Run("htmx request answers HX-Redirect", func(t *testing.T) {
		w := getFeed(newFeedMux(failingAPI(t, http.StatusUnauthorized, apiError("unauthorized"))), "/?cursor=c1", hx("true"))
		if w.Code != http.StatusOK || w.Header().Get("HX-Redirect") != "/login" {
			t.Errorf("status = %d, HX-Redirect = %q, want 200 with /login", w.Code, w.Header().Get("HX-Redirect"))
		}
		expiredSessionCookie(t, w)
	})
}

func TestHandler_InvalidCursorGoesBackToTheFirstPage(t *testing.T) {
	t.Run("plain request redirects to the root", func(t *testing.T) {
		w := getFeed(newFeedMux(failingAPI(t, http.StatusBadRequest, apiError("invalid_cursor"))), "/?cursor=bad")
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
			t.Errorf("status = %d, Location = %q, want 303 to /", w.Code, w.Header().Get("Location"))
		}
		if len(w.Result().Cookies()) != 0 {
			t.Errorf("Set-Cookie = %v, want the session kept", w.Result().Cookies())
		}
	})
	t.Run("htmx request answers HX-Redirect", func(t *testing.T) {
		w := getFeed(newFeedMux(failingAPI(t, http.StatusBadRequest, apiError("invalid_cursor"))), "/?cursor=bad", hx("true"))
		if w.Code != http.StatusOK || w.Header().Get("HX-Redirect") != "/" {
			t.Errorf("status = %d, HX-Redirect = %q, want 200 with /", w.Code, w.Header().Get("HX-Redirect"))
		}
		if len(w.Result().Cookies()) != 0 {
			t.Errorf("Set-Cookie = %v, want the session kept", w.Result().Cookies())
		}
	})
}

func TestHandler_OtherBadRequestsDoNotRedirect(t *testing.T) {
	cases := map[string]string{
		"bad_request code":      apiError("bad_request"),
		"400 without the shape": "not json at all",
	}
	for name, body := range cases {
		for _, htmx := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				mutate := []func(*http.Request){}
				if htmx {
					mutate = append(mutate, hx("true"))
				}
				w := getFeed(newFeedMux(failingAPI(t, http.StatusBadRequest, body)), "/?cursor=c1", mutate...)
				if loc := w.Header().Get("Location"); loc != "" {
					t.Errorf("Location = %q, want none", loc)
				}
				if hr := w.Header().Get("HX-Redirect"); hr != "" {
					t.Errorf("HX-Redirect = %q, want none", hr)
				}
				if w.Code == http.StatusSeeOther {
					t.Errorf("status = %d, want no redirect", w.Code)
				}
			})
		}
	}
}

// muxWithTimeout wires the feed like newFeedMux but with a short API timeout.
func muxWithTimeout(api *feedAPI, timeout time.Duration) http.Handler {
	sess := session.New(session.Config{})
	h := feed.NewHandler(feed.NewModel(apiclient.New(api.URL(), timeout)), sess)
	mux := http.NewServeMux()
	for pattern, handler := range h.Routes() {
		mux.Handle(pattern, sess.Protect(handler))
	}
	return mux
}

// failureCases lists every API failure that must end in the 503 page or the
// retry alert, each with the mux that produces it.
func failureCases(t *testing.T) map[string]http.Handler {
	t.Helper()
	unreachable := newFeedAPI(t, pageOne)
	unreachable.Server.Close()
	slow := &feedAPI{}
	slow.FakeAPI = testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	})
	return map[string]http.Handler{
		"unreachable":         newFeedMux(unreachable),
		"slow":                muxWithTimeout(slow, 50*time.Millisecond),
		"api 500":             newFeedMux(failingAPI(t, http.StatusInternalServerError, apiError("internal"))),
		"api 429":             newFeedMux(failingAPI(t, http.StatusTooManyRequests, apiError("rate_limited"))),
		"api 400 bad_request": newFeedMux(failingAPI(t, http.StatusBadRequest, apiError("bad_request"))),
		"200 not json":        newFeedMux(failingAPI(t, http.StatusOK, "<html>oops</html>")),
	}
}

func TestHandler_FailuresAnswerThe503PageForPlainRequests(t *testing.T) {
	for name, mux := range failureCases(t) {
		t.Run(name, func(t *testing.T) {
			w := getFeed(mux, "/")
			if w.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503", w.Code)
			}
			body := w.Body.String()
			for _, key := range []string{"error.503.title", "error.503.message"} {
				if want := i18n.T(context.Background(), key); !strings.Contains(body, want) {
					t.Errorf("body lacks %q (%s)", want, key)
				}
			}
			if !strings.Contains(body, "<html") {
				t.Error("503 page is not in the base layout")
			}
			if strings.Contains(body, "api text") {
				t.Error("API message leaked into the page")
			}
		})
	}
}

func TestHandler_FailuresAnswerTheRetryAlertForHTMXLoadMore(t *testing.T) {
	for name, mux := range failureCases(t) {
		t.Run(name, func(t *testing.T) {
			w := getFeed(mux, "/?cursor=c%2F1", hx("true"))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			body := w.Body.String()
			if !strings.Contains(body, `role="alert"`) {
				t.Error("no role=alert in the answer")
			}
			if want := i18n.T(context.Background(), "feed.error.load_more"); !strings.Contains(body, want) {
				t.Errorf("alert text %q missing", want)
			}
			if !strings.Contains(body, `href="/?cursor=c%2F1"`) || !strings.Contains(body, `hx-get="/?cursor=c%2F1"`) {
				t.Error("retry link for the same cursor missing")
			}
			if strings.Contains(body, "<article") || strings.Contains(body, "<html") || strings.Contains(body, "topbar") {
				t.Error("answer carries an article or the layout")
			}
			if strings.Contains(body, "api text") {
				t.Error("API message leaked into the alert")
			}
		})
	}
}

func TestHandler_FailureIsLoggedWithoutTheToken(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	getFeed(newFeedMux(failingAPI(t, http.StatusInternalServerError, apiError("internal"))), "/")

	if logs.Len() == 0 {
		t.Fatal("failure was not logged")
	}
	if strings.Contains(logs.String(), "tok-9") {
		t.Errorf("log carries the token: %s", logs.String())
	}
}

package feed_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/tests/testutil"
)

const createdPostJSON = `{"id":"9","text":"hello world","author":{"id":"u1","username":"rafa"},"created_at":"2099-01-01T00:00:00Z","like_count":0,"liked_by_me":false}`

// newCreateAPI is a fake back-end that answers 201 with createdPostJSON.
func newCreateAPI(t *testing.T) *feedAPI {
	t.Helper()
	f := &feedAPI{}
	f.FakeAPI = testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, createdPostJSON)
	})
	return f
}

func postForm(mux http.Handler, body string, mutate ...func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/posts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "tok-9"})
	for _, m := range mutate {
		m(req)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func withHTMX(value string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set("HX-Request", value) }
}

func TestHandler_CreateWithHTMXAnswersTheFragment(t *testing.T) { // POST-02, POST-03
	api := newCreateAPI(t)
	body := url.Values{"text": {"  hello world \n"}}.Encode()
	w := postForm(newFeedMux(api), body, withHTMX("true"))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	html := w.Body.String()
	if strings.Contains(html, "<html") {
		t.Error("body has a document shell, want a fragment")
	}
	if !strings.HasPrefix(strings.TrimSpace(html), "<article") {
		t.Errorf("fragment does not start with the new post card: %.80q", html)
	}
	if !strings.Contains(html, "hello world") || !strings.Contains(html, "rafa") {
		t.Errorf("fragment lacks the new post text or author: %q", html)
	}
	calls := api.Calls()
	if len(calls) != 1 || calls[0].Method != http.MethodPost || calls[0].Path != "/posts" {
		t.Fatalf("API calls = %+v, want one POST /posts", calls)
	}
	if calls[0].Body != `{"text":"hello world"}` {
		t.Errorf("API body = %q, want the trimmed text", calls[0].Body)
	}
	if calls[0].Authorization != "Bearer tok-9" {
		t.Errorf("Authorization = %q, want Bearer tok-9", calls[0].Authorization)
	}
}

func TestHandler_CreateWithHTMXResetsTheComposerAndDeletesTheEmptyMessage(t *testing.T) { // POST-04
	w := postForm(newFeedMux(newCreateAPI(t)), "text=hello+world", withHTMX("true"))

	doc, err := html.Parse(strings.NewReader(w.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	composer := byID(doc, "composer")
	if composer == nil {
		t.Fatalf("answer has no #composer: %q", w.Body.String())
	}
	if oob, _ := testutil.Attr(composer, "hx-swap-oob"); oob != "outerHTML" {
		t.Errorf("composer hx-swap-oob = %q, want outerHTML", oob)
	}
	if got := testutil.TextContent(testutil.Find(composer, testutil.Class("counter"))); got != "280" {
		t.Errorf("counter = %q, want 280", got)
	}
	empty := byID(doc, "feed-empty")
	if empty == nil {
		t.Fatalf("answer has no #feed-empty: %q", w.Body.String())
	}
	if oob, _ := testutil.Attr(empty, "hx-swap-oob"); oob != "delete" {
		t.Errorf("feed-empty hx-swap-oob = %q, want delete", oob)
	}
}

func TestHandler_CreateWithoutHTMXRedirectsHome(t *testing.T) { // POST-05
	w := postForm(newFeedMux(newCreateAPI(t)), "text=hello+world")

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/" {
		t.Errorf("Location = %q, want /", loc)
	}
}

func TestHandler_CreateTreatsAnyHXRequestButTrueAsNoHTMX(t *testing.T) { // POST-05
	for _, value := range []string{"false", "True", "1", "TRUE"} {
		t.Run(value, func(t *testing.T) {
			w := postForm(newFeedMux(newCreateAPI(t)), "text=hello+world", withHTMX(value))
			if w.Code != http.StatusSeeOther {
				t.Errorf("status = %d, want 303", w.Code)
			}
			if loc := w.Header().Get("Location"); loc != "/" {
				t.Errorf("Location = %q, want /", loc)
			}
		})
	}
}

func TestHandler_CreateAnswersNeverCacheAnyOutcome(t *testing.T) { // POST-07
	cases := map[string][]func(*http.Request){
		"fragment": {withHTMX("true")},
		"redirect": nil,
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			w := postForm(newFeedMux(newCreateAPI(t)), "text=hello+world", mutate...)
			if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

func TestHandler_CreateErrorAnswersAreNeverCached(t *testing.T) { // POST-07
	oversized := "text=hello&pad=" + strings.Repeat("x", 64<<10)
	cases := map[string]struct {
		body   string
		mutate []func(*http.Request)
		status int
	}{
		"invalid text, htmx":  {"text=+", []func(*http.Request){withHTMX("true")}, http.StatusOK},
		"invalid text, plain": {"text=+", nil, http.StatusUnprocessableEntity},
		"body too large":      {oversized, nil, http.StatusRequestEntityTooLarge},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			w := postForm(newFeedMux(newCreateAPI(t)), c.body, c.mutate...)
			if w.Code != c.status {
				t.Fatalf("status = %d, want %d", w.Code, c.status)
			}
			if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

func TestHandler_CreateRejectsABodyAbove64KiBWithoutCallingTheAPI(t *testing.T) { // POST-19
	api := newCreateAPI(t)
	body := "text=hello&pad=" + strings.Repeat("x", 64<<10-len("text=hello&pad=")+1)
	if len(body) != 64<<10+1 {
		t.Fatalf("test body is %d bytes, want 65537", len(body))
	}
	w := postForm(newFeedMux(api), body, withHTMX("true"))

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", w.Code)
	}
	if !strings.Contains(w.Body.String(), "<html") {
		t.Error("413 answer is not the error page")
	}
	if n := len(api.Calls()); n != 0 {
		t.Errorf("API got %d calls, want 0", n)
	}
}

func TestHandler_CreateReadsABodyOfExactly64KiB(t *testing.T) { // POST-19
	api := newCreateAPI(t)
	body := "text=hello&pad=" + strings.Repeat("x", 64<<10-len("text=hello&pad="))
	if len(body) != 64<<10 {
		t.Fatalf("test body is %d bytes, want 65536", len(body))
	}
	w := postForm(newFeedMux(api), body, withHTMX("true"))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if n := len(api.Calls()); n != 1 {
		t.Errorf("API got %d calls, want 1", n)
	}
}

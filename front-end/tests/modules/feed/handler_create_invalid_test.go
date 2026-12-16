package feed_test

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"devkurt/front-end/tests/testutil"
)

// newComposeAPI answers GET /feed with pageOne and POST /posts with 201.
// feedStatus overrides the status of GET /feed when it is not 0.
func newComposeAPI(t *testing.T, feedStatus int) *feedAPI {
	t.Helper()
	f := &feedAPI{}
	f.FakeAPI = testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, createdPostJSON)
			return
		}
		if feedStatus != 0 {
			w.WriteHeader(feedStatus)
			_, _ = io.WriteString(w, `{"error":{"code":"internal","message":"boom"}}`)
			return
		}
		_, _ = io.WriteString(w, pageOne)
	})
	return f
}

func postCalls(api *feedAPI) int {
	n := 0
	for _, c := range api.Calls() {
		if c.Method == http.MethodPost {
			n++
		}
	}
	return n
}

func TestHandler_CreateInvalidTextNeverCallsPostsAPI(t *testing.T) { // POST-08, POST-09
	cases := map[string]string{
		"empty":      "",
		"whitespace": "  \n\t ",
		"281 runes":  strings.Repeat("a", 281),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			api := newComposeAPI(t, 0)
			postForm(newFeedMux(api), url.Values{"text": {text}}.Encode(), withHTMX("true"))
			if n := postCalls(api); n != 0 {
				t.Errorf("API got %d POST calls, want 0", n)
			}
		})
	}
}

func TestHandler_CreateInvalidTextWithHTMXAnswersTheComposer(t *testing.T) { // POST-11, POST-14
	cases := []struct{ name, text, want, typed string }{
		{"empty", "   ", "Escreva algo antes de publicar.", "   "},
		{"too long", strings.Repeat("é", 281), "O post pode ter no máximo 280 caracteres.", strings.Repeat("é", 281)},
		{"escaped", "<b>x</b>" + strings.Repeat("a", 280), "O post pode ter no máximo 280 caracteres.", "&lt;b&gt;x&lt;/b&gt;"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := postForm(newFeedMux(newComposeAPI(t, 0)), url.Values{"text": {c.text}}.Encode(), withHTMX("true"))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			if got := w.Header().Get("HX-Retarget"); got != "#composer" {
				t.Errorf("HX-Retarget = %q, want #composer", got)
			}
			if got := w.Header().Get("HX-Reswap"); got != "outerHTML" {
				t.Errorf("HX-Reswap = %q, want outerHTML", got)
			}
			html := w.Body.String()
			if strings.Contains(html, "<html") || !strings.Contains(html, `id="composer"`) {
				t.Errorf("body is not the composer fragment: %.120q", html)
			}
			if !strings.Contains(html, `data-error-for="text"`) || !strings.Contains(html, c.want) {
				t.Errorf("body lacks the error %q: %q", c.want, html)
			}
			if !strings.Contains(html, c.typed) {
				t.Errorf("body lacks the typed text %.40q", c.typed)
			}
			if strings.Contains(html, "<b>x</b>") {
				t.Error("typed HTML was not escaped")
			}
		})
	}
}

func TestHandler_CreateInvalidTextWithoutHTMXAnswersTheFullPage(t *testing.T) { // POST-12
	api := newComposeAPI(t, 0)
	w := postForm(newFeedMux(api), url.Values{"text": {"  "}}.Encode())

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", w.Code)
	}
	html := w.Body.String()
	for _, want := range []string{"<html", "first post", "Escreva algo antes de publicar.", `id="composer"`} {
		if !strings.Contains(html, want) {
			t.Errorf("body lacks %q", want)
		}
	}
	calls := api.Calls()
	if len(calls) != 1 || calls[0].Method != http.MethodGet || calls[0].Path != "/feed" {
		t.Errorf("API calls = %+v, want one GET /feed", calls)
	}
}

func TestHandler_CreateInvalidTextKeepsTheTypedTextInThePage(t *testing.T) { // POST-12, POST-14
	text := "<i>" + strings.Repeat("a", 280)
	w := postForm(newFeedMux(newComposeAPI(t, 0)), url.Values{"text": {text}}.Encode())

	html := w.Body.String()
	if !strings.Contains(html, "&lt;i&gt;"+strings.Repeat("a", 280)) {
		t.Error("page lacks the escaped typed text")
	}
	if !strings.Contains(html, "O post pode ter no máximo 280 caracteres.") {
		t.Error("page lacks the too long error")
	}
}

func TestHandler_CreateInvalidTextWhenTheFeedFailsAnswersThe503Page(t *testing.T) { // POST-12
	w := postForm(newFeedMux(newComposeAPI(t, http.StatusInternalServerError)), "text=")

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
	if !strings.Contains(w.Body.String(), "<html") {
		t.Error("503 answer is not the error page")
	}
}

func TestHandler_CreateNonFormBodyIsTreatedAsEmptyText(t *testing.T) { // POST-13
	api := newComposeAPI(t, 0)
	w := postForm(newFeedMux(api), `{"text":"hello"}`, withHTMX("true"), func(r *http.Request) {
		r.Header.Set("Content-Type", "application/json")
	})

	if !strings.Contains(w.Body.String(), "Escreva algo antes de publicar.") {
		t.Errorf("body lacks the empty error: %q", w.Body.String())
	}
	if n := postCalls(api); n != 0 {
		t.Errorf("API got %d POST calls, want 0", n)
	}
}

func TestHandler_CreateWithoutTextFieldIsTreatedAsEmptyText(t *testing.T) { // POST-13
	api := newComposeAPI(t, 0)
	w := postForm(newFeedMux(api), "other=hello", withHTMX("true"))

	if !strings.Contains(w.Body.String(), "Escreva algo antes de publicar.") {
		t.Errorf("body lacks the empty error: %q", w.Body.String())
	}
	if n := postCalls(api); n != 0 {
		t.Errorf("API got %d POST calls, want 0", n)
	}
}

func TestHandler_CreateAcceptsExactly280CodePoints(t *testing.T) { // POST-10
	api := newComposeAPI(t, 0)
	text := strings.Repeat("😀", 280)
	w := postForm(newFeedMux(api), url.Values{"text": {text}}.Encode(), withHTMX("true"))

	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "data-error-for=\"text\">O post") {
		t.Fatalf("status = %d, body = %.120q", w.Code, w.Body.String())
	}
	var body string
	for _, c := range api.Calls() {
		if c.Method == http.MethodPost {
			body = c.Body
		}
	}
	if body != `{"text":"`+text+`"}` {
		t.Errorf("API did not receive the 280 emoji text: %.60q", body)
	}
}

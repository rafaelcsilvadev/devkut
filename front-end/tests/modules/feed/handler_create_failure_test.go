package feed_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"devkurt/front-end/src/shared/i18n"
	"devkurt/front-end/tests/testutil"
)

// createFailureCases lists every create failure that is not a 401, each with
// the mux that produces it.
func createFailureCases(t *testing.T) map[string]http.Handler {
	t.Helper()
	unreachable := newFeedAPI(t, pageOne)
	unreachable.Server.Close()
	slow := &feedAPI{}
	slow.FakeAPI = testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	})
	return map[string]http.Handler{
		"unreachable": newFeedMux(unreachable),
		"slow":        muxWithTimeout(slow, 50*time.Millisecond),
		"api 422":     newFeedMux(failingAPI(t, http.StatusUnprocessableEntity, apiError("validation_error"))),
		"api 500":     newFeedMux(failingAPI(t, http.StatusInternalServerError, apiError("internal"))),
		"api 429":     newFeedMux(failingAPI(t, http.StatusTooManyRequests, apiError("rate_limited"))),
		"api 400":     newFeedMux(failingAPI(t, http.StatusBadRequest, apiError("bad_request"))),
	}
}

func TestHandler_CreateAPI401EndsTheSession(t *testing.T) { // POST-15
	mux := newFeedMux(failingAPI(t, http.StatusUnauthorized, apiError("unauthorized")))
	body := url.Values{"text": {"hello"}}.Encode()

	t.Run("plain form", func(t *testing.T) {
		w := postForm(mux, body)
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
			t.Errorf("status = %d, Location = %q, want 303 to /login", w.Code, w.Header().Get("Location"))
		}
		expiredSessionCookie(t, w)
	})
	t.Run("htmx", func(t *testing.T) {
		w := postForm(mux, body, withHTMX("true"))
		if w.Code != http.StatusOK || w.Header().Get("HX-Redirect") != "/login" {
			t.Errorf("status = %d, HX-Redirect = %q, want 200 with /login", w.Code, w.Header().Get("HX-Redirect"))
		}
		expiredSessionCookie(t, w)
	})
}

func TestHandler_CreateFailureWithHTMXAnswersTheComposerWithAnAlert(t *testing.T) { // POST-16
	alert := i18n.T(context.Background(), "post.alert.failed")
	typed := "<b>keep</b> me"
	for name, mux := range createFailureCases(t) {
		t.Run(name, func(t *testing.T) {
			w := postForm(mux, url.Values{"text": {typed}}.Encode(), withHTMX("true"))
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
			if !strings.Contains(html, `role="alert"`) || !strings.Contains(html, alert) {
				t.Errorf("body lacks the alert %q: %q", alert, html)
			}
			if !strings.Contains(html, "&lt;b&gt;keep&lt;/b&gt; me") {
				t.Errorf("body lacks the typed text: %q", html)
			}
			if strings.Contains(html, "api text") {
				t.Error("API message leaked into the composer")
			}
		})
	}
}

func TestHandler_CreateFailureWithoutHTMXAnswersThe503Page(t *testing.T) { // POST-17
	for name, mux := range createFailureCases(t) {
		t.Run(name, func(t *testing.T) {
			w := postForm(mux, "text=hello")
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
		})
	}
}

func TestHandler_CreateAPI422MessageIsNeverShown(t *testing.T) { // POST-18
	const message = "text must not be blank"
	mux := newFeedMux(failingAPI(t, http.StatusUnprocessableEntity,
		`{"error":{"code":"validation_error","message":"`+message+`"}}`))

	for name, mutate := range map[string][]func(*http.Request){"htmx": {withHTMX("true")}, "plain": nil} {
		t.Run(name, func(t *testing.T) {
			w := postForm(mux, "text=hello", mutate...)
			if strings.Contains(w.Body.String(), message) {
				t.Errorf("API message leaked into the body: %q", w.Body.String())
			}
		})
	}
}

func TestHandler_CreateFailureIsLoggedWithoutTokenOrText(t *testing.T) { // POST-16
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	postForm(newFeedMux(failingAPI(t, http.StatusInternalServerError, apiError("internal"))),
		"text=secret+words", withHTMX("true"))

	if logs.Len() == 0 {
		t.Fatal("failure was not logged")
	}
	for _, leaked := range []string{"tok-9", "secret words", "secret+words"} {
		if strings.Contains(logs.String(), leaked) {
			t.Errorf("log carries %q: %s", leaked, logs.String())
		}
	}
}

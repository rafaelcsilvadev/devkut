package likes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/i18n"
	"devkurt/front-end/src/shared/session"
	"devkurt/front-end/tests/testutil"
)

const apiMessage = "secret api text"

func failingAPI(t *testing.T, status int, code string) *testutil.FakeAPI {
	t.Helper()
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		testutil.WriteAPIError(w, status, code, apiMessage)
	})
}

// failureMuxes lists every API failure that is not a 401, with the mux that
// produces it.
func failureMuxes(t *testing.T) map[string]http.Handler {
	t.Helper()
	slow := testutil.NewFakeAPI(t, func(http.ResponseWriter, *http.Request) {
		time.Sleep(300 * time.Millisecond)
	})
	slowSess := session.New(session.Config{})
	slowHandler := likes.NewHandler(likes.NewModel(apiclient.New(slow.URL(), 50*time.Millisecond)), slowSess)
	slowMux := http.NewServeMux()
	for pattern, h := range slowHandler.Routes() {
		slowMux.Handle(pattern, slowSess.Protect(h))
	}
	return map[string]http.Handler{
		"api 404": likeMux(failingAPI(t, http.StatusNotFound, "not_found")),
		"api 429": likeMux(failingAPI(t, http.StatusTooManyRequests, "rate_limited")),
		"api 500": likeMux(failingAPI(t, http.StatusInternalServerError, "internal")),
		"timeout": slowMux,
	}
}

func expiredSession(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookie {
			if c.MaxAge >= 0 && c.Expires.After(time.Now()) {
				t.Errorf("session cookie not expired: %+v", c)
			}
			return
		}
	}
	t.Error("no Set-Cookie for the session cookie")
}

func TestHandler_API401EndsTheSession(t *testing.T) { // LIKE-19
	for _, action := range []string{"like", "unlike"} {
		mux := likeMux(failingAPI(t, http.StatusUnauthorized, "unauthorized"))
		t.Run(action+"/plain", func(t *testing.T) {
			w := postLike(mux, "/posts/"+postID+"/"+action)
			if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
				t.Errorf("status = %d, Location = %q, want 303 to /login", w.Code, w.Header().Get("Location"))
			}
			expiredSession(t, w)
		})
		t.Run(action+"/htmx", func(t *testing.T) {
			w := postLike(mux, "/posts/"+postID+"/"+action, htmx("true"))
			if w.Code != http.StatusOK || w.Header().Get("HX-Redirect") != "/login" {
				t.Errorf("status = %d, HX-Redirect = %q, want 200 with /login", w.Code, w.Header().Get("HX-Redirect"))
			}
			expiredSession(t, w)
		})
	}
}

func TestHandler_FailureWithHTMXIs503WithEmptyBody(t *testing.T) { // LIKE-20
	for name, mux := range failureMuxes(t) {
		t.Run(name, func(t *testing.T) {
			w := postLike(mux, "/posts/"+postID+"/like", htmx("true"))
			if w.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503", w.Code)
			}
			if w.Body.Len() != 0 {
				t.Errorf("body = %q, want empty", w.Body.String())
			}
			if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
			if v := w.Header().Get("HX-Redirect"); v != "" {
				t.Errorf("HX-Redirect = %q, want unset", v)
			}
		})
	}
}

func TestHandler_FailureWithoutHTMXAnswersThe503Page(t *testing.T) { // LIKE-21
	for name, mux := range failureMuxes(t) {
		t.Run(name, func(t *testing.T) {
			w := postLike(mux, "/posts/"+postID+"/unlike")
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
			if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

func TestHandler_APIMessageIsNeverShown(t *testing.T) { // LIKE-22
	for name, mux := range failureMuxes(t) {
		for reqName, mutate := range map[string][]func(*http.Request){"htmx": {htmx("true")}, "plain": nil} {
			t.Run(name+"/"+reqName, func(t *testing.T) {
				w := postLike(mux, "/posts/"+postID+"/like", mutate...)
				if strings.Contains(w.Body.String(), apiMessage) {
					t.Errorf("API message leaked into the body: %q", w.Body.String())
				}
				for k, v := range w.Header() {
					if strings.Contains(strings.Join(v, ","), apiMessage) {
						t.Errorf("API message leaked into header %s", k)
					}
				}
			})
		}
	}
}

func TestHandler_InvalidIDAnswersThe404PageWithoutCallingTheAPI(t *testing.T) { // LIKE-23
	ids := map[string]string{
		"text":              "not-a-uuid",
		"trailing char":     postID + "x",
		"35 characters":     postID[:35],
		"non-hex digit":     "7b0c1c52-0000-4000-8000-00000000000g",
		"wrong dash places": "7b0c1c520-000-4000-8000-000000000001",
	}
	for name, id := range ids {
		for _, action := range []string{"like", "unlike"} {
			for reqName, mutate := range map[string][]func(*http.Request){"htmx": {htmx("true")}, "plain": nil} {
				t.Run(name+"/"+action+"/"+reqName, func(t *testing.T) {
					api := okAPI(t)
					w := postLike(likeMux(api), "/posts/"+id+"/"+action, mutate...)
					if w.Code != http.StatusNotFound {
						t.Fatalf("status = %d, want 404", w.Code)
					}
					body := w.Body.String()
					for _, key := range []string{"error.404.title", "error.404.message"} {
						if want := i18n.T(context.Background(), key); !strings.Contains(body, want) {
							t.Errorf("body lacks %q (%s)", want, key)
						}
					}
					if !strings.Contains(body, "<html") {
						t.Error("404 page is not in the base layout")
					}
					if n := len(api.Calls()); n != 0 {
						t.Errorf("API calls = %d, want 0", n)
					}
				})
			}
		}
	}
}

func TestHandler_NoHTMXAnswerIsA3xx(t *testing.T) { // LIKE-20
	muxes := failureMuxes(t)
	muxes["api 401"] = likeMux(failingAPI(t, http.StatusUnauthorized, "unauthorized"))
	muxes["ok"] = likeMux(okAPI(t))
	muxes["invalid id"] = likeMux(okAPI(t))
	for name, mux := range muxes {
		t.Run(name, func(t *testing.T) {
			id := postID
			if name == "invalid id" {
				id = "bad"
			}
			w := postLike(mux, "/posts/"+id+"/like", htmx("true"))
			if w.Code >= 300 && w.Code < 400 {
				t.Errorf("status = %d, want no 3xx for an htmx request", w.Code)
			}
		})
	}
}

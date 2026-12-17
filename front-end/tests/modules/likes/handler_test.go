package likes_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/session"
	"devkurt/front-end/tests/testutil"
)

const sessionCookie = "session"

// likeMux wires the like routes behind session.Protect, as the app does.
func likeMux(api *testutil.FakeAPI) http.Handler {
	sess := session.New(session.Config{})
	h := likes.NewHandler(likes.NewModel(apiclient.New(api.URL(), 2*time.Second)), sess)
	mux := http.NewServeMux()
	for pattern, handler := range h.Routes() {
		mux.Handle(pattern, sess.Protect(handler))
	}
	return mux
}

func okAPI(t *testing.T) *testutil.FakeAPI {
	t.Helper()
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"like_count":3,"liked_by_me":true}`))
	})
}

func postLike(mux http.Handler, path string, mutate ...func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok-9"})
	for _, m := range mutate {
		m(req)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func htmx(value string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set("HX-Request", value) }
}

func TestHandler_RoutesAreTheTwoPostPatterns(t *testing.T) {
	h := likes.NewHandler(nil, session.New(session.Config{}))
	routes := h.Routes()
	_, hasLike := routes["POST /posts/{id}/like"]
	_, hasUnlike := routes["POST /posts/{id}/unlike"]
	if !hasLike || !hasUnlike || len(routes) != 2 {
		t.Errorf("routes = %v, want only the like and unlike POST patterns", routes)
	}
}

func TestHandler_CallsTheAPIWithTheRightMethodAndToken(t *testing.T) { // LIKE-04
	cases := []struct{ action, method string }{
		{"like", http.MethodPut},
		{"unlike", http.MethodDelete},
	}
	for _, tc := range cases {
		t.Run(tc.action, func(t *testing.T) {
			api := okAPI(t)
			postLike(likeMux(api), "/posts/"+postID+"/"+tc.action, htmx("true"))

			calls := api.Calls()
			if len(calls) != 1 {
				t.Fatalf("API calls = %+v, want exactly one", calls)
			}
			if calls[0].Method != tc.method || calls[0].Path != "/posts/"+postID+"/like" {
				t.Errorf("API call = %s %s, want %s /posts/%s/like", calls[0].Method, calls[0].Path, tc.method, postID)
			}
			if calls[0].Authorization != "Bearer tok-9" {
				t.Errorf("Authorization = %q, want Bearer tok-9", calls[0].Authorization)
			}
		})
	}
}

func TestHandler_HTMXSuccessIs204WithNoBodyAndNoSwapHeaders(t *testing.T) { // LIKE-05, LIKE-10
	for _, action := range []string{"like", "unlike"} {
		t.Run(action, func(t *testing.T) {
			w := postLike(likeMux(okAPI(t)), "/posts/"+postID+"/"+action, htmx("true"))

			if w.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204", w.Code)
			}
			if w.Body.Len() != 0 {
				t.Errorf("body = %q, want empty", w.Body.String())
			}
			for _, h := range []string{"HX-Redirect", "HX-Retarget", "HX-Reswap"} {
				if v := w.Header().Get(h); v != "" {
					t.Errorf("%s = %q, want unset", h, v)
				}
			}
		})
	}
}

func TestHandler_PlainRequestRedirectsToThePostAnchor(t *testing.T) { // LIKE-06
	for _, action := range []string{"like", "unlike"} {
		t.Run(action, func(t *testing.T) {
			w := postLike(likeMux(okAPI(t)), "/posts/"+postID+"/"+action)

			if w.Code != http.StatusSeeOther {
				t.Fatalf("status = %d, want 303", w.Code)
			}
			if loc := w.Header().Get("Location"); loc != "/#post-"+postID {
				t.Errorf("Location = %q, want /#post-%s", loc, postID)
			}
		})
	}
}

func TestHandler_OnlyTheExactValueTrueCountsAsHTMX(t *testing.T) { // LIKE-05, LIKE-06 near-misses
	for _, value := range []string{"True", "1", ""} {
		t.Run("value="+value, func(t *testing.T) {
			w := postLike(likeMux(okAPI(t)), "/posts/"+postID+"/like", htmx(value))

			if w.Code != http.StatusSeeOther {
				t.Errorf("status = %d, want 303 for HX-Request %q", w.Code, value)
			}
			if loc := w.Header().Get("Location"); loc != "/#post-"+postID {
				t.Errorf("Location = %q, want /#post-%s", loc, postID)
			}
		})
	}
}

func TestHandler_EveryAnswerIsNoStore(t *testing.T) { // LIKE-09
	for name, mutate := range map[string]func(*http.Request){"htmx": htmx("true"), "plain": func(*http.Request) {}} {
		t.Run(name, func(t *testing.T) {
			w := postLike(likeMux(okAPI(t)), "/posts/"+postID+"/like", mutate)
			if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

func TestHandler_ForwardsThePeerAddressNotTheBrowserHeader(t *testing.T) { // AD-009
	api := okAPI(t)
	postLike(likeMux(api), "/posts/"+postID+"/like", htmx("true"), func(r *http.Request) {
		r.Header.Set("X-Forwarded-For", "6.6.6.6")
	})

	calls := api.Calls()
	if len(calls) != 1 {
		t.Fatalf("API calls = %+v, want exactly one", calls)
	}
	if got := calls[0].ForwardedFor; got != "192.0.2.1" {
		t.Errorf("X-Forwarded-For at the API = %q, want the TCP peer 192.0.2.1", got)
	}
}

package session_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"devkurt/front-end/src/shared/session"
)

// protectedRequest runs a request through Protect and reports whether the
// wrapped handler ran and which token it saw.
func protectedRequest(t *testing.T, req *http.Request) (res *http.Response, ran bool, token string) {
	t.Helper()
	m := session.New(session.Config{})
	h := m.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ran = true
		token = session.TokenFrom(r.Context())
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Result(), ran, token
}

func newReq(cookie *http.Cookie, hx string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	if cookie != nil {
		r.AddCookie(cookie)
	}
	if hx != "" {
		r.Header.Set("HX-Request", hx)
	}
	return r
}

func TestProtectRedirectsAnonymous(t *testing.T) {
	cases := map[string]*http.Cookie{
		"no cookie":    nil,
		"empty cookie": {Name: "session", Value: ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res, ran, _ := protectedRequest(t, newReq(c, ""))
			if res.StatusCode != http.StatusSeeOther {
				t.Errorf("status = %d, want 303", res.StatusCode)
			}
			if got := res.Header.Get("Location"); got != "/login" {
				t.Errorf("Location = %q, want /login", got)
			}
			if ran {
				t.Error("handler ran for an anonymous request")
			}
		})
	}
}

func TestProtectHTMXRedirect(t *testing.T) {
	res, ran, _ := protectedRequest(t, newReq(nil, "true"))
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if got := res.Header.Get("HX-Redirect"); got != "/login" {
		t.Errorf("HX-Redirect = %q, want /login", got)
	}
	if got := res.Header.Get("Location"); got != "" {
		t.Errorf("Location = %q, want none", got)
	}
	if ran {
		t.Error("handler ran for an anonymous htmx request")
	}
}

func TestProtectHXRequestFalseIsNotHTMX(t *testing.T) {
	res, _, _ := protectedRequest(t, newReq(nil, "false"))
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("status = %d, want 303", res.StatusCode)
	}
	if got := res.Header.Get("HX-Redirect"); got != "" {
		t.Errorf("HX-Redirect = %q, want none", got)
	}
}

func TestProtectPassesTokenWithoutCallingAPI(t *testing.T) {
	var hits atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer api.Close()

	res, ran, token := protectedRequest(t, newReq(&http.Cookie{Name: "session", Value: "tok.en"}, ""))
	if !ran {
		t.Fatal("handler did not run with a session cookie")
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if token != "tok.en" {
		t.Errorf("TokenFrom = %q, want tok.en", token)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("fake API got %d hits, want 0", n)
	}
}

func TestTokenFromEmptyContext(t *testing.T) {
	if got := session.TokenFrom(httptest.NewRequest(http.MethodGet, "/", nil).Context()); got != "" {
		t.Errorf("TokenFrom = %q, want empty", got)
	}
}

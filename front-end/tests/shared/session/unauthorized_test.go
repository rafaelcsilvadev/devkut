package session_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"devkurt/front-end/src/shared/session"
)

func unauthorized(t *testing.T, hx string) *http.Response {
	t.Helper()
	w := httptest.NewRecorder()
	session.New(session.Config{}).Unauthorized(w, newReq(&http.Cookie{Name: "session", Value: "stale"}, hx))
	return w.Result()
}

func assertExpiredSessionCookie(t *testing.T, res *http.Response) {
	t.Helper()
	for _, c := range res.Cookies() {
		if c.Name == "session" {
			if c.Value != "" || c.MaxAge != -1 {
				t.Errorf("cookie = value %q MaxAge %d, want empty and expired", c.Value, c.MaxAge)
			}
			return
		}
	}
	t.Fatal("no session cookie in the response")
}

func TestUnauthorizedPlainRequest(t *testing.T) {
	res := unauthorized(t, "")
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("status = %d, want 303", res.StatusCode)
	}
	if got := res.Header.Get("Location"); got != "/login" {
		t.Errorf("Location = %q, want /login", got)
	}
	assertExpiredSessionCookie(t, res)
}

func TestUnauthorizedHTMXRequest(t *testing.T) {
	res := unauthorized(t, "true")
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if got := res.Header.Get("HX-Redirect"); got != "/login" {
		t.Errorf("HX-Redirect = %q, want /login", got)
	}
	if got := res.Header.Get("Location"); got != "" {
		t.Errorf("Location = %q, want none", got)
	}
	assertExpiredSessionCookie(t, res)
}

package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func postLogout(t *testing.T, withCookie bool) (*httptest.ResponseRecorder, int) {
	t.Helper()
	api := tokenAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	if withCookie {
		req.AddCookie(&http.Cookie{Name: "session", Value: "tok-123"})
	}
	w := httptest.NewRecorder()
	newAuthMux(t, api).ServeHTTP(w, req)
	return w, len(api.Calls())
}

func TestLogoutClearsCookieAndRedirectsToLogin(t *testing.T) {
	for _, withCookie := range []bool{true, false} {
		w, calls := postLogout(t, withCookie)

		if w.Code != http.StatusSeeOther {
			t.Fatalf("cookie=%v status = %d, want 303", withCookie, w.Code)
		}
		if loc := w.Header().Get("Location"); loc != "/login" {
			t.Errorf("cookie=%v Location = %q, want /login", withCookie, loc)
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("cookie=%v cookies = %d, want 1", withCookie, len(cookies))
		}
		c := cookies[0]
		if c.Name != "session" || c.Value != "" || c.MaxAge >= 0 {
			t.Errorf("cookie=%v cookie = %+v, want expiring empty session", withCookie, c)
		}
		if calls != 0 {
			t.Errorf("cookie=%v API calls = %d, want 0", withCookie, calls)
		}
	}
}

func TestLogoutOtherMethodsAnswer405WithoutSetCookie(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		req := httptest.NewRequest(method, "/logout", nil)
		req.AddCookie(&http.Cookie{Name: "session", Value: "tok-123"})
		w := httptest.NewRecorder()
		newAuthMux(t, tokenAPI(t)).ServeHTTP(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s status = %d, want 405", method, w.Code)
		}
		if sc := w.Header().Values("Set-Cookie"); len(sc) != 0 {
			t.Errorf("%s Set-Cookie = %v, want none", method, sc)
		}
	}
}

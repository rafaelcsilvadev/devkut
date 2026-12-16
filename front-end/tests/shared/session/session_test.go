package session_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"devkurt/front-end/src/shared/session"
)

func setCookie(t *testing.T, secure bool, token string) (*http.Cookie, string) {
	t.Helper()
	w := httptest.NewRecorder()
	session.New(session.Config{Secure: secure}).Set(w, token)
	res := w.Result()
	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	return cookies[0], res.Header.Get("Set-Cookie")
}

func TestSet(t *testing.T) {
	c, _ := setCookie(t, false, "tok.en")
	if c.Name != "session" {
		t.Errorf("Name = %q, want session", c.Name)
	}
	if c.Value != "tok.en" {
		t.Errorf("Value = %q, want the token", c.Value)
	}
	if !c.HttpOnly {
		t.Error("HttpOnly = false")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", c.SameSite)
	}
	if c.Path != "/" {
		t.Errorf("Path = %q, want /", c.Path)
	}
	if c.MaxAge != 86400 {
		t.Errorf("MaxAge = %d, want 86400", c.MaxAge)
	}
	if c.Secure {
		t.Error("Secure = true by default")
	}
}

func TestSetSecure(t *testing.T) {
	c, _ := setCookie(t, true, "t")
	if !c.Secure {
		t.Error("Secure = false with Config{Secure: true}")
	}
}

func TestClear(t *testing.T) {
	w := httptest.NewRecorder()
	session.New(session.Config{}).Clear(w)
	res := w.Result()
	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != "session" || c.Path != "/" || !c.HttpOnly {
		t.Errorf("cookie = %+v, want name session, Path /, HttpOnly", c)
	}
	if c.Value != "" {
		t.Errorf("Value = %q, want empty", c.Value)
	}
	if h := res.Header.Get("Set-Cookie"); !strings.Contains(h, "Max-Age=0") {
		t.Errorf("Set-Cookie %q lacks Max-Age=0", h)
	}
}

func TestToken(t *testing.T) {
	tests := []struct {
		name   string
		cookie *http.Cookie
		want   string
		ok     bool
	}{
		{"no cookie", nil, "", false},
		{"empty value", &http.Cookie{Name: "session", Value: ""}, "", false},
		{"set cookie", &http.Cookie{Name: "session", Value: "abc"}, "abc", true},
		{"other cookie only", &http.Cookie{Name: "other", Value: "abc"}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.cookie != nil {
				r.AddCookie(tt.cookie)
			}
			got, ok := session.New(session.Config{}).Token(r)
			if got != tt.want || ok != tt.ok {
				t.Errorf("Token() = (%q, %v), want (%q, %v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}

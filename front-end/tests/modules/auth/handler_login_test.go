package auth_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/session"
	"devkurt/front-end/tests/testutil"
)

func validLogin() url.Values {
	return url.Values{"email": {"rafa@devkurt.io"}, "password": {"supersecret"}}
}

func tokenAPI(t *testing.T) *testutil.FakeAPI {
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"tok-123"}`))
	})
}

func newSecureAuthMux(t *testing.T, api *testutil.FakeAPI) http.Handler {
	t.Helper()
	client := apiclient.New(api.URL(), 2*time.Second)
	h := auth.NewHandler(auth.NewModel(client), session.New(session.Config{Secure: true}))
	mux := http.NewServeMux()
	for pattern, handler := range h.Routes() {
		mux.Handle(pattern, handler)
	}
	return mux
}

func get(mux http.Handler, path string, mutate ...func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, m := range mutate {
		m(req)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestLoginSuccessSetsCookieAndRedirects(t *testing.T) {
	api := tokenAPI(t)
	w := postForm(newAuthMux(t, api), "/login", validLogin())

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/" {
		t.Errorf("Location = %q, want /", loc)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != "session" || c.Value != "tok-123" {
		t.Errorf("cookie = %s=%s, want session=tok-123", c.Name, c.Value)
	}
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 86400 || c.Secure {
		t.Errorf("cookie attrs = %+v", c)
	}
	calls := api.Calls()
	if len(calls) != 1 || calls[0].Path != "/auth/login" {
		t.Fatalf("API calls = %+v, want one POST /auth/login", calls)
	}
	if want := `{"email":"rafa@devkurt.io","password":"supersecret"}`; calls[0].Body != want {
		t.Errorf("API body = %s, want %s", calls[0].Body, want)
	}
}

func TestLoginSendsTrimmedEmailAndUntouchedPassword(t *testing.T) {
	api := tokenAPI(t)
	form := url.Values{"email": {" rafa@devkurt.io "}, "password": {"   "}}
	w := postForm(newAuthMux(t, api), "/login", form)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	calls := api.Calls()
	if len(calls) != 1 {
		t.Fatalf("API calls = %d, want 1", len(calls))
	}
	if want := `{"email":"rafa@devkurt.io","password":"   "}`; calls[0].Body != want {
		t.Errorf("API body = %s, want %s", calls[0].Body, want)
	}
}

func TestLoginSecureCookie(t *testing.T) {
	w := postForm(newSecureAuthMux(t, tokenAPI(t)), "/login", validLogin())

	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure {
		t.Fatalf("cookies = %+v, want one Secure cookie", cookies)
	}
}

func TestLoginEmptyFieldsAnswer422WithoutCallingAPI(t *testing.T) {
	cases := []struct {
		name     string
		email    string
		password string
		want     []string
	}{
		{"empty email", "  ", "pw", []string{"Informe seu e-mail."}},
		{"empty password", "a@b.io", "", []string{"Informe sua senha."}},
		{"both empty", "", "", []string{"Informe seu e-mail.", "Informe sua senha."}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := tokenAPI(t)
			w := postForm(newAuthMux(t, api), "/login", url.Values{"email": {tc.email}, "password": {tc.password}})

			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422", w.Code)
			}
			for _, msg := range tc.want {
				if !strings.Contains(w.Body.String(), msg) {
					t.Errorf("body lacks %q", msg)
				}
			}
			if n := len(api.Calls()); n != 0 {
				t.Errorf("API hits = %d, want 0", n)
			}
		})
	}
}

func TestLoginInvalidCredentialsAnswer401WithOneAlert(t *testing.T) {
	bodies := map[string]string{}
	for _, msg := range []string{"unknown email", "wrong password"} {
		api := failingAPI(t, http.StatusUnauthorized, "invalid_credentials", msg)
		form := validLogin()
		form.Set("password", "PW-MARKER-9")
		w := postForm(newAuthMux(t, api), "/login", form)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
		if got := w.Header().Values("Set-Cookie"); len(got) != 0 {
			t.Errorf("Set-Cookie = %v, want none", got)
		}
		body := w.Body.String()
		if n := strings.Count(body, `role="alert"`); n != 1 {
			t.Errorf("alerts = %d, want 1", n)
		}
		if !strings.Contains(body, "E-mail ou senha inválidos.") {
			t.Errorf("body lacks the credentials alert")
		}
		if !strings.Contains(body, "rafa@devkurt.io") {
			t.Errorf("email not kept")
		}
		if strings.Contains(body, "PW-MARKER-9") || strings.Contains(body, msg) {
			t.Errorf("body leaks the password or the API message")
		}
		bodies[msg] = alertOf(body)
	}
	if bodies["unknown email"] != bodies["wrong password"] {
		t.Errorf("alerts differ: %q vs %q", bodies["unknown email"], bodies["wrong password"])
	}
}

func alertOf(body string) string {
	start := strings.Index(body, `role="alert"`)
	if start < 0 {
		return ""
	}
	end := strings.Index(body[start:], "</div>")
	return body[start : start+end]
}

func TestRateLimitedShowsRetryAfterSeconds(t *testing.T) {
	withHeader := testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		testutil.WriteAPIError(w, http.StatusTooManyRequests, "rate_limited", "slow")
	})
	withoutHeader := failingAPI(t, http.StatusTooManyRequests, "rate_limited", "slow")

	for _, path := range []string{"/login", "/register"} {
		form := validLogin()
		if path == "/register" {
			form = validRegister()
		}

		w := postForm(newAuthMux(t, withHeader), path, form)
		if w.Code != http.StatusTooManyRequests {
			t.Fatalf("%s status = %d, want 429", path, w.Code)
		}
		if !strings.Contains(w.Body.String(), "Tente de novo em 30 s.") {
			t.Errorf("%s body lacks the seconds alert: %s", path, alertOf(w.Body.String()))
		}

		w = postForm(newAuthMux(t, withoutHeader), path, form)
		if w.Code != http.StatusTooManyRequests {
			t.Fatalf("%s status = %d, want 429", path, w.Code)
		}
		body := w.Body.String()
		if !strings.Contains(body, "Tente de novo em instantes.") || strings.Contains(body, "%d") {
			t.Errorf("%s body lacks the no-seconds alert: %s", path, alertOf(body))
		}
	}
}

func TestLoginUnavailableAPIAnswers503Page(t *testing.T) {
	api := tokenAPI(t)
	mux := newAuthMux(t, api)
	api.Server.Close()

	w := postForm(mux, "/login", validLogin())

	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "Serviço indisponível") {
		t.Errorf("status = %d, want 503 page", w.Code)
	}
}

func TestLoginOtherAPIErrorsAnswer500Page(t *testing.T) {
	cases := map[string]*testutil.FakeAPI{
		"500":               failingAPI(t, http.StatusInternalServerError, "internal", "boom"),
		"401 other code":    failingAPI(t, http.StatusUnauthorized, "token_expired", "x"),
		"200 without token": testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{}`)) }),
	}
	for name, api := range cases {
		t.Run(name, func(t *testing.T) {
			w := postForm(newAuthMux(t, api), "/login", validLogin())

			if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "Algo deu errado") {
				t.Errorf("status = %d, want 500 page", w.Code)
			}
			if got := w.Header().Values("Set-Cookie"); len(got) != 0 {
				t.Errorf("Set-Cookie = %v, want none", got)
			}
		})
	}
}

func TestLoginPageToastAndRedirect(t *testing.T) {
	mux := newAuthMux(t, tokenAPI(t))

	w := get(mux, "/login?registered=1")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Conta criada. Entre para continuar.") {
		t.Errorf("registered=1: status %d, toast missing", w.Code)
	}

	for _, path := range []string{"/login?registered=0", "/login?registered=yes", "/login?registered=", "/login?registered=10", "/login?registered=1x"} {
		w = get(mux, path)
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "Conta criada") {
			t.Errorf("%s: status %d or toast present, want no toast", path, w.Code)
		}
	}

	w = get(mux, "/login")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "Conta criada") {
		t.Errorf("plain /login: status %d or toast present", w.Code)
	}

	w = get(mux, "/login", func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "session", Value: "t"}) })
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Errorf("signed in: status %d Location %q, want 303 /", w.Code, w.Header().Get("Location"))
	}
}

func TestLoginBodyCap(t *testing.T) {
	api := tokenAPI(t)
	mux := newAuthMux(t, api)
	pad := func(n int) url.Values {
		f := validLogin()
		f.Set("pad", strings.Repeat("a", n-len(f.Encode())-len("&pad=")))
		return f
	}

	w := postForm(mux, "/login", pad(maxFormBytes+1))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", w.Code)
	}
	if n := len(api.Calls()); n != 0 {
		t.Errorf("API hits = %d, want 0", n)
	}
}

func TestLoginForwardsPeerIP(t *testing.T) {
	api := tokenAPI(t)
	postForm(newAuthMux(t, api), "/login", validLogin(), func(r *http.Request) {
		r.Header.Set("X-Forwarded-For", "9.9.9.9")
	})

	calls := api.Calls()
	if len(calls) != 1 || calls[0].ForwardedFor != "203.0.113.7" {
		t.Errorf("API X-Forwarded-For = %+v, want 203.0.113.7", calls)
	}
}

func TestAuthPostWithNonFormContentTypeAnswers422WithoutCallingAPI(t *testing.T) {
	cases := []struct {
		path string
		want []string
	}{
		{"/login", []string{"Informe seu e-mail.", "Informe sua senha."}},
		{"/register", []string{"Use de 3 a 30 caracteres: letras sem acento, números ou _.", "Informe um e-mail válido.", "A senha deve ter pelo menos 8 caracteres e no máximo 72 bytes."}},
	}
	bodies := map[string]string{
		"application/json": `{"email":"rafa@devkurt.io","username":"rafa_01","password":"supersecret"}`,
		"text/plain":       "email=rafa%40devkurt.io&username=rafa_01&password=supersecret",
	}
	for _, tc := range cases {
		for contentType, body := range bodies {
			t.Run(tc.path+" "+contentType, func(t *testing.T) {
				api := tokenAPI(t)
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(body))
				req.Header.Set("Content-Type", contentType)
				w := httptest.NewRecorder()
				newAuthMux(t, api).ServeHTTP(w, req)

				if w.Code != http.StatusUnprocessableEntity {
					t.Fatalf("status = %d, want 422", w.Code)
				}
				for _, msg := range tc.want {
					if !strings.Contains(w.Body.String(), msg) {
						t.Errorf("body lacks %q", msg)
					}
				}
				if n := len(api.Calls()); n != 0 {
					t.Errorf("API hits = %d, want 0", n)
				}
			})
		}
	}
}

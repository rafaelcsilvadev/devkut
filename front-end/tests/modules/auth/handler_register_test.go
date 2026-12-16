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

const maxFormBytes = 64 << 10

// newAuthMux serves the auth handler routes against the fake API.
func newAuthMux(t *testing.T, api *testutil.FakeAPI) http.Handler {
	t.Helper()
	client := apiclient.New(api.URL(), 2*time.Second)
	h := auth.NewHandler(auth.NewModel(client), session.New(session.Config{}))
	mux := http.NewServeMux()
	for pattern, handler := range h.Routes() {
		mux.Handle(pattern, handler)
	}
	return mux
}

func postForm(mux http.Handler, path string, form url.Values, mutate ...func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = "203.0.113.7:5123"
	for _, m := range mutate {
		m(req)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func validRegister() url.Values {
	return url.Values{"username": {"rafa_01"}, "email": {"rafa@devkurt.io"}, "password": {"supersecret"}}
}

func createdAPI(t *testing.T) *testutil.FakeAPI {
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
}

func failingAPI(t *testing.T, status int, code, message string) *testutil.FakeAPI {
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.WriteAPIError(w, status, code, message)
	})
}

func TestRegisterSendsTrimmedFieldsAndUntouchedPassword(t *testing.T) {
	api := createdAPI(t)
	form := url.Values{"username": {"  rafa_01  "}, "email": {" rafa@devkurt.io "}, "password": {"  supersecret  "}}
	w := postForm(newAuthMux(t, api), "/register", form)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	calls := api.Calls()
	if len(calls) != 1 {
		t.Fatalf("API calls = %d, want 1", len(calls))
	}
	if want := `{"username":"rafa_01","email":"rafa@devkurt.io","password":"  supersecret  "}`; calls[0].Body != want {
		t.Errorf("API body = %s, want %s", calls[0].Body, want)
	}
}

func TestRegisterSuccessRedirectsToLogin(t *testing.T) {
	api := createdAPI(t)
	w := postForm(newAuthMux(t, api), "/register", validRegister())

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/login?registered=1" {
		t.Errorf("Location = %q, want /login?registered=1", loc)
	}
	if got := w.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("Set-Cookie = %v, want none", got)
	}
	calls := api.Calls()
	if len(calls) != 1 {
		t.Fatalf("API hits = %d, want 1", len(calls))
	}
	if calls[0].Method != http.MethodPost || calls[0].Path != "/auth/register" {
		t.Errorf("API call = %s %s, want POST /auth/register", calls[0].Method, calls[0].Path)
	}
	want := `{"username":"rafa_01","email":"rafa@devkurt.io","password":"supersecret"}`
	if calls[0].Body != want {
		t.Errorf("API body = %s, want %s", calls[0].Body, want)
	}
}

func TestRegisterInvalidFieldAnswers422WithoutCallingAPI(t *testing.T) {
	cases := []struct {
		name   string
		field  string
		value  string
		errMsg string
	}{
		{"username", "username", "ab", "Use de 3 a 30 caracteres: letras sem acento, números ou _."},
		{"email", "email", "not-an-email", "Informe um e-mail válido."},
		{"password", "password", "short", "A senha deve ter pelo menos 8 caracteres e no máximo 72 bytes."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := createdAPI(t)
			form := validRegister()
			form.Set(tc.field, tc.value)

			w := postForm(newAuthMux(t, api), "/register", form)

			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422", w.Code)
			}
			if !strings.Contains(w.Body.String(), tc.errMsg) {
				t.Errorf("body lacks %q", tc.errMsg)
			}
			if n := len(api.Calls()); n != 0 {
				t.Errorf("API hits = %d, want 0", n)
			}
		})
	}
}

func TestRegisterAPIConflictShowsTakenAlert(t *testing.T) {
	api := failingAPI(t, http.StatusConflict, "already_exists", "username taken")
	w := postForm(newAuthMux(t, api), "/register", validRegister())

	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", w.Code)
	}
	if !strings.Contains(w.Body.String(), `role="alert"`) || !strings.Contains(w.Body.String(), "Usuário ou e-mail já em uso.") {
		t.Errorf("body lacks the taken alert: %s", w.Body.String())
	}
}

func TestRegisterAPIValidationShowsGenericAlertWithoutAPIMessage(t *testing.T) {
	api := failingAPI(t, http.StatusUnprocessableEntity, "validation_failed", "SECRET-API-MESSAGE")
	w := postForm(newAuthMux(t, api), "/register", validRegister())

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "Confira os dados e tente de novo.") {
		t.Errorf("body lacks the generic alert")
	}
	if strings.Contains(body, "SECRET-API-MESSAGE") {
		t.Errorf("body leaks the API message")
	}
}

func TestRegisterUnexpectedAPIShapesAnswer500Page(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"409 empty error object": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":{}}`))
		},
		"409 plain text": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte("conflict"))
		},
	}
	for name, respond := range cases {
		t.Run(name, func(t *testing.T) {
			api := testutil.NewFakeAPI(t, respond)
			w := postForm(newAuthMux(t, api), "/register", validRegister())

			if w.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500", w.Code)
			}
			if !strings.Contains(w.Body.String(), "Algo deu errado") {
				t.Errorf("body lacks the 500 page title")
			}
		})
	}
}

func TestRegisterUnavailableAPIAnswers503Page(t *testing.T) {
	api := createdAPI(t)
	mux := newAuthMux(t, api)
	api.Server.Close()

	w := postForm(mux, "/register", validRegister())

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Serviço indisponível") {
		t.Errorf("body lacks the 503 page title")
	}
}

func TestRegisterRerenderKeepsUsernameAndEmailNeverPassword(t *testing.T) {
	cases := map[string]*testutil.FakeAPI{
		"web validation": createdAPI(t),
		"api conflict":   failingAPI(t, http.StatusConflict, "already_exists", "taken"),
	}
	for name, api := range cases {
		t.Run(name, func(t *testing.T) {
			form := validRegister()
			form.Set("password", "PW-MARKER-9")
			if name == "web validation" {
				form.Set("username", "x y")
			}
			w := postForm(newAuthMux(t, api), "/register", form)

			body := w.Body.String()
			if !strings.Contains(body, `value="rafa@devkurt.io"`) {
				t.Errorf("email value not kept")
			}
			if name == "api conflict" && !strings.Contains(body, `value="rafa_01"`) {
				t.Errorf("username value not kept")
			}
			if name == "web validation" && !strings.Contains(body, `value="x y"`) {
				t.Errorf("invalid username value not kept")
			}
			if strings.Contains(body, "PW-MARKER-9") {
				t.Errorf("password echoed in the body")
			}
		})
	}
}

// formOfSize builds a valid register form body of exactly size bytes.
func formOfSize(size int) string {
	base := "username=rafa_01&email=rafa%40devkurt.io&password=supersecret&pad="
	return base + strings.Repeat("a", size-len(base))
}

func postRaw(mux http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestRegisterBodyLimitIs64KiB(t *testing.T) {
	t.Run("exactly 64 KiB is read", func(t *testing.T) {
		api := createdAPI(t)
		w := postRaw(newAuthMux(t, api), "/register", formOfSize(maxFormBytes))

		if w.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, want 303", w.Code)
		}
		if n := len(api.Calls()); n != 1 {
			t.Errorf("API hits = %d, want 1", n)
		}
	})
	t.Run("64 KiB + 1 byte answers the 413 page", func(t *testing.T) {
		api := createdAPI(t)
		w := postRaw(newAuthMux(t, api), "/register", formOfSize(maxFormBytes+1))

		if w.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413", w.Code)
		}
		if !strings.Contains(w.Body.String(), "Conteúdo muito grande") {
			t.Errorf("body lacks the 413 page title")
		}
		if n := len(api.Calls()); n != 0 {
			t.Errorf("API hits = %d, want 0", n)
		}
	})
}

func TestRegisterPage(t *testing.T) {
	t.Run("anonymous GET renders the form", func(t *testing.T) {
		mux := newAuthMux(t, createdAPI(t))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/register", nil))

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", w.Code)
		}
		if !strings.Contains(w.Body.String(), `id="register-form"`) {
			t.Errorf("body lacks the register form")
		}
	})
	t.Run("GET with a session cookie redirects home", func(t *testing.T) {
		mux := newAuthMux(t, createdAPI(t))
		req := httptest.NewRequest(http.MethodGet, "/register", nil)
		req.AddCookie(&http.Cookie{Name: "session", Value: "tok"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)

		if w.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, want 303", w.Code)
		}
		if loc := w.Header().Get("Location"); loc != "/" {
			t.Errorf("Location = %q, want /", loc)
		}
	})
}

func TestRegisterForwardsPeerIPNotBrowserHeader(t *testing.T) {
	api := createdAPI(t)
	postForm(newAuthMux(t, api), "/register", validRegister(), func(r *http.Request) {
		r.Header.Set("X-Forwarded-For", "9.9.9.9")
	})

	calls := api.Calls()
	if len(calls) != 1 {
		t.Fatalf("API hits = %d, want 1", len(calls))
	}
	if got := calls[0].ForwardedFor; got != "203.0.113.7" {
		t.Errorf("API X-Forwarded-For = %q, want 203.0.113.7", got)
	}
}

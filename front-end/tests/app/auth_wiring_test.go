package app_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"devkurt/front-end/src/app"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/config"
	"devkurt/front-end/src/shared/session"
	"devkurt/front-end/tests/testutil"
)

const (
	testPassword = "s3cret-pass-word"
	testToken    = "tok-abc-123-secret"
)

// syncBuffer is a bytes.Buffer safe for the server goroutines and the test.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func captureLogs(t *testing.T) *syncBuffer {
	t.Helper()
	buf := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

func authAPI(t *testing.T) *testutil.FakeAPI {
	t.Helper()
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/register":
			w.WriteHeader(http.StatusCreated)
		case "/auth/login":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"token":"`+testToken+`"}`)
		default:
			http.NotFound(w, r)
		}
	})
}

// startWeb runs the real app against apiURL and returns the web base URL.
func startWeb(t *testing.T, apiURL string, secure bool, opts ...app.Option) string {
	t.Helper()
	port := freePort(t)
	u, err := url.Parse(apiURL)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	cfg := config.Config{Port: port, APIURL: u, CookieSecure: secure}
	go func() { done <- app.Run(ctx, cfg, opts...) }()
	t.Cleanup(func() {
		cancel()
		waitDone(t, done)
	})
	waitHealthy(t, port)
	return "http://127.0.0.1:" + port
}

func noRedirectClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func slowAPI(t *testing.T) *testutil.FakeAPI {
	t.Helper()
	return testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(7 * time.Second):
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusCreated)
	})
}

// AUTH-27: the client Run uses carries apiclient.DefaultTimeout and cfg.APIURL.
func TestNewAuthClientUsesDefaultTimeoutAndAPIURL(t *testing.T) {
	t.Parallel()
	api := slowAPI(t)
	u, _ := url.Parse(api.URL())
	client := app.NewAuthClient(config.Config{APIURL: u})

	start := time.Now()
	err := client.Do(context.Background(), http.MethodPost, "/auth/register", "", nil, nil)
	elapsed := time.Since(start)

	if err == nil || !strings.Contains(err.Error(), apiclient.ErrUnavailable.Error()) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	if elapsed < apiclient.DefaultTimeout-200*time.Millisecond || elapsed > apiclient.DefaultTimeout+1500*time.Millisecond {
		t.Errorf("gave up after %v, want about %v", elapsed, apiclient.DefaultTimeout)
	}
	if len(api.Calls()) != 1 {
		t.Errorf("API hits = %d, want 1 (cfg.APIURL used)", len(api.Calls()))
	}
}

// AUTH-27: a slow API makes POST /login and POST /register answer the 503 page.
func TestSlowAPIAnswers503OnLoginAndRegister(t *testing.T) {
	t.Parallel()
	web := startWeb(t, slowAPI(t).URL(), false)

	cases := map[string]url.Values{
		"/login":    {"email": {"a@b.co"}, "password": {testPassword}},
		"/register": {"username": {"neo"}, "email": {"a@b.co"}, "password": {testPassword}},
	}
	for path, form := range cases {
		path, form := path, form
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			resp, err := http.PostForm(web+path, form)
			if err != nil {
				t.Fatal(err)
			}
			body := readBody(t, resp)
			if resp.StatusCode != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503", resp.StatusCode)
			}
			if !strings.Contains(body, "Serviço indisponível") || !strings.Contains(body, `lang="pt-BR"`) {
				t.Errorf("body is not the Portuguese error page: %q", body)
			}
		})
	}
}

// AUTH-12, AUTH-29: register → login → protected route → logout → redirect,
// the token appears only in the login Set-Cookie, and secrets stay out of logs.
func TestAuthFlowThroughRealStack(t *testing.T) {
	logs := captureLogs(t)
	api := authAPI(t)

	var m *session.Manager = session.New(session.Config{})
	stub := m.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "stub:"+session.TokenFrom(r.Context()))
	}))
	web := startWeb(t, api.URL(), false, app.WithRoutes(map[string]http.Handler{"GET /stub": stub}))

	jar, _ := cookiejar.New(nil)
	c := noRedirectClient()
	c.Jar = jar
	base, _ := url.Parse(web)

	// register
	resp, err := c.PostForm(web+"/register", url.Values{
		"username": {"neo"}, "email": {"neo@zion.io"}, "password": {testPassword},
	})
	if err != nil {
		t.Fatal(err)
	}
	regBody := readBody(t, resp)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login?registered=1" {
		t.Fatalf("register = %d %q, want 303 /login?registered=1", resp.StatusCode, resp.Header.Get("Location"))
	}

	// login
	resp, err = c.PostForm(web+"/login", url.Values{"email": {"neo@zion.io"}, "password": {testPassword}})
	if err != nil {
		t.Fatal(err)
	}
	loginBody := readBody(t, resp)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/" {
		t.Fatalf("login = %d %q, want 303 /", resp.StatusCode, resp.Header.Get("Location"))
	}
	setCookies := resp.Header.Values("Set-Cookie")
	if len(setCookies) != 1 || !strings.HasPrefix(setCookies[0], "session="+testToken+";") {
		t.Fatalf("login Set-Cookie = %v, want one session cookie with the token", setCookies)
	}
	if len(jar.Cookies(base)) != 1 {
		t.Fatalf("jar cookies = %v, want the session cookie", jar.Cookies(base))
	}

	// protected stub sees the token
	resp, err = c.Get(web + "/stub")
	if err != nil {
		t.Fatal(err)
	}
	stubBody := readBody(t, resp)
	if resp.StatusCode != http.StatusOK || stubBody != "stub:"+testToken {
		t.Fatalf("stub = %d %q, want 200 stub:<token>", resp.StatusCode, stubBody)
	}

	// logout
	resp, err = c.PostForm(web+"/logout", nil)
	if err != nil {
		t.Fatal(err)
	}
	logoutBody := readBody(t, resp)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
		t.Fatalf("logout = %d %q, want 303 /login", resp.StatusCode, resp.Header.Get("Location"))
	}

	// stub now redirects
	resp, err = c.Get(web + "/stub")
	if err != nil {
		t.Fatal(err)
	}
	readBody(t, resp)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login" {
		t.Fatalf("stub after logout = %d %q, want 303 /login", resp.StatusCode, resp.Header.Get("Location"))
	}

	// the token is in no body and no log; the password is in none either
	for name, text := range map[string]string{
		"register body": regBody, "login body": loginBody, "logout body": logoutBody, "logs": logs.String(),
	} {
		if strings.Contains(text, testToken) {
			t.Errorf("%s contains the token", name)
		}
		if strings.Contains(text, testPassword) {
			t.Errorf("%s contains the password", name)
		}
	}
	if got := api.Calls(); len(got) != 2 {
		t.Errorf("API hits = %d, want 2 (register, login)", len(got))
	}
}

// AUTH-27, AUTH-29: failed logins and registers leak neither password nor token.
func TestFailedAuthLeaksNoSecrets(t *testing.T) {
	logs := captureLogs(t)
	api := testutil.NewFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/login" {
			testutil.WriteAPIError(w, http.StatusUnauthorized, "invalid_credentials", "bad "+testPassword)
			return
		}
		testutil.WriteAPIError(w, http.StatusConflict, "already_exists", "taken "+testPassword)
	})
	web := startWeb(t, api.URL(), false)

	for path, form := range map[string]url.Values{
		"/login":    {"email": {"a@b.co"}, "password": {testPassword}},
		"/register": {"username": {"neo"}, "email": {"a@b.co"}, "password": {testPassword}},
	} {
		resp, err := http.PostForm(web+path, form)
		if err != nil {
			t.Fatal(err)
		}
		if body := readBody(t, resp); strings.Contains(body, testPassword) {
			t.Errorf("%s body contains the password", path)
		}
	}
	if strings.Contains(logs.String(), testPassword) {
		t.Error("logs contain the password")
	}
}

// AUTH-12: COOKIE_SECURE=true gives a Secure login cookie; unset gives none.
func TestLoginCookieSecureFollowsConfig(t *testing.T) {
	for _, secure := range []bool{true, false} {
		secure := secure
		t.Run(map[bool]string{true: "secure", false: "default"}[secure], func(t *testing.T) {
			web := startWeb(t, authAPI(t).URL(), secure)
			resp, err := noRedirectClient().PostForm(web+"/login", url.Values{
				"email": {"neo@zion.io"}, "password": {testPassword},
			})
			if err != nil {
				t.Fatal(err)
			}
			readBody(t, resp)
			cookies := resp.Cookies()
			if len(cookies) != 1 || cookies[0].Secure != secure {
				t.Fatalf("cookies = %v, want one with Secure=%v", cookies, secure)
			}
		})
	}
}

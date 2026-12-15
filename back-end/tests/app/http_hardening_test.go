package app_test

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"devkurt/back-end/src/app"
	"devkurt/back-end/src/shared/config"
)

func send(t *testing.T, method, url, body string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func errorCode(t *testing.T, resp *http.Response) string {
	t.Helper()
	var e struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&e); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	return e.Error.Code
}

func loginBody(email, password string) string {
	return `{"email":"` + email + `","password":"` + password + `"}`
}

// HTTP-01: the body limit is wired in front of the router.
func TestRunRejectsBodyOverOneMiBWith413(t *testing.T) {
	base := startApp(t)

	resp := send(t, "POST", base+"/auth/login", loginBody("big@example.com", strings.Repeat("a", 2<<20)), nil)
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("2 MiB login = %d, want 413", resp.StatusCode)
	}
	if got := errorCode(t, resp); got != "payload_too_large" {
		t.Fatalf("error code = %q, want payload_too_large", got)
	}
}

// HTTP-03, HTTP-04, HTTP-10: the real limiter is installed and logs stay clean.
func TestRunThrottlesLoginAndKeepsSecretsOutOfLogs(t *testing.T) {
	logs := captureLogs(t)
	base := startApp(t)

	const email = "throttled.user@example.com"
	const password = "Un1queSecretPw!"
	if code, body := do(t, "POST", base+"/auth/register", `{"username":"throttled","email":"`+email+`","password":"`+password+`"}`, ""); code != http.StatusCreated {
		t.Fatalf("register = %d %s", code, body)
	}

	resp := send(t, "POST", base+"/auth/login", loginBody(email, password), nil)
	var login struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&login); err != nil || login.Token == "" {
		t.Fatalf("login did not return a token: %v", err)
	}
	for i := 2; i <= 10; i++ {
		if r := send(t, "POST", base+"/auth/login", loginBody(email, "wrong-"+password), nil); r.StatusCode != http.StatusUnauthorized {
			t.Fatalf("login #%d = %d, want 401", i, r.StatusCode)
		}
	}

	last := send(t, "POST", base+"/auth/login", loginBody(email, password), nil)
	if last.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("login #11 = %d, want 429", last.StatusCode)
	}
	if secs, err := strconv.Atoi(last.Header.Get("Retry-After")); err != nil || secs < 1 {
		t.Fatalf("Retry-After = %q, want integer >= 1", last.Header.Get("Retry-After"))
	}

	out := logs.String()
	for _, secret := range []string{password, login.Token, email} {
		if strings.Contains(out, secret) {
			t.Fatalf("logs contain %q", secret)
		}
	}
	if !strings.Contains(out, `"msg":"login_failed"`) || !strings.Contains(out, `"msg":"rate_limited"`) {
		t.Fatalf("logs lack login_failed or rate_limited lines:\n%s", out)
	}
}

// HTTP-08, HTTP-09: headers and request id on every kind of response, same id in the log.
func TestRunSetsHeadersAndRequestIDOnEveryResponse(t *testing.T) {
	logs := captureLogs(t)
	base := startApp(t)
	idPattern := regexp.MustCompile(`^[0-9a-f]{32}$`)

	// An authenticated caller reaches the router, so unknown paths answer 404.
	token := loginToken(t, base, "headers") // uses 1 of 5 register allowances
	auth := map[string]string{"Authorization": "Bearer " + token}
	for i := 0; i < 4; i++ {
		send(t, "POST", base+"/auth/register", "{}", nil)
	}

	cases := []struct {
		name    string
		method  string
		path    string
		body    string
		headers map[string]string
		want    int
	}{
		{"200", "GET", "/healthz", "", nil, http.StatusOK},
		{"401", "GET", "/feed", "", nil, http.StatusUnauthorized},
		{"404", "GET", "/nope", "", auth, http.StatusNotFound},
		{"413", "POST", "/auth/login", loginBody("h@example.com", strings.Repeat("a", 2<<20)), nil, http.StatusRequestEntityTooLarge},
		{"429", "POST", "/auth/register", "{}", nil, http.StatusTooManyRequests},
	}
	for _, c := range cases {
		resp := send(t, c.method, base+c.path, c.body, c.headers)
		if resp.StatusCode != c.want {
			t.Fatalf("%s: status = %d, want %d", c.name, resp.StatusCode, c.want)
		}
		if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("%s: X-Content-Type-Options = %q, want nosniff", c.name, got)
		}
		if got := resp.Header.Get("Cache-Control"); got != "no-store" {
			t.Fatalf("%s: Cache-Control = %q, want no-store", c.name, got)
		}
		id := resp.Header.Get("X-Request-Id")
		if !idPattern.MatchString(id) {
			t.Fatalf("%s: X-Request-Id = %q, want 32 hex chars", c.name, id)
		}
		if !strings.Contains(logs.String(), `"request_id":"`+id+`"`) {
			t.Fatalf("%s: no request log line carries request_id %s", c.name, id)
		}
	}
}

// HTTP-11: localhost-only CORS is wired in front of the router.
func TestRunAppliesLocalhostCORS(t *testing.T) {
	base := startApp(t)
	preflight := func(origin string) *http.Response {
		return send(t, "OPTIONS", base+"/auth/login", "", map[string]string{
			"Origin":                         origin,
			"Access-Control-Request-Method":  "POST",
			"Access-Control-Request-Headers": "Content-Type",
		})
	}

	ok := preflight("http://localhost:3000")
	if ok.StatusCode != http.StatusNoContent {
		t.Fatalf("allowed preflight = %d, want 204", ok.StatusCode)
	}
	if got := ok.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("Allow-Origin = %q, want http://localhost:3000", got)
	}
	if got := ok.Header.Get("Access-Control-Allow-Methods"); got != "GET, POST, PUT, DELETE, OPTIONS" {
		t.Fatalf("Allow-Methods = %q", got)
	}

	bad := preflight("http://localhost.evil.com")
	if bad.StatusCode != http.StatusNoContent {
		t.Fatalf("disallowed preflight = %d, want 204", bad.StatusCode)
	}
	for k := range bad.Header {
		if strings.HasPrefix(k, "Access-Control-Allow-") {
			t.Fatalf("disallowed origin got %s", k)
		}
	}

	h := send(t, "GET", base+"/healthz", "", map[string]string{"Origin": "http://localhost:3000"})
	if got := h.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("/healthz Allow-Origin = %q, want http://localhost:3000", got)
	}
}

// HTTP-06: with TrustForwardedFor the right-most X-Forwarded-For entry is the client.
func TestRunKeysThrottlesOnRightMostForwardedIP(t *testing.T) {
	base := startAppCfg(t, func(c *config.Config) { c.TrustForwardedFor = true })
	xff := func(v string) map[string]string { return map[string]string{"X-Forwarded-For": v} }

	// Different spoofed left entries, same right-most: one shared register allowance.
	for i := 0; i < 5; i++ {
		resp := send(t, "POST", base+"/auth/register", "{}", xff("1.1.1."+strconv.Itoa(i)+", 9.9.9.9"))
		if resp.StatusCode == http.StatusTooManyRequests {
			t.Fatalf("register #%d throttled early", i+1)
		}
	}
	if resp := send(t, "POST", base+"/auth/register", "{}", xff("2.2.2.2, 9.9.9.9")); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("6th register behind 9.9.9.9 = %d, want 429", resp.StatusCode)
	}
	if resp := send(t, "POST", base+"/auth/register", "{}", xff("2.2.2.2, 8.8.8.8")); resp.StatusCode == http.StatusTooManyRequests {
		t.Fatal("register from 8.8.8.8 throttled by 9.9.9.9's counter")
	}

	// An attacker IP exhausting the login pair does not lock the same email out for another IP.
	const email = "victim@example.com"
	for i := 0; i < 10; i++ {
		send(t, "POST", base+"/auth/login", loginBody(email, "guess"), xff("7.7.7.7"))
	}
	if resp := send(t, "POST", base+"/auth/login", loginBody(email, "guess"), xff("7.7.7.7")); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("11th login from attacker IP = %d, want 429", resp.StatusCode)
	}
	if resp := send(t, "POST", base+"/auth/login", loginBody(email, "guess"), xff("6.6.6.6")); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("login from another IP = %d, want 401 (not throttled)", resp.StatusCode)
	}
}

// HTTP-02: app.Run serves with DefaultTimeouts, so a client that stalls the body
// has its connection closed by the server.
func TestRunClosesConnectionOfClientThatStallsTheBody(t *testing.T) {
	prev := app.DefaultTimeouts
	app.DefaultTimeouts.Read = 200 * time.Millisecond
	t.Cleanup(func() { app.DefaultTimeouts = prev })
	base := startApp(t)

	conn, err := net.Dial("tcp", strings.TrimPrefix(base, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("POST /auth/login HTTP/1.1\r\nHost: x\r\nContent-Length: 100\r\n\r\n")); err != nil {
		t.Fatal(err)
	}

	// The body never arrives: the server must close the connection on its own.
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, err = io.Copy(io.Discard, conn)
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		t.Fatal("connection still open after the Read timeout")
	}
}

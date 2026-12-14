package controller_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"devkurt/back-end/src/shared/httpx"
)

// captureLogs swaps the default slog handler for a buffer-backed JSON handler.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

func logLines(t *testing.T, buf *bytes.Buffer, msg string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

func withRequestID(h http.Handler) http.Handler { return httpx.RequestID()(h) }

const auditSecretEmail = "victim.secret@example.com"

// HTTP-10 AC4: a wrong password logs one login_failed line with request id and client IP.
func TestFailedLoginLogsOneWarnLineWithRequestIDAndClientIP(t *testing.T) {
	env := newThrottledMux(t, true)
	buf := captureLogs(t)

	rec := postFrom(withRequestID(env.mux), "/auth/login", loginBody(auditSecretEmail), ipA)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	lines := logLines(t, buf, "login_failed")
	if len(lines) != 1 {
		t.Fatalf("login_failed lines = %d, want 1; logs: %s", len(lines), buf.String())
	}
	if lines[0]["level"] != "WARN" {
		t.Fatalf("level = %v, want WARN", lines[0]["level"])
	}
	if got, want := lines[0]["request_id"], rec.Header().Get("X-Request-Id"); got != want || want == "" {
		t.Fatalf("request_id = %v, want %q", got, want)
	}
	if got := lines[0]["client_ip"]; got != "10.0.0.1" {
		t.Fatalf("client_ip = %v, want 10.0.0.1", got)
	}
}

// HTTP-10 AC5: a throttled request logs one rate_limited line with request id, route and client IP.
func TestThrottledRequestLogsOneWarnLineWithRequestIDRouteAndClientIP(t *testing.T) {
	env := newThrottledMux(t, true)
	h := withRequestID(env.mux)
	for i := 1; i <= 10; i++ {
		postFrom(h, "/auth/login", loginBody(auditSecretEmail), ipA)
	}
	buf := captureLogs(t)

	rec := postFrom(h, "/auth/login", loginBody(auditSecretEmail), ipA)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	lines := logLines(t, buf, "rate_limited")
	if len(lines) != 1 {
		t.Fatalf("rate_limited lines = %d, want 1; logs: %s", len(lines), buf.String())
	}
	if lines[0]["level"] != "WARN" {
		t.Fatalf("level = %v, want WARN", lines[0]["level"])
	}
	if got, want := lines[0]["request_id"], rec.Header().Get("X-Request-Id"); got != want || want == "" {
		t.Fatalf("request_id = %v, want %q", got, want)
	}
	if got := lines[0]["route"]; got != "/auth/login" {
		t.Fatalf("route = %v, want /auth/login", got)
	}
	if got := lines[0]["client_ip"]; got != "10.0.0.1" {
		t.Fatalf("client_ip = %v, want 10.0.0.1", got)
	}
	if n := len(logLines(t, buf, "login_failed")); n != 0 {
		t.Fatalf("throttled request wrote %d login_failed lines, want 0", n)
	}
}

// HTTP-10 AC5: register throttling logs the register route.
func TestThrottledRegisterLogsRegisterRoute(t *testing.T) {
	env := newThrottledMux(t, true)
	h := withRequestID(env.mux)
	for i := 1; i <= 5; i++ {
		postFrom(h, "/auth/register", registerBody(i), ipA)
	}
	buf := captureLogs(t)

	rec := postFrom(h, "/auth/register", registerBody(6), ipA)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	lines := logLines(t, buf, "rate_limited")
	if len(lines) != 1 || lines[0]["route"] != "/auth/register" {
		t.Fatalf("rate_limited lines = %v, want one with route /auth/register", lines)
	}
}

// HTTP-10: logs never contain the email, the password or a token.
func TestAuditLogsNeverContainEmailPasswordOrToken(t *testing.T) {
	env := newThrottledMux(t, true)
	h := withRequestID(env.mux)
	buf := captureLogs(t)
	for i := 1; i <= 11; i++ { // 10 failed logins, then one throttled
		postFrom(h, "/auth/login", loginBody(auditSecretEmail), ipA)
	}

	logs := buf.String()
	if !strings.Contains(logs, "login_failed") || !strings.Contains(logs, "rate_limited") {
		t.Fatalf("expected both audit lines in logs: %s", logs)
	}
	for _, secret := range []string{auditSecretEmail, "victim.secret", "wrongpass", "token", "Bearer"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("logs contain %q: %s", secret, logs)
		}
	}
}

// HTTP-10: a successful login and a validation error write no login_failed line.
func TestSuccessfulLoginAndValidationErrorWriteNoLoginFailedLine(t *testing.T) {
	env := newThrottledMux(t, true)
	h := withRequestID(env.mux)
	if rec := postFrom(h, "/auth/register", `{"username":"okuser","email":"ok@example.com","password":"s3cretpw"}`, ipA); rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want 201", rec.Code)
	}
	buf := captureLogs(t)

	ok := postFrom(h, "/auth/login", `{"email":"ok@example.com","password":"s3cretpw"}`, ipA)
	bad := postFrom(h, "/auth/login", `{not json`, ipA)

	if ok.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200", ok.Code)
	}
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("invalid body status = %d, want 400", bad.Code)
	}
	if n := len(logLines(t, buf, "login_failed")); n != 0 {
		t.Fatalf("login_failed lines = %d, want 0; logs: %s", n, buf.String())
	}
}

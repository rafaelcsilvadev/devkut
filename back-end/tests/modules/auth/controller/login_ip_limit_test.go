package controller_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/httpx"
	"devkurt/back-end/src/shared/ratelimit"
	"devkurt/back-end/tests/modules/auth/fakes"
)

func spraySpec(i int) string { return fmt.Sprintf("spray%d@example.com", i) }

// QAH-01 AC1-2: 31 logins from one IP with 31 emails give 30 x 401 then 429, and
// the 31st reaches neither hasher nor repository.
func TestLoginIsCappedPerIPAcrossDifferentEmails(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 1; i <= 30; i++ {
		if rec := postFrom(env.mux, "/auth/login", loginBody(spraySpec(i)), ipA); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i, rec.Code)
		}
	}
	before := env.service.Load()

	rec := postFrom(env.mux, "/auth/login", loginBody(spraySpec(31)), ipA)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("31st login: status = %d, want 429", rec.Code)
	}
	if got := errorCode(t, rec); got != "rate_limited" {
		t.Fatalf("code = %q, want rate_limited", got)
	}
	if got := rec.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("Retry-After = %q, want 60", got)
	}
	if after := env.service.Load(); after != before {
		t.Fatalf("hasher/repository calls went %d -> %d for a denied request", before, after)
	}
}

// QAH-01 AC3: a new window accepts the IP again; another IP is never affected.
func TestLoginIPCapResetsWithTheWindowAndIsPerIP(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 1; i <= 31; i++ {
		postFrom(env.mux, "/auth/login", loginBody(spraySpec(i)), ipA)
	}

	if rec := postFrom(env.mux, "/auth/login", loginBody(spraySpec(100)), ipB); rec.Code != http.StatusUnauthorized {
		t.Fatalf("other IP: status = %d, want 401", rec.Code)
	}

	*env.clock = env.clock.Add(time.Minute)
	if rec := postFrom(env.mux, "/auth/login", loginBody(spraySpec(101)), ipA); rec.Code != http.StatusUnauthorized {
		t.Fatalf("after the window: status = %d, want 401", rec.Code)
	}
}

// QAH-01 AC4: one email from one IP still hits 429 on the 11th request.
func TestLoginPairLimitIsKeptNextToTheIPCap(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 1; i <= 10; i++ {
		if rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i, rec.Code)
		}
	}

	if rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("11th login for one pair: status = %d, want 429", rec.Code)
	}
}

// Edge case: once the IP limiter rejects, the email+IP limiter is not consulted.
// IP cap 2 per minute, pair cap 3 per hour: three rejected calls must not use pair slots.
func TestPairLimiterIsNotConsultedAfterIPLimiterRejects(t *testing.T) {
	calls := &atomic.Int64{}
	svc, err := service.NewAuthService(
		countingRepo{UserRepository: fakes.NewUserRepository(), calls: calls},
		countingHasher{calls: calls},
		token.NewIssuer(jwtSecret, clock),
		clock,
	)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	cur := now
	nowFn := func() time.Time { return cur }
	c := controller.NewAuthController(svc, controller.WithRateLimits(controller.RateLimits{
		LoginIP:  ratelimit.New(2, time.Minute, nowFn),
		Login:    ratelimit.New(3, time.Hour, nowFn),
		Register: ratelimit.New(5, time.Minute, nowFn),
		ClientIP: func(r *http.Request) string { return httpx.ClientIP(r, false) },
	}))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/login", c.Login)

	for i := 1; i <= 2; i++ {
		postFrom(mux, "/auth/login", loginBody("a@example.com"), ipA)
	}
	for i := 1; i <= 3; i++ {
		if rec := postFrom(mux, "/auth/login", loginBody("a@example.com"), ipA); rec.Code != http.StatusTooManyRequests {
			t.Fatalf("over the IP cap %d: status = %d, want 429", i, rec.Code)
		}
	}

	cur = cur.Add(time.Minute) // IP window resets; the pair window (1 h) has not
	if rec := postFrom(mux, "/auth/login", loginBody("a@example.com"), ipA); rec.Code != http.StatusUnauthorized {
		t.Fatalf("third pair slot: status = %d, want 401 (pair slots were spent by rejected requests)", rec.Code)
	}
}

// Edge case: a wrong Content-Type over the IP cap still answers 415 and uses no slot.
func TestWrongContentTypeOverIPCapAnswers415AndUsesNoSlot(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 1; i <= 30; i++ {
		postFrom(env.mux, "/auth/login", loginBody(spraySpec(i)), ipA)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(loginBody("a@example.com")))
	req.Header.Set("Content-Type", "text/plain")
	req.RemoteAddr = ipA
	rec := httptest.NewRecorder()
	env.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415", rec.Code)
	}
	*env.clock = env.clock.Add(time.Minute)
	for i := 1; i <= 30; i++ {
		if rec := postFrom(env.mux, "/auth/login", loginBody(spraySpec(i)), ipA); rec.Code != http.StatusUnauthorized {
			t.Fatalf("new window attempt %d: status = %d, want 401 (415 must not use a slot)", i, rec.Code)
		}
	}
}

// QAH-02: the per-IP rejection logs one rate_limited line with no email.
func TestIPCapRejectionLogsOneLineWithoutEmail(t *testing.T) {
	env := newThrottledMux(t, true)
	h := withRequestID(env.mux)
	for i := 1; i <= 30; i++ {
		postFrom(h, "/auth/login", loginBody(spraySpec(i)), ipA)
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
	if strings.Contains(buf.String(), auditSecretEmail) || strings.Contains(buf.String(), "wrongpass") {
		t.Fatalf("log leaks email or password: %s", buf.String())
	}
}

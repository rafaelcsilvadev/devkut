package controller_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"devkurt/back-end/src/modules/auth/controller"
	"devkurt/back-end/src/modules/auth/model"
	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/httpx"
	"devkurt/back-end/src/shared/ratelimit"
	"devkurt/back-end/tests/modules/auth/fakes"
)

// countingHasher counts Hash and Compare calls so tests can prove a denied
// request never reached the service.
type countingHasher struct {
	fakes.Hasher
	calls *atomic.Int64
}

func (h countingHasher) Hash(p string) (string, error) {
	h.calls.Add(1)
	return h.Hasher.Hash(p)
}

func (h countingHasher) Compare(hash, p string) bool {
	h.calls.Add(1)
	return h.Hasher.Compare(hash, p)
}

// countingRepo counts every repository call.
type countingRepo struct {
	*fakes.UserRepository
	calls *atomic.Int64
}

func (r countingRepo) Create(ctx context.Context, u model.User) error {
	r.calls.Add(1)
	return r.UserRepository.Create(ctx, u)
}

func (r countingRepo) GetByEmail(ctx context.Context, email string) (model.User, error) {
	r.calls.Add(1)
	return r.UserRepository.GetByEmail(ctx, email)
}

type throttleEnv struct {
	mux     *http.ServeMux
	clock   *time.Time
	service *atomic.Int64 // hasher plus repository calls
}

func newThrottledMux(t *testing.T, withLimits bool) throttleEnv {
	t.Helper()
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
	calls.Store(0) // ignore the dummy hash made at construction

	limiterNow := now
	nowFn := func() time.Time { return limiterNow }
	var c *controller.AuthController
	if withLimits {
		c = controller.NewAuthController(svc, controller.WithRateLimits(controller.RateLimits{
			LoginIP:  ratelimit.New(30, time.Minute, nowFn),
			Login:    ratelimit.New(10, time.Minute, nowFn),
			Register: ratelimit.New(5, time.Minute, nowFn),
			ClientIP: func(r *http.Request) string { return httpx.ClientIP(r, false) },
		}))
	} else {
		c = controller.NewAuthController(svc)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", c.Register)
	mux.HandleFunc("POST /auth/login", c.Login)
	return throttleEnv{mux: mux, clock: &limiterNow, service: calls}
}

func postFrom(mux http.Handler, path, body, remoteAddr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func loginBody(email string) string {
	return fmt.Sprintf(`{"email":%q,"password":"wrongpass"}`, email)
}

func registerBody(i int) string {
	return fmt.Sprintf(`{"username":"user%d","email":"user%d@example.com","password":"s3cretpw"}`, i, i)
}

const (
	ipA = "10.0.0.1:5000"
	ipB = "10.0.0.2:5000"
)

// HTTP-03: the 11th login for one email in a window is throttled before the service.
func TestLoginIsThrottledAfterTenAttemptsWithoutReachingService(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 1; i <= 10; i++ {
		if rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i, rec.Code)
		}
	}
	before := env.service.Load()

	rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if got := errorCode(t, rec); got != "rate_limited" {
		t.Fatalf("code = %q, want rate_limited", got)
	}
	// The clock is frozen, so the whole 60 s window is left.
	if got := rec.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("Retry-After = %q, want 60", got)
	}
	if after := env.service.Load(); after != before {
		t.Fatalf("hasher/repository calls went %d -> %d for a denied request", before, after)
	}
}

// HTTP-03: Retry-After is the whole seconds left in the window, rounded up.
func TestRetryAfterRoundsUpTheTimeLeftInTheWindow(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 0; i < 10; i++ {
		postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA)
	}
	*env.clock = env.clock.Add(20*time.Second + 500*time.Millisecond) // 39.5 s left

	rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "40" {
		t.Fatalf("Retry-After = %q, want 40", got)
	}
}

// HTTP-04: the counter is the pair of normalized email and client IP.
func TestLoginThrottleKeyIsEmailAndIPPair(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 0; i < 10; i++ {
		postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA)
	}
	if rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("pair not throttled: status = %d", rec.Code)
	}

	if rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipB); rec.Code != http.StatusUnauthorized {
		t.Fatalf("same email, other IP: status = %d, want 401", rec.Code)
	}
	if rec := postFrom(env.mux, "/auth/login", loginBody("b@example.com"), ipA); rec.Code != http.StatusUnauthorized {
		t.Fatalf("other email, same IP: status = %d, want 401", rec.Code)
	}
}

func TestLoginThrottleNormalizesEmail(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 0; i < 5; i++ {
		postFrom(env.mux, "/auth/login", loginBody("USER@x.com "), ipA)
		postFrom(env.mux, "/auth/login", loginBody("user@x.com"), ipA)
	}

	if rec := postFrom(env.mux, "/auth/login", loginBody("User@X.com"), ipA); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429: variants must share one counter", rec.Code)
	}
}

// The service does not validate an empty login email, so it answers 401
// invalid_credentials until the throttle trips.
func TestLoginEmptyEmailIsThrottledPerIP(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 1; i <= 10; i++ {
		if rec := postFrom(env.mux, "/auth/login", loginBody(""), ipA); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i, rec.Code)
		}
	}

	if rec := postFrom(env.mux, "/auth/login", loginBody(""), ipA); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("11th empty-email login: status = %d, want 429", rec.Code)
	}
	if rec := postFrom(env.mux, "/auth/login", loginBody(""), ipB); rec.Code != http.StatusUnauthorized {
		t.Fatalf("other IP: status = %d, want 401", rec.Code)
	}
}

// HTTP-05: register is throttled by client IP, before decoding and hashing.
func TestRegisterIsThrottledPerIPWithoutHashing(t *testing.T) {
	env := newThrottledMux(t, true)
	for i := 1; i <= 5; i++ {
		if rec := postFrom(env.mux, "/auth/register", registerBody(i), ipA); rec.Code != http.StatusCreated {
			t.Fatalf("register %d: status = %d, want 201", i, rec.Code)
		}
	}
	before := env.service.Load()

	rec := postFrom(env.mux, "/auth/register", registerBody(6), ipA)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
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

	if rec := postFrom(env.mux, "/auth/register", registerBody(7), ipB); rec.Code != http.StatusCreated {
		t.Fatalf("other IP: status = %d, want 201", rec.Code)
	}

	*env.clock = env.clock.Add(time.Minute)
	if rec := postFrom(env.mux, "/auth/register", registerBody(8), ipA); rec.Code != http.StatusCreated {
		t.Fatalf("after the window: status = %d, want 201", rec.Code)
	}
}

// Without the option the controller does not throttle.
func TestControllerWithoutLimitsDoesNotThrottle(t *testing.T) {
	env := newThrottledMux(t, false)
	for i := 1; i <= 20; i++ {
		if rec := postFrom(env.mux, "/auth/login", loginBody("a@example.com"), ipA); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i, rec.Code)
		}
	}
}

// QAH-03: a non-JSON body is refused with 415 before the service is reached.
func TestAuthRoutesRejectNonJSONContentTypeWithoutReachingService(t *testing.T) {
	for _, path := range []string{"/auth/register", "/auth/login"} {
		t.Run(path, func(t *testing.T) {
			env := newThrottledMux(t, false)
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(registerBody(1)))
			req.Header.Set("Content-Type", "text/plain")
			rec := httptest.NewRecorder()

			env.mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnsupportedMediaType {
				t.Fatalf("status = %d, want 415", rec.Code)
			}
			if got := errorCode(t, rec); got != "unsupported_media_type" {
				t.Errorf("code = %q, want unsupported_media_type", got)
			}
			if calls := env.service.Load(); calls != 0 {
				t.Errorf("hasher/repository calls = %d, want 0", calls)
			}
		})
	}
}

// QAH-03 AC2: a request with no Content-Type is refused with 415 before the service is reached.
func TestAuthRoutesRejectMissingContentTypeWithoutReachingService(t *testing.T) {
	for _, path := range []string{"/auth/register", "/auth/login"} {
		t.Run(path, func(t *testing.T) {
			env := newThrottledMux(t, false)
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(registerBody(1)))
			rec := httptest.NewRecorder()

			env.mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnsupportedMediaType {
				t.Fatalf("status = %d, want 415", rec.Code)
			}
			if got := errorCode(t, rec); got != "unsupported_media_type" {
				t.Errorf("code = %q, want unsupported_media_type", got)
			}
			if calls := env.service.Load(); calls != 0 {
				t.Errorf("hasher/repository calls = %d, want 0", calls)
			}
		})
	}
}

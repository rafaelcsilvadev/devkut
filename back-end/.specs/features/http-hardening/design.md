# HTTP Hardening Design

**Spec**: `.specs/features/http-hardening/spec.md`
**Status**: Draft

---

## Architecture Overview

Cross-cutting concerns become small `net/http` middleware in `src/shared/httpx`, composed once in `src/app/app.go`. The throttle needs the login email, which only exists after the body is decoded, so it lives in the auth controller and receives its limiter from the composition root. Modules never import each other (AD-007); the limiter and client-IP helper sit in `shared/`.

Approaches considered for the throttle:

- **A. Middleware keyed by IP only** - simple, but the front-end proxies every user, so one IP would throttle everyone. Rejected.
- **B. Middleware that peeks the body for the email** - re-reads and re-buffers the body, couples a generic layer to the auth payload. Rejected.
- **C. Limiter owned by the composition root, called by the auth controller after decode (recommended)** - the controller knows the email, runs before the service so no bcrypt or SQL is spent, and `shared/ratelimit` stays generic.

Request path, outermost first:

```mermaid
graph TD
    C[client] --> RID[RequestID: header + ctx]
    RID --> LOG[Logging: method, path, status, duration, request_id]
    LOG --> SEC[SecurityHeaders: nosniff, no-store]
    SEC --> CORS[CORS: localhost origins, preflight 204]
    CORS --> MB[MaxBody: 1 MiB]
    MB --> RT[Router: deny by default auth]
    RT --> AC[AuthController]
    AC --> RL[ratelimit.Limiter: login by email, register by IP]
    RL -->|allowed| SVC[AuthService]
    RL -->|denied| R429[429 rate_limited + Retry-After]
```

Preflight is answered by CORS before the router, so `OPTIONS` never needs to be on the public allowlist and stays unauthenticated by construction.

## Code Reuse Analysis

### Existing Components to Leverage

| Component | Location | How to Use |
| --------- | -------- | ---------- |
| `httpx.Logging` | `src/shared/httpx/logging.go:21` | Add `request_id` field; stays the logging point |
| `httpx.WriteError`, `statusByKind` | `src/shared/httpx/response.go:21-52` | Map two new kinds to 413 and 429 |
| `httpx.DecodeJSON` | `src/shared/httpx/response.go:36` | Detect `*http.MaxBytesError` and return 413 |
| `apperr` | `src/shared/apperr/apperr.go` | New kinds and sentinel errors |
| `AuthController` | `src/modules/auth/controller/auth.go` | Throttle and audit log inside Login and Register |
| `config.Load` | `src/shared/config/config.go` | Add `TrustForwardedFor` |
| `app.Run` | `src/app/app.go:39` | Compose the chain, build limiters, build the server |
| `tests/app` helpers (`freePort`, `testdb.URL`) | `tests/app/app_test.go` | Real-HTTP wiring tests |

### Integration Points

| System | Integration Method |
| ------ | ------------------ |
| Reverse proxy | Sends `X-Forwarded-For`; honored only when `TRUST_FORWARDED_FOR=true`, right-most entry |
| Front-end (server-rendered) | Calls the API server-to-server; sees `429` and `Retry-After`, never CORS |
| Browser on localhost | Calls the API directly through the localhost-only CORS |

---

## Components

### MaxBody (`src/shared/httpx/maxbody.go`)

- **Purpose**: Cap every request body at 1 MiB.
- **Interfaces**: `const MaxBodyBytes = 1 << 20`; `MaxBody(limit int64) func(http.Handler) http.Handler` wraps `r.Body` with `http.MaxBytesReader`.
- **Reuses**: stdlib only.

### DecodeJSON and status map (`src/shared/httpx/response.go`)

- **Interfaces**: `DecodeJSON` on any decode or trailing-data error first drains the rest of the body (bounded by the `MaxBytesReader`, at most 1 MiB); if the decoder or the drain returns `*http.MaxBytesError`, it returns `apperr.ErrPayloadTooLarge`, otherwise `apperr.ErrBadRequest`. This makes invalid JSON that is also over the limit a 413, as the spec edge case requires. `statusByKind` gains `KindPayloadTooLarge: 413`, `KindTooManyRequests: 429`.

### Error kinds (`src/shared/apperr/apperr.go`)

- `KindPayloadTooLarge`, `KindTooManyRequests`; `ErrPayloadTooLarge` (`payload_too_large`, "request body too large"); `ErrRateLimited` (`rate_limited`, "too many requests").

### SecurityHeaders (`src/shared/httpx/headers.go`)

- `SecurityHeaders() func(http.Handler) http.Handler` sets `X-Content-Type-Options: nosniff` and `Cache-Control: no-store` before calling next, so every response (mux 404, 401, 413, 429, 500) carries them.

### CORS (`src/shared/httpx/cors.go`)

- **Purpose**: Simple localhost-only CORS (HTTP-11).
- **Interfaces**: `CORS() func(http.Handler) http.Handler`; unexported `allowedOrigin(origin string) bool`: `url.Parse`, scheme `http` or `https`, no userinfo, empty path, `Hostname()` exactly `localhost` or `127.0.0.1`. `localhost.evil.com`, `null`, `http://localhost@evil.com` fail.
- **Behavior**: a request with an `Origin` header and method `OPTIONS` is a preflight: answer 204 and stop; add the `Access-Control-Allow-*` headers only when the origin is allowed. An `OPTIONS` request with an allowed origin but no `Access-Control-Request-Method` is not a preflight and continues to the router (401). Any other request with an allowed origin gets `Access-Control-Allow-Origin: <origin>` and `Vary: Origin`, then continues. `Access-Control-Allow-Credentials` is never set.

### RequestID (`src/shared/httpx/requestid.go`)

- `RequestID() func(http.Handler) http.Handler`: 16 bytes from `crypto/rand`, hex-encoded (32 chars), set as `X-Request-Id`, stored in the context; any inbound `X-Request-Id` is ignored. `RequestIDFrom(ctx) string` reads it.

### Logging (`src/shared/httpx/logging.go`)

- Adds `request_id` from `RequestIDFrom`. Signature unchanged.

### ClientIP (`src/shared/httpx/clientip.go`)

- `ClientIP(r *http.Request, trustForwarded bool) string`: host of `RemoteAddr` via `net.SplitHostPort` (whole string if no port); when `trustForwarded` and `X-Forwarded-For` has a non-empty right-most entry, that entry trimmed; otherwise the `RemoteAddr` host.

### Limiter (`src/shared/ratelimit/limiter.go`)

- **Purpose**: Generic in-memory fixed-window counter.
- **Interfaces**: `New(limit int, window time.Duration, now func() time.Time) *Limiter`; `Allow(key string) (ok bool, retryAfter time.Duration)`; `Len() int` (tracked keys, for tests). A key's window starts at its first request. Guarded by a mutex. An opportunistic sweep removes expired entries when at least one `window` has passed since the last sweep.

### AuthController throttle and audit (`src/modules/auth/controller/auth.go`)

- **Interfaces**: `NewAuthController(svc, opts ...Option)`; `WithRateLimits(RateLimits{Login, Register *ratelimit.Limiter; ClientIP func(*http.Request) string})`. With no option the controller does not throttle, so existing tests are unchanged; the app wiring test proves the real limiters are installed (lesson L-001).
- **Register**: `Register.Allow(ClientIP(r))` before decoding the body. **Login**: decode, then `Login.Allow(strings.ToLower(strings.TrimSpace(email)) + "|" + ClientIP(r))` before calling the service. `|` cannot appear in an IP, so a key is never ambiguous. Denied: set `Retry-After` (whole seconds, rounded up, at least 1), write `ErrRateLimited`, log `rate_limited`.
- **Audit**: on `errors.Is(err, apperr.ErrInvalidCredentials)` log `slog.Warn("login_failed", request_id, client_ip)`. Never logs email, password or token. Uses `slog.Default()`, as `WriteError` does.

### Config (`src/shared/config/config.go`)

- `Config.TrustForwardedFor bool` from `TRUST_FORWARDED_FOR`: `"true"` enables, `""` and `"false"` disable, anything else is a config error naming the variable.

### Server (`src/app/server.go`)

- `type Timeouts struct{ ReadHeader, Read, Write, Idle time.Duration }`; `DefaultTimeouts = Timeouts{5s, 10s, 15s, 60s}`; `NewServer(addr string, h http.Handler, t Timeouts) *http.Server`. `Run` uses `DefaultTimeouts`; a test passes a short `Read`.

### Wiring (`src/app/app.go`)

- Builds `ratelimit.New(10, time.Minute, time.Now)` for login and `ratelimit.New(5, time.Minute, time.Now)` for register, passes `ClientIP: func(r) { return httpx.ClientIP(r, cfg.TrustForwardedFor) }`, and chains `RequestID -> Logging -> SecurityHeaders -> CORS -> MaxBody -> router`.

## Data Models

None. No migration.

## Error Handling Strategy

| Error Scenario | Handling | User Impact |
| -------------- | -------- | ----------- |
| Body over 1 MiB (declared or streamed) | `MaxBytesReader` error, `DecodeJSON` returns `ErrPayloadTooLarge` | 413 `payload_too_large` |
| Slow body or idle connection | `http.Server` timeouts close the connection | Connection closed; the handler's body read fails, so its business logic does not run |
| Throttle exceeded | `ErrRateLimited` + `Retry-After` | 429 `rate_limited` |
| Disallowed CORS origin | No `Access-Control-Allow-*` headers | Browser blocks; server-to-server callers unaffected |
| Invalid `TRUST_FORWARDED_FOR` | `config.Load` error | Process exits 1 at startup |

## Risks & Concerns

| Concern | Location (file:line) | Impact | Mitigation |
| ------- | -------------------- | ------ | ---------- |
| Key is email plus IP, so an attacker can no longer burn a victim's allowance from another IP | `src/modules/auth/controller/auth.go:63` (new) | Removes the targeted lockout | Maintainer decision; the benefit exists only when the real client IP reaches the API |
| Guessing spread over many IPs gets 10 tries per minute per IP | `src/modules/auth/controller/auth.go:63` (new) | Distributed brute force is only slowed, not bounded per account | Accepted and listed in the spec Out of Scope; a looser per-email cap is the follow-up |
| Behind the proxy with `TRUST_FORWARDED_FOR` off, all users share one IP | `src/app/app.go` (new wiring), front-end | The key degrades to email only and the old victim-lockout risk returns | Deployment note: the front-end must forward the client IP and production must set `TRUST_FORWARDED_FOR=true` |
| Distinct random emails grow the limiter map | `src/shared/ratelimit/limiter.go` (new) | Memory growth under flood | Expired entries are swept each window; body limit and register throttle bound the rate; `Len()` tested |
| In-memory counters reset on restart and are per instance | `src/app/app.go` (new wiring) | Weaker limit with several replicas | Out of scope (single instance); recorded in the spec |
| `X-Forwarded-For` spoofing | `src/shared/httpx/clientip.go` (new) | Bypass of the register throttle if trusted wrongly | Disabled by default; right-most entry only; documented |
| Wrapped `ResponseWriter` hides `Flusher` and `Hijacker` | `src/shared/httpx/logging.go:12` | None; the API streams nothing | Accepted, as in `ops` |
| `DecodeJSON` drains up to 1 MiB after a decode error | `src/shared/httpx/response.go:36` | Bounded extra read | Bounded by `MaxBytesReader`; needed for the 413 edge case |
| Auth controller throttle is optional by constructor | `src/modules/auth/controller/auth.go:18` | A wiring slip would ship without throttle | `tests/app` wiring test sends 11 logins through the real app |
| Security-sensitive: no `Retry-After` on 413 or other statuses | - | None | Not required by the spec |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Throttle placement | Auth controller via injected limiter (approach C) | Needs the email; avoids bcrypt and SQL on denial |
| Login throttle key | `email\|ip` | Maintainer decision (2026-12-13); isolates attacker from victim |
| Window type | Fixed window starting at a key's first request | Simple, testable with a fake clock; burst at window edge accepted |
| Limiter API | Generic `Allow(key)`, no HTTP types | Reusable, unit-testable without HTTP |
| Request id source | Server-generated only | Trusting client ids allows log forging |
| CORS scope | Hard-coded localhost rule | Maintainer decision; no config surface to misconfigure |
| Preflight placement | In CORS middleware, before auth | Preflight carries no credentials by design |

> **Project-level decisions** (cross-cutting middleware location and chain order; localhost-only CORS) are recorded as AD-008 and AD-010 in `.specs/STATE.md`.

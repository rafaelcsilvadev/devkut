# HTTP Hardening Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/http-hardening/design.md`
**Status**: Draft

---

## Test Coverage Matrix

> Generated from the spec, the existing `back-end/tests/` tree and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config or CI - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Shared middleware and helpers (httpx, ratelimit, apperr, config) | unit | All branches; 1:1 to spec ACs; every listed edge case | `back-end/tests/shared/<pkg>/*_test.go` | `cd back-end && go test ./tests/shared/...` |
| Controller | integration | Every route in scope: happy + edge + error paths; `httptest`, real service, fake repositories that fail the test if called on denied paths | `back-end/tests/modules/auth/controller/*_test.go` | `cd back-end && go test ./tests/modules/auth/controller/...` |
| App wiring and server | integration | Real HTTP against real PostgreSQL (testcontainers); every wired behavior observable from outside | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| Docker and compose files | none | Build gate only | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI, no golangci-lint) - confirm before Execute.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with shared unit tests and controller tests only (no Docker) | `cd back-end && go test ./tests/shared/... ./tests/modules/auth/...` |
| Full | Tasks with app-level tests (needs Docker) | `cd back-end && go test ./...` |
| Build | End of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Error kinds and body limit

Foundations for 413 and 429.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1 → T3
T2 → T3
```

### Phase 2: Response middleware

Headers, CORS and request id.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T4
T5
T6
T6 → T7
```

### Phase 3: Throttle and audit

Client IP, limiter and the auth controller.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T8
T9
T1 → T10
T8 → T10
T9 → T10
T6 → T11
T8 → T11
T10 → T11
```

### Phase 4: Configuration and wiring

Config flag, server timeouts and the composed chain.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T12
T13
T2 → T14
T3 → T14
T4 → T14
T5 → T14
T6 → T14
T7 → T14
T10 → T14
T11 → T14
T12 → T14
T13 → T14
```

---

## Task Breakdown

### T1: Add 413 and 429 error kinds

**What**: `KindPayloadTooLarge`, `KindTooManyRequests`, `ErrPayloadTooLarge` (`payload_too_large`) and `ErrRateLimited` (`rate_limited`).
**Where**: `back-end/src/shared/apperr/apperr.go`
**Depends on**: None
**Reuses**: existing `New` and sentinel pattern
**Requirement**: HTTP-01, HTTP-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit test: both sentinels expose the exact kind, code and message from the design
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add payload too large and rate limited errors`

---

### T2: Add the body size middleware

**What**: `httpx.MaxBody(limit)` wraps `r.Body` with `http.MaxBytesReader`; `MaxBodyBytes = 1 << 20`.
**Where**: `back-end/src/shared/httpx/maxbody.go`
**Depends on**: None
**Reuses**: stdlib `http.MaxBytesReader`
**Requirement**: HTTP-01

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: a body of exactly 1,048,576 bytes is fully readable; one byte more returns `*http.MaxBytesError` on read
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add request body size limit middleware`

---

### T3: Map oversized bodies to 413

**What**: `statusByKind` maps the two new kinds; `DecodeJSON` drains after an error and returns `ErrPayloadTooLarge` when the limit was crossed.
**Where**: `back-end/src/shared/httpx/response.go`
**Depends on**: T1, T2
**Reuses**: `httpx.MaxBody` from T2; `apperr` from T1
**Requirement**: HTTP-01

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests with real `MaxBody`: valid JSON of 2 MiB gives 413 `payload_too_large`; invalid JSON followed by more than 1 MiB gives 413 (edge case); invalid small JSON still gives 400 `bad_request`; valid body at exactly the limit still decodes
- [x] `WriteError` writes 413 and 429 bodies with the standard shape
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): answer 413 when the request body is too large`

---

### T4: Add the security headers middleware

**What**: `httpx.SecurityHeaders()` sets `X-Content-Type-Options: nosniff` and `Cache-Control: no-store` on every response.
**Where**: `back-end/src/shared/httpx/headers.go`
**Depends on**: None
**Reuses**: stdlib
**Requirement**: HTTP-08

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: both headers present when the inner handler returns 200, 401, 404, 413, 429 and 500, and when it writes nothing
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add baseline security headers`

---

### T5: Add the localhost CORS middleware

**What**: `httpx.CORS()` answers preflight with 204 and adds `Access-Control-Allow-Origin` plus `Vary: Origin` only for `http(s)://localhost` and `127.0.0.1` origins on any port.
**Where**: `back-end/src/shared/httpx/cors.go`
**Depends on**: None
**Reuses**: stdlib `net/url`
**Requirement**: HTTP-11

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Table unit tests, allowed: `http://localhost:3000`, `https://localhost`, `http://127.0.0.1:5173`
- [x] Table unit tests, rejected (no `Access-Control-Allow-*`): `http://localhost.evil.com`, `http://evil.com`, `null`, `http://localhost@evil.com`, `ftp://localhost`, empty origin
- [x] Preflight allowed: 204, methods `GET, POST, PUT, DELETE, OPTIONS`, headers `Authorization, Content-Type`, `Max-Age: 600`, inner handler not called
- [x] Preflight disallowed: 204 and no `Access-Control-Allow-*`; `OPTIONS` with an allowed origin but no `Access-Control-Request-Method` is passed to the inner handler
- [x] `Access-Control-Allow-Credentials` is never present; non-preflight requests with an allowed origin reach the inner handler and keep its 401, 404 and 429 statuses with CORS headers added
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add localhost-only CORS middleware`

---

### T6: Add the request id middleware

**What**: `httpx.RequestID()` generates a 32-hex id, sets `X-Request-Id`, stores it in the context; `httpx.RequestIDFrom(ctx)` reads it.
**Where**: `back-end/src/shared/httpx/requestid.go`
**Depends on**: None
**Reuses**: `crypto/rand`; context pattern of `httpx/context.go`
**Requirement**: HTTP-09

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: header matches `^[0-9a-f]{32}$`; two requests get different ids; an inbound `X-Request-Id: attacker-value` is ignored; `RequestIDFrom` returns the same value the response carries, and an empty string without the middleware
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add server-generated request id`

---

### T7: Log the request id

**What**: `Logging` adds `request_id` to its structured line.
**Where**: `back-end/src/shared/httpx/logging.go`
**Depends on**: T6
**Reuses**: existing `tests/shared/httpx/logging_test.go`
**Requirement**: HTTP-09

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit test: with `RequestID` outside `Logging`, the log line `request_id` equals the response `X-Request-Id`; without the middleware the field is an empty string and the line is still written
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): include request id in request logs`

---

### T8: Add the client IP helper

**What**: `httpx.ClientIP(r, trustForwarded)` returns the `RemoteAddr` host, or the right-most `X-Forwarded-For` entry when trusted.
**Where**: `back-end/src/shared/httpx/clientip.go`
**Depends on**: None
**Reuses**: stdlib `net`
**Requirement**: HTTP-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: `RemoteAddr` `10.0.0.1:5555` gives `10.0.0.1`; an address without a port is returned whole; an IPv6 `[::1]:80` gives `::1`
- [x] Unit tests: trust off ignores `X-Forwarded-For`; trust on with `a, b, c` gives `c`; trust on with the header absent or empty falls back to `RemoteAddr`; entries are trimmed
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add client IP helper with trusted forwarded header`

---

### T9: Add the fixed-window limiter

**What**: `ratelimit.New(limit, window, now)`, `Allow(key)` and `Len()` with expired-entry sweep.
**Where**: `back-end/src/shared/ratelimit/limiter.go`
**Depends on**: None
**Reuses**: stdlib `sync`
**Requirement**: HTTP-03, HTTP-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests with a fake clock: first `limit` calls allowed, the next denied with `retryAfter` equal to the time left in the window; a new window allows again; keys are independent; the empty key is a normal key
- [x] Eviction test: after the window passes and another call triggers the sweep, `Len()` drops expired keys
- [x] Concurrency test under `-race`: 200 goroutines on one key with limit 50 yield exactly 50 allowed
- [x] Gate passes: `go test -race ./tests/shared/ratelimit/... && go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add in-memory fixed-window rate limiter`

---

### T10: Throttle login and register in the auth controller

**What**: `WithRateLimits` option; Register checks the client IP before decoding, Login checks the pair of normalized email and client IP after decoding and before the service; denial is 429 with `Retry-After`.
**Where**: `back-end/src/modules/auth/controller/auth.go`
**Depends on**: T1, T8, T9
**Reuses**: `ratelimit.Limiter`, `httpx.ClientIP`, `apperr.ErrRateLimited`
**Requirement**: HTTP-03, HTTP-04, HTTP-05

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Controller tests with fake repository and fake hasher that fail the test if called on denied requests: the 11th login for one email in a window is 429 `rate_limited` with an integer `Retry-After` of at least 1, and hasher and repository call counts did not change for it
- [x] After the pair is throttled: the same email from another client IP is allowed, and a different email from the same IP is allowed; `USER@x.com ` and `user@x.com` from one IP share one counter; the empty email is throttled per IP while the first 10 return 401
- [x] The 6th register from one IP is 429 and does not hash; a request from another IP is allowed; advancing the limiter clock past the window allows again
- [x] Without the option the controller does not throttle (existing tests unchanged)
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): throttle login by email and register by client IP`

---

### T11: Log failed logins and throttled requests

**What**: Warn lines `login_failed` and `rate_limited` with request id and client IP, never email, password or token.
**Where**: `back-end/src/modules/auth/controller/auth.go`
**Depends on**: T6, T8, T10
**Reuses**: `httpx.RequestIDFrom`, `slog.Default()`
**Requirement**: HTTP-10

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Controller tests with a buffer-backed default `slog` handler: a wrong password produces exactly one `login_failed` warn line with `request_id` and `client_ip`; a throttled request produces one `rate_limited` line with `request_id`, `route` and `client_ip`
- [x] The captured logs contain neither the submitted email, the password, nor any token, asserted by substring
- [x] A successful login and a validation error write no `login_failed` line
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): log failed logins and throttled requests`

---

### T12: Add the trusted forwarded header setting

**What**: `Config.TrustForwardedFor` from `TRUST_FORWARDED_FOR` (`true`, `false` or unset).
**Where**: `back-end/src/shared/config/config.go`
**Depends on**: None
**Reuses**: existing `Load` pattern and `tests/shared/config/config_test.go`
**Requirement**: HTTP-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: unset and `false` give false; `true` gives true; `yes`, `1` and `TRUE` return an error naming `TRUST_FORWARDED_FOR`
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add TRUST_FORWARDED_FOR setting`

---

### T13: Add server timeouts

**What**: `app.NewServer(addr, handler, Timeouts)` and `DefaultTimeouts` of 5 s header, 10 s read, 15 s write, 60 s idle.
**Where**: `back-end/src/app/server.go`
**Depends on**: None
**Reuses**: `net/http.Server`
**Requirement**: HTTP-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Test: `DefaultTimeouts` and the fields of `NewServer(...)` equal exactly 5 s, 10 s, 15 s and 60 s
- [x] Test: with `Read` set to 200 ms, a client that sends headers with `Content-Length: 100` and stalls the body has its connection closed and the handler's body read fails
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): add read, write and idle server timeouts`

---

### T14: Wire the hardened chain into the app

**What**: `app.Run` builds both limiters, passes `WithRateLimits`, chains `RequestID -> Logging -> SecurityHeaders -> CORS -> MaxBody -> router`, and starts `NewServer(..., DefaultTimeouts)`.
**Where**: `back-end/src/app/app.go`
**Depends on**: T2, T3, T4, T5, T6, T7, T10, T11, T12, T13
**Reuses**: `tests/app` helpers; real PostgreSQL
**Requirement**: HTTP-01, HTTP-02, HTTP-03, HTTP-04, HTTP-05, HTTP-06, HTTP-08, HTTP-09, HTTP-10, HTTP-11

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] App test over real HTTP: a 2 MiB body to `/auth/login` returns 413 `payload_too_large`
- [x] App test (wiring proof for the throttle): 11 logins for one email from one IP in a minute return 429 with `Retry-After`; no token or password in the captured logs
- [x] App test: `X-Content-Type-Options`, `Cache-Control: no-store` and a 32-hex `X-Request-Id` are present on 200 (`/healthz`), 401, 404, 413 and 429; the request log line carries the same `request_id`
- [x] App test: preflight from `http://localhost:3000` returns 204 with the allow headers; from `http://localhost.evil.com` returns 204 with none; `/healthz` called with a localhost origin carries `Access-Control-Allow-Origin`
- [x] App test: with `TrustForwardedFor` true, requests with the same right-most `X-Forwarded-For` share one register allowance, and an attacker IP exhausting a login pair does not block the same email from a different forwarded IP
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): wire throttle, headers, CORS and timeouts into the app`

---

## Phase Execution Map

```
Phase 1 > Phase 2 > Phase 3 > Phase 4

Phase 1:  T1, T2, T3
Phase 2:  T4, T5, T6, T7
Phase 3:  T8, T9, T10, T11
Phase 4:  T12, T13, T14
```

Execution is strictly sequential within and across phases.

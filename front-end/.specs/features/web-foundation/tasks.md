# Web Foundation Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

Project rules that apply on top: see the test fail first, tests live in `front-end/tests/` (never beside production code), Conventional Commits, one commit per task, never push without an explicit request.

---

**Design**: `front-end/.specs/features/web-foundation/design.md`
**Status**: Draft

All commands run from `front-end/`.

---

## Test Coverage Matrix

> Generated from codebase, project guidelines, and spec - confirm before Execute. Guidelines found: root `CLAUDE.md` (tests apart from production code, see red first); back-end `tests/` tree as the style sample; no coverage thresholds or CI config exist - strong defaults applied.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
|------------|--------------------|----------------------|------------------|-------------|
| `shared/config`, `shared/i18n`, `shared/apiclient`, `shared/httpx` (logic) | unit | All branches; 1:1 to spec ACs; every listed edge case | `tests/shared/<pkg>/*_test.go` | `go tool templ generate && go test ./tests/shared/...` |
| `shared/layout`, `shared/errorpage` (templ views + ViewModels) | unit (render to HTML, parse, assert) | Every AC about markup, landmarks, text source, a11y structure | `tests/shared/layout/*_test.go`, `tests/shared/errorpage/*_test.go` | `go tool templ generate && go test ./tests/shared/...` |
| `static/a11y.css`, `assets.go` | unit (content and served bytes) | Rules present; served `styles.css` equals `ui/css/styles.css` byte for byte | `tests/assets/*_test.go`, `tests/static/*_test.go` | `go tool templ generate && go test ./tests/assets/... ./tests/static/...` |
| `modules/ops` handler, `app` router and server | integration (`httptest`, real mux and middleware) | All routes: happy + edge + error paths | `tests/modules/ops/*_test.go`, `tests/app/*_test.go` | `go tool templ generate && go test ./tests/modules/... ./tests/app/...` |
| `cmd/web` | e2e (builds and runs the binary) | Exit code 1 on bad config; clean exit on SIGTERM | `tests/cmd/*_test.go` | `go tool templ generate && go test ./tests/cmd/...` |
| `go.mod`, `Makefile`, `.gitignore`, README | none | - (build gate only) | - | build gate only |

## Gate Check Commands

> Generated from codebase - confirm before Execute. No linter config exists in the repo; `go vet` and `gofmt` are the lint step.

| Gate Level | When to Use | Command |
|------------|-------------|---------|
| Quick | After tasks with unit tests only | `go tool templ generate && go test ./tests/shared/... ./tests/assets/... ./tests/static/...` |
| Full | After tasks with integration or e2e tests | `go tool templ generate && go test ./...` |
| Build | After phase completion or config-only tasks | `go tool templ generate && gofmt -l . \| (! grep .) && go vet ./... && go build ./... && go test ./... && git diff --quiet HEAD -- ui` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Foundations

```
T1 → T2
T1 → T3
T1 → T4
T1 → T5
```

### Phase 2: API client

```
T6 → T7
```

### Phase 3: Assets, layout and error pages

```
T8 → T9
T3 → T11
T8 → T11
T6 → T12
T10 → T12
T11 → T12
```

### Phase 4: Wiring

```
T4 → T15
T5 → T15
T9 → T15
T12 → T15
T13 → T15
T14 → T15
T2 → T16
T15 → T16
T16 → T17
```

### Phase 5: Docs

```
T17 → T18
```

---

## Task Breakdown

### T1: Bootstrap the Go module with templ as a pinned tool

**What**: Create `front-end/go.mod` (`module devkurt/front-end`, same Go version as the back-end), add `github.com/a-h/templ` and pin the `templ` CLI with `go get -tool`; add `front-end/.gitignore` ignoring `*_templ.go`.
**Where**: `front-end/go.mod`
**Depends on**: None
**Reuses**: `back-end/go.mod` for the Go version
**Requirement**: FND-29

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] `go tool templ version` prints a version
- [x] `go build ./...` succeeds on the empty module
- [x] `git check-ignore front-end/src/x_templ.go` reports the file ignored
- [x] Build gate passes

**Tests**: none
**Gate**: build

**Status**: ✅ Done
**Commit**: `chore(front-end): bootstrap go module with templ tool`

---

### T2: Load config from the environment

**What**: `Load(getenv)` returns `Config{Port, APIURL}` with defaults `3000` and `http://localhost:8080`, and an error for an `API_URL` that is not an absolute `http(s)` URL.
**Where**: `front-end/src/shared/config/config.go`
**Depends on**: T1
**Reuses**: back-end config style (function takes `getenv`)
**Requirement**: FND-01, FND-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests written first and seen failing, then passing
- [x] Defaults, custom `PORT`, `API_URL=ftp://x`, `API_URL=localhost:8080`, empty-string `API_URL`, `API_URL=https://api.example.com` covered
- [x] The error message names `API_URL`
- [x] Quick gate passes; at least 6 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): load port and api url from the environment`

---

### T3: Add the pt-BR catalog and `T(ctx, key)`

**What**: Embedded `pt-BR.json` with the keys F1 needs (page titles, error pages, skip link, toast, back-home link), `Default()`, `WithCatalog`, and `T(ctx, key)` that falls back to the default catalog and, for a missing key, returns the key and logs a warning.
**Where**: `front-end/src/shared/i18n/i18n.go`
**Depends on**: T1
**Reuses**: `embed`, `slog`
**Requirement**: FND-10, FND-12

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Known key returns the Portuguese text; ctx catalog overrides the default; missing key returns the key and writes one warning to the logger
- [x] Every value in `pt-BR.json` is non-empty
- [x] Quick gate passes; at least 4 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add pt-BR text catalog`

---

### T4: Request ID and structured request log

**What**: `RequestID` middleware (16 random bytes as hex, `X-Request-Id`, stored in ctx, `RequestIDFrom`) and `Logger` middleware writing one `slog` line with method, path, status, `duration_ms`, `request_id`; the status recorder implements `Unwrap`.
**Where**: `front-end/src/shared/httpx/observe.go`
**Depends on**: T1
**Reuses**: back-end `shared/httpx` middleware style
**Requirement**: FND-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Header present and unique per request; log line has all five fields and the real status (200 and 404 cases); handler that writes no status logs 200
- [x] Quick gate passes; at least 4 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add request id and request logging`

---

### T5: Security headers middleware

**What**: `SecurityHeaders` sets `Content-Security-Policy: default-src 'self'; style-src 'self' 'unsafe-inline'`, `X-Content-Type-Options: nosniff` and `X-Frame-Options: DENY` on every response.
**Where**: `front-end/src/shared/httpx/headers.go`
**Depends on**: T1
**Reuses**: none
**Requirement**: FND-26

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] The three headers have the exact values on a 200 and on a 404 from the wrapped handler
- [x] Quick gate passes; at least 2 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): send security headers on every response`

---

### T6: API error type

**What**: `APIError{Status, Code, Message, RetryAfter}` with `Error()`, `ErrUnavailable`, and `NewAPIError(resp)` that decodes `{"error":{"code","message"}}`, uses code `unknown` for any other body, and reads `Retry-After` as seconds.
**Where**: `front-end/src/shared/apiclient/errors.go`
**Depends on**: None
**Reuses**: `Error` schema in `openapi.yaml`
**Requirement**: FND-21, FND-22, FND-25

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Cases: `422` with the error shape; `500` with plain text; `502` with empty body; `429` with `Retry-After: 30`; `429` with a date `Retry-After` (RetryAfter 0); JSON of another shape
- [x] Quick gate passes; at least 6 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add typed api errors`

---

### T7: API client `Do`

**What**: `New(baseURL, timeout)` and `Do(ctx, method, path, token, in, out)`: JSON body with `Content-Type: application/json` when `in` is set, `Authorization: Bearer` when `token` is set, decode `out` on 2xx, `*APIError` on status ≥ 400, `ErrUnavailable` on network failure or timeout, `ctx.Err()` when the caller cancels.
**Where**: `front-end/src/shared/apiclient/client.go`
**Depends on**: T6
**Reuses**: `NewAPIError` from T6
**Requirement**: FND-20, FND-23

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing, against `httptest` servers
- [x] Cases: token sent and not sent; body and content type; `200` decode into `out`; `204` with `out` nil; `422`, `429` and `500` map to `APIError`; closed server and slow handler (timeout 50 ms in the test) return `ErrUnavailable`; cancelled ctx returns `context.Canceled`, not `ErrUnavailable`
- [x] Quick gate passes; at least 8 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add api client with typed failures`

---

### T8: Accessibility stylesheet

**What**: `static/a11y.css` with `.skip-link` (off-screen until focused), a solid 3 px `:focus-visible` outline in `var(--brand)`, and 24 px minimum width and height on `.btn`, `.like` and `.topbar a`.
**Where**: `front-end/static/a11y.css`
**Depends on**: None
**Reuses**: CSS variables of `ui/css/styles.css`
**Requirement**: FND-13, FND-16, FND-18

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Test asserts: `.skip-link` rule hides it off-screen and a `.skip-link:focus` rule shows it; `:focus-visible` rule uses `outline` with `var(--brand)` and no `outline: none`/`0`; min-size rules for the three selectors
- [x] Test asserts `ui/css/styles.css` still has no `outline: none` on `:focus-visible`
- [x] Quick gate passes; at least 4 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add accessibility stylesheet`

---

### T9: Embedded static handler

**What**: Root `assets.go` (package `frontend`) embeds `ui/css/styles.css` and `static/`; `Static()` returns a file server over a composite `fs.FS` where `styles.css` maps to `ui/css/styles.css` and every other name maps to `static/<name>`.
**Where**: `front-end/assets.go`
**Depends on**: T8
**Reuses**: `http.FileServerFS`
**Requirement**: FND-06, FND-09

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] `/styles.css` body equals `ui/css/styles.css` byte for byte, content type `text/css`; `/a11y.css` served; unknown file `404`; `ui/js/app.js` not reachable
- [x] `git diff --quiet HEAD -- ui` passes
- [x] Quick gate passes; at least 4 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done

**Commit**: `feat(front-end): serve embedded static files`

---

### T10: Render helper

**What**: `Render(w, r, status, component)` renders into a buffer, then writes `Content-Type: text/html; charset=utf-8`, `Cache-Control: no-store` and the status; a render error answers a plain `500` and logs.
**Where**: `front-end/src/shared/httpx/render.go`
**Depends on**: None
**Reuses**: `templ.Component`
**Requirement**: FND-27

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Headers and status on success; a failing component writes no partial body and answers `500`
- [x] Quick gate passes; at least 3 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add html render helper`

---

### T11: Base layout (App and Auth)

**What**: `layout.templ` with `App` and `Auth` shells copied from the mock, plus the skip link, `main#main[tabindex=-1]`, toast live region and `<html lang="pt-BR">`; `PageVM{TitleKey, Actions}` in `viewmodel.go`; shared test helper `tests/testutil` (parse HTML with `golang.org/x/net/html`, sentinel catalog, structural a11y audit).
**Where**: `front-end/src/shared/layout/layout.templ`
**Depends on**: T3, T8
**Reuses**: `ui/index.html`, `ui/login.html`
**Requirement**: FND-05, FND-10, FND-11, FND-13, FND-14, FND-15, FND-17, FND-18, FND-19

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Every class used by the mock shells (`topbar`, `topbar__inner`, `logo`, `container`, `stack`, `auth`, `auth__box`, `toast`) is present with the same nesting
- [x] `html[lang=pt-BR]`, theme-color `#ED2590`, both stylesheets linked
- [x] Skip link is the first focusable element and points to `#main`; `main#main` has `tabindex="-1"`; no positive `tabindex`; layout emits no `<h1>`
- [x] Toast has `role="status"` and `aria-live="polite"`
- [x] With a sentinel catalog every visible text node and every `aria-label`, `placeholder`, `title`, `alt` carries the sentinel (brand name excluded)
- [x] Interactive elements are only `a[href]` and `button`, each with an accessible name
- [x] Quick gate passes; at least 10 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add base layout with accessibility additions`

---

### T12: Error pages

**What**: `errorpage.templ` page inside `layout.App` with one `<h1>`, a message and a link to `/`; `Write(w, r, status)` for 404, 500, 503 (other statuses render as 500); `Fail(w, r, err)` maps `ErrUnavailable` to 503 and anything else to 500 with the error logged.
**Where**: `front-end/src/shared/errorpage/errorpage.templ`
**Depends on**: T6, T10, T11
**Reuses**: `layout.App`, `httpx.Render`, `i18n.T`
**Requirement**: FND-07, FND-08, FND-24

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] 404, 500, 503 each: right status, exactly one `<h1>`, link to `/`, sentinel-catalog check and structural a11y audit pass
- [x] `Fail` with `ErrUnavailable` answers 503; with another error answers 500 and the error text is not in the body
- [x] Quick gate passes; at least 7 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): add 404, 500 and 503 pages`

---

### T13: Panic recovery

**What**: `Recover(log, onPanic)` catches a panic, logs it with the stack and calls `onPanic` to write the response.
**Where**: `front-end/src/shared/httpx/recover.go`
**Depends on**: None
**Reuses**: none
**Requirement**: FND-08

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Panic with a string and with an error both call `onPanic` once and log once; no panic: `onPanic` not called; `http.ErrAbortHandler` is re-panicked
- [x] Quick gate passes; at least 4 tests pass

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done
**Commit**: `feat(front-end): recover from handler panics`

---

### T14: Web health endpoint

**What**: `ops.Handler.Health` answers `200` with `{"status":"ok"}` and `Content-Type: application/json`; it uses no API client.
**Where**: `front-end/src/modules/ops/handler.go`
**Depends on**: None
**Reuses**: back-end `modules/ops/controller` shape
**Requirement**: FND-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Status, body and content type asserted; the handler constructor takes no dependencies
- [x] Full gate passes; at least 2 tests pass

**Tests**: integration
**Gate**: full

**Status**: ✅ Done
**Commit**: `feat(front-end): add health endpoint`

---

### T15: Router with middleware chain

**What**: `Routes(ops)` returns the pattern map (`GET /healthz`); `NewRouter(Deps)` builds the mux with those routes, `GET /static/`, a catch-all `/` that writes the 404 page, wrapped in `RequestID → Logger → Recover → SecurityHeaders`.
**Where**: `front-end/src/app/router.go`
**Depends on**: T4, T5, T9, T12, T13, T14
**Reuses**: back-end `app.APIRoutes` and `NewRouter` pattern
**Requirement**: FND-03, FND-06, FND-07, FND-08, FND-24, FND-26, FND-27, FND-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing, through the full router with `httptest`
- [x] `/healthz` returns the JSON and calls no API; `/nope` returns the 404 page with security headers, `Cache-Control: no-store` and `X-Request-Id`; one log line per request
- [x] `/static/styles.css` equals `ui/css/styles.css`; `/static/../go.mod` is never served (followed redirect ends in 404)
- [x] An injected route that panics answers 500 with no panic text; an injected route that returns `ErrUnavailable` answers 503
- [x] The 404 page passes the structural a11y audit
- [x] Full gate passes; at least 9 tests pass

**Tests**: integration
**Gate**: full

**Status**: ✅ Done
**Commit**: `feat(front-end): add router with middleware chain`

---

### T16: Server and graceful shutdown

**What**: `Run(ctx, cfg)` builds the router, serves on `cfg.Port` with read-header, read, write and idle timeouts, and shuts down within 10 s when `ctx` is cancelled; returns nil after a clean shutdown.
**Where**: `front-end/src/app/app.go`
**Depends on**: T2, T15
**Reuses**: back-end `app/server.go` and `app.Run`
**Requirement**: FND-01, FND-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing
- [x] Serves on the configured port (free port picked by the test); cancelling ctx returns nil; an in-flight slow request finishes before `Run` returns; a busy port makes `Run` return an error
- [x] Full gate passes; at least 4 tests pass

**Tests**: integration
**Gate**: full

**Status**: ✅ Done

**Commit**: `feat(front-end): serve with graceful shutdown`

---

### T17: Entry point

**What**: `cmd/web/main.go` wires `signal.NotifyContext(SIGINT, SIGTERM)`, `config.Load(os.Getenv)` and `app.Run`; on a config error prints the reason to stderr and exits 1; on a run error logs and exits 1.
**Where**: `front-end/src/cmd/web/main.go`
**Depends on**: T16
**Reuses**: `back-end/src/cmd/api/main.go`
**Requirement**: FND-02, FND-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests first and failing, then passing; the test builds the binary into a temp dir and runs it
- [x] `API_URL=ftp://x` exits 1, stderr mentions `API_URL`, nothing listens
- [x] A valid start answers `/healthz`; `SIGTERM` makes it exit 0 within 10 s
- [x] Full gate passes; at least 3 tests pass

**Tests**: e2e
**Gate**: full

**Status**: ✅ Done

**Commit**: `feat(front-end): add web entry point`

---

### T18: Makefile and front-end README

**What**: `Makefile` with `generate`, `test`, `build`, `run` and `check` (the build gate), plus `front-end/README.md` documenting env vars (`PORT`, `API_URL`), the test command, and why `ui/` is untouched.
**Where**: `front-end/Makefile`
**Depends on**: T17
**Reuses**: none
**Requirement**: FND-29

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] `make test` runs `go tool templ generate` then `go test ./...` and exits non-zero when a test fails (checked once by temporarily breaking a test and reverting)
- [x] README lists every target and both env vars
- [x] Build gate passes on a clean checkout (`git stash -u` not used; verify with a fresh `git worktree`)

**Tests**: none
**Gate**: build

**Status**: ✅ Done

**Commit**: `docs(front-end): add makefile and readme`

---

## Phase Execution Map

Run order: Phase 1 (T1 to T5), then Phase 2 (T6, T7), then Phase 3 (T8 to T12), then Phase 4 (T13 to T17), then Phase 5 (T18).

Execution is strictly sequential, one task at a time. The arrows in the Execution Plan show real dependencies, including those from earlier phases; the order above is the run order.

---

## Task Granularity Check

| Task | Scope | Status |
|------|-------|--------|
| T1 | 1 file of intent (module; `.gitignore` is a side file) | ✅ Granular |
| T2-T7 | 1 file, 1 concern each | ✅ Granular |
| T8-T10 | 1 file each | ✅ Granular |
| T11 | 1 templ file plus its ViewModel and the test helper | ⚠️ Cohesive, the largest task; split if it passes ~200 lines |
| T12-T18 | 1 file of intent each | ✅ Granular |

## Test Co-location Validation

| Task | Code Layer Created/Modified | Matrix Requires | Task Says | Status |
|------|-----------------------------|-----------------|-----------|--------|
| T1 | go.mod, .gitignore | none | none | ✅ OK |
| T2 | shared/config | unit | unit | ✅ OK |
| T3 | shared/i18n | unit | unit | ✅ OK |
| T4 | shared/httpx | unit | unit | ✅ OK |
| T5 | shared/httpx | unit | unit | ✅ OK |
| T6 | shared/apiclient | unit | unit | ✅ OK |
| T7 | shared/apiclient | unit | unit | ✅ OK |
| T8 | static/a11y.css | unit | unit | ✅ OK |
| T9 | assets.go | unit | unit | ✅ OK |
| T10 | shared/httpx | unit | unit | ✅ OK |
| T11 | shared/layout | unit | unit | ✅ OK |
| T12 | shared/errorpage | unit | unit | ✅ OK |
| T13 | shared/httpx | unit | unit | ✅ OK |
| T14 | modules/ops | integration | integration | ✅ OK |
| T15 | app router | integration | integration | ✅ OK |
| T16 | app server | integration | integration | ✅ OK |
| T17 | cmd/web | e2e | e2e | ✅ OK |
| T18 | Makefile, README | none | none | ✅ OK |

## Requirement Coverage

| Requirement | Tasks |
|-------------|-------|
| FND-01 | T2, T16 |
| FND-02 | T2, T17 |
| FND-03 | T14, T15 |
| FND-04 | T16, T17 |
| FND-05 | T11 |
| FND-06 | T9, T15 |
| FND-07 | T12, T15 |
| FND-08 | T13, T15 |
| FND-09 | T9 |
| FND-10 | T3, T11 |
| FND-11 | T11 |
| FND-12 | T3 |
| FND-13 | T8, T11 |
| FND-14 | T11 |
| FND-15 | T11 |
| FND-16 | T8 |
| FND-17 | T11 |
| FND-18 | T8, T11 |
| FND-19 | T11 |
| FND-20 | T7 |
| FND-21 | T6 |
| FND-22 | T6 |
| FND-23 | T7 |
| FND-24 | T12, T15 |
| FND-25 | T6 |
| FND-26 | T5, T15 |
| FND-27 | T10, T15 |
| FND-28 | T4, T15 |
| FND-29 | T1, T18 |

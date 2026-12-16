# Web Auth Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

Project rules that apply on top: see the test fail first, tests live in `front-end/tests/` (never beside production code), Conventional Commits, one commit per task, never push without an explicit request.

Lessons applied (candidates from web-foundation, used as guidance): test every trigger of a rule (L-003), test exact boundary values (L-004), pin a spec budget in the production path that uses it (L-005, L-008), assert error page bodies and not only status (L-002), test partial error shapes (L-007).

---

**Design**: `front-end/.specs/features/web-auth/design.md`
**Status**: ✅ Complete (verified, see validation.md)

All commands run from `front-end/`. Run Execute on a new branch `feat/web-auth` cut from the current branch's merged state of F1.

---

## Test Coverage Matrix

> Generated from codebase, project guidelines, and spec - confirm before Execute. Guidelines found: root `CLAUDE.md` (tests apart from production code, see red first); the F1 `tests/` tree as the style sample (`tests/testutil/testutil.go` has fake-API and HTML helpers); no coverage thresholds or CI config exist - strong defaults applied.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
|------------|--------------------|----------------------|------------------|-------------|
| `shared/config`, `shared/apiclient`, `shared/session`, `shared/errorpage` (logic) | unit | All branches; 1:1 to spec ACs; every listed trigger and boundary value | `tests/shared/<pkg>/*_test.go` | `go tool templ generate && go test ./tests/shared/...` |
| `shared/layout`, `modules/auth` views (templ) | unit (render to HTML, parse, assert) | Every AC about markup, ARIA, text source, mock parity | `tests/shared/layout/*_test.go`, `tests/modules/auth/*_test.go` | `go tool templ generate && go test ./tests/shared/... ./tests/modules/auth/...` |
| `modules/auth` ViewModel and Model | unit (ViewModel without HTTP; Model against `httptest`) | All branches; every field rule at its boundary; every `error.code` mapping | `tests/modules/auth/*_test.go` | `go tool templ generate && go test ./tests/modules/auth/...` |
| `modules/auth` handler, `app` wiring | integration (`httptest`, real mux, middleware and fake API) | All routes: happy + edge + error paths; assert status, headers, cookies and body | `tests/modules/auth/*_test.go`, `tests/app/*_test.go` | `go tool templ generate && go test ./tests/modules/... ./tests/app/...` |
| `cmd/web` | e2e (builds and runs the binary) | Exit code 1 on bad `COOKIE_SECURE` | `tests/cmd/*_test.go` | `go tool templ generate && go test ./tests/cmd/...` |
| `static/`, catalog `pt-BR.json` | none | - (build gate only; the F1 literal-text test already covers templ sources) | - | build gate only |

## Gate Check Commands

> Generated from codebase - confirm before Execute. No linter config exists; `go vet` and `gofmt` are the lint step.

| Gate Level | When to Use | Command |
|------------|-------------|---------|
| Quick | After tasks with unit tests only | `go tool templ generate && go test ./tests/shared/... ./tests/modules/auth/...` |
| Full | After tasks with integration or e2e tests | `go tool templ generate && go test ./...` |
| Build | After phase completion or config-only tasks | `go tool templ generate && gofmt -l . \| (! grep .) && go vet ./... && go build ./... && go test ./... && git diff --quiet HEAD -- ui` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Shared groundwork

```
T2 → T3
```

### Phase 2: Session

```
T6 → T7
T6 → T8
T7 → T8
```

### Phase 3: Auth module

```
T9 → T10
T9 → T12
T10 → T12
T5 → T13
T9 → T13
T12 → T13
T2 → T15
T3 → T15
T4 → T15
T6 → T15
T9 → T15
T10 → T15
T11 → T15
T12 → T15
T6 → T16
T13 → T16
T15 → T16
T6 → T17
T15 → T17
```

### Phase 4: Wiring

```
T1 → T18
T3 → T18
T15 → T18
T16 → T18
T17 → T18
```

---

## Task Breakdown

### T1: Read `COOKIE_SECURE` into the config

**What**: `config.Load` parses `COOKIE_SECURE` (`""` or `false` → false, `true` → true) into `Config.CookieSecure`; any other value returns an error that names the variable, and the binary exits 1 before listening.
**Where**: `front-end/src/shared/config/config.go`
**Depends on**: None
**Reuses**: `Load(getenv)` and the `API_URL` error style
**Requirement**: AUTH-31

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: unset, `false`, `true` load; `maybe`, `1`, `TRUE` and ` true` return an error naming `COOKIE_SECURE`
- [x] E2E test: the built binary started with `COOKIE_SECURE=maybe` exits 1 and prints the reason, without listening
- [x] Full gate passes: `go tool templ generate && go test ./...`

**Tests**: e2e
**Gate**: full

**Status**: ✅ Complete
**Commit**: `feat(front-end): read COOKIE_SECURE from the environment`

---

### T2: Derive the browser IP and carry it in the context

**What**: `ClientIP(r)` returns the host part of `r.RemoteAddr` and ignores any `X-Forwarded-For`; `WithClientIP(ctx, ip)` and an internal reader store and read the value.
**Where**: `front-end/src/shared/apiclient/clientip.go`
**Depends on**: None
**Reuses**: `net.SplitHostPort`
**Requirement**: AUTH-25, AUTH-26

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: `203.0.113.7:5123` → `203.0.113.7`; IPv6 `[2001:db8::1]:5123` → `2001:db8::1`; address without a port returns it unchanged; a request carrying `X-Forwarded-For: 1.2.3.4` still returns the peer host
- [x] Quick gate passes: `go tool templ generate && go test ./tests/shared/... ./tests/modules/auth/...`

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): derive the browser IP and carry it in the context`

---

### T3: Send `X-Forwarded-For` from the context in `Do`

**What**: `Client.Do` sets `X-Forwarded-For` from the context IP when present and sets nothing otherwise.
**Where**: `front-end/src/shared/apiclient/client.go`
**Depends on**: T2
**Reuses**: `Client.Do` header block
**Requirement**: AUTH-25, AUTH-26

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests against an `httptest` API: header equals the context IP; header absent when the context has no IP; a caller that passes only a token and body gets no `X-Forwarded-For`
- [x] Existing F1 client tests still pass unchanged
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): forward the browser IP to the API`

---

### T4: Add the 413 error page

**What**: `errorpage.Write` renders `413` with Portuguese title and message from new catalog keys `error.413.title` and `error.413.message`.
**Where**: `front-end/src/shared/errorpage/errorpage.go`
**Depends on**: None
**Reuses**: `viewModels` map, `pt-BR.json`
**Requirement**: AUTH-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit test asserts status `413`, the page `<h1>` text, the message text and the base layout markup (not only the status)
- [x] The F1 literal-text test still passes
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): add the 413 error page`

---

### T5: Let a page show a toast message

**What**: `PageVM.ToastKey` renders its catalog text inside `#toast` with class `is-visible`; an empty key keeps the toast empty and hidden.
**Where**: `front-end/src/shared/layout/layout.templ`
**Depends on**: None
**Reuses**: `document` template, `i18n.T`
**Requirement**: AUTH-15

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: with a key, `#toast` has `role="status"`, class `is-visible` and the catalog text; without a key, no `is-visible` and no text
- [x] F1 layout tests still pass
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): let a page show a toast message`

---

### T6: Own the session cookie

**What**: `session.Manager` with `New(Config{Secure})`, `Set(w, token)`, `Clear(w)` and `Token(r)`.
**Where**: `front-end/src/shared/session/session.go`
**Depends on**: None
**Reuses**: `net/http.Cookie`
**Requirement**: AUTH-11, AUTH-12, AUTH-17

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests on the parsed `Set-Cookie`: name `session`, value is the token, `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=86400`, no `Secure` by default
- [x] With `Secure: true` the cookie has `Secure`
- [x] `Clear` writes name `session`, `Path=/`, `HttpOnly`, `Max-Age=0` (header text `Max-Age=0`)
- [x] `Token` returns `("", false)` for no cookie and for an empty value, and the value for a set cookie
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): add session cookie manager`

---

### T7: Redirect anonymous visitors and expose the token

**What**: `Redirect(w, r, to)` (`303`, or `200` + `HX-Redirect` for `HX-Request: true`), `Protect(next)` and `TokenFrom(ctx)`.
**Where**: `front-end/src/shared/session/protect.go`
**Depends on**: T6
**Reuses**: `Manager.Token`
**Requirement**: AUTH-20, AUTH-21, AUTH-22

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: no cookie → `303` `Location: /login`, handler not run; empty cookie → same; `HX-Request: true` → `200` + `HX-Redirect: /login`, no `Location`, handler not run; `HX-Request: false` → `303`
- [x] With a cookie, the handler runs and `TokenFrom(ctx)` equals the cookie value; no outbound API call is made (fake API records zero hits)
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): add protect wrapper for session routes`

---

### T8: End the session when the API says 401

**What**: `Manager.Unauthorized(w, r)` clears the cookie and redirects to `/login` through `Redirect`.
**Where**: `front-end/src/shared/session/unauthorized.go`
**Depends on**: T6, T7
**Reuses**: `Clear`, `Redirect`
**Requirement**: AUTH-23

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: plain request → `303` to `/login` plus an expiring `session` cookie; `HX-Request: true` → `200` + `HX-Redirect: /login` plus the expiring cookie
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): clear the session on API 401`

---

### T9: Validate the auth forms without HTTP

**What**: `RegisterInput`, `LoginInput`, `FieldErrors`, `ValidateRegister` and `ValidateLogin` with the field rules of the spec; error values are catalog keys.
**Where**: `front-end/src/modules/auth/viewmodel.go`
**Depends on**: None
**Reuses**: nothing
**Requirement**: AUTH-03, AUTH-04, AUTH-05, AUTH-13

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Username: trimmed; lengths 2 (error), 3 (ok), 30 (ok), 31 (error); a space, `-` and an accented letter inside → error; underscore and digits ok
- [x] E-mail: empty, only spaces, 254 chars ok, 255 chars error, no `@`, `a@b` (no dot in domain), `@b.co` (empty local part) → error; `a@b.co` ok
- [x] Password: 7 chars error, 8 ok; 72 bytes ok, 73 bytes error; 40 two-byte runes (80 bytes) error; empty error
- [x] Login: empty email and empty password each give their own field error; both empty gives two
- [x] Every error value is a key that exists in `pt-BR.json`
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): validate auth form fields`

---

### T10: Map API errors to form alerts

**What**: `AlertForError(err)` returns the alert catalog key, the status to answer, the Retry-After seconds and whether the error is a form error.
**Where**: `front-end/src/modules/auth/alerts.go`
**Depends on**: T9
**Reuses**: `apiclient.APIError`, `ErrUnavailable`
**Requirement**: AUTH-06, AUTH-07, AUTH-14, AUTH-16

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] `409 already_exists` → `409`; `422 validation_failed` → `422`; `401 invalid_credentials` → `401`; `429` → `429` with `RetryAfter` carried; each with its own alert key
- [x] `429` with `RetryAfter` 0 maps to the no-seconds alert key
- [x] Not handled (`handled=false`): `ErrUnavailable`, `500`, `409` with another code, `401` with code `unauthorized`, a plain `error`, and an `APIError` with `Code: "unknown"` (partial shape, L-007)
- [x] The API `Message` never appears in any returned value
- [x] Alert keys exist in `pt-BR.json`
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): map API errors to form alerts`

---

### T11: Call the auth endpoints from a typed Model

**What**: `Model.Register(ctx, in)` posts to `/auth/register`; `Model.Login(ctx, in)` posts to `/auth/login` and returns the token.
**Where**: `front-end/src/modules/auth/model.go`
**Depends on**: None
**Reuses**: `apiclient.Client.Do`
**Requirement**: AUTH-02, AUTH-10

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests against `httptest`: request path, method, JSON body keys (`username`, `email`, `password` and `email`, `password`) and no `Authorization` header
- [x] `201` returns nil; `200 {"token":"t"}` returns `t`; `200` with no `token` field returns an error
- [x] An `APIError` and `ErrUnavailable` from the client come back unchanged for `errors.As` / `errors.Is`
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): add auth API model`

---

### T12: Render the register page

**What**: `RegisterPage(vm)` renders `ui/register.html` in `layout.Auth` with catalog text, field errors, a form alert, kept values and ARIA links.
**Where**: `front-end/src/modules/auth/view.templ`
**Depends on**: T9, T10
**Reuses**: `layout.Auth`, mock classes, `i18n.T`
**Requirement**: AUTH-01, AUTH-08, AUTH-30

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Test compares form, field names, input types, `autocomplete`, `required`, `minlength`, `maxlength` and class list with `ui/register.html`
- [x] With sentinel catalog, no literal text appears
- [x] Re-render with errors: `username` and `email` values present; the `password` input has no `value`
- [x] Each errored input has `aria-invalid="true"` and an `aria-describedby` that points to an existing error element id; a non-errored input has neither
- [x] A form alert renders with `role="alert"`; none when `AlertKey` is empty
- [x] Exactly one `<h1>` (audit helper)
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): add register page view`

---

### T13: Render the login page

**What**: `LoginPage(vm)` renders `ui/login.html` in `layout.Auth` with the same error, alert and ARIA rules and an optional "account created" toast.
**Where**: `front-end/src/modules/auth/login.templ`
**Depends on**: T5, T9, T12
**Reuses**: the field markup of `view.templ`, `PageVM.ToastKey`
**Requirement**: AUTH-09, AUTH-08, AUTH-15, AUTH-30

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Test compares form, fields and classes with `ui/login.html`
- [x] With sentinel catalog, no literal text appears
- [x] Re-render keeps `email`; the `password` input has no `value`
- [x] ARIA wiring and `role="alert"` as in T12
- [x] With `Registered: true` the toast holds the catalog text of `auth.registered`; without it the toast is empty
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): add login page view`

---

### T14: Render the logout control

**What**: `LogoutAction()` renders a `POST /logout` form with a button named by catalog key `layout.logout`.
**Where**: `front-end/src/modules/auth/logout.templ`
**Depends on**: None
**Reuses**: `layout.logout` key, mock `.btn` classes
**Requirement**: AUTH-19

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Test: form `method="post"` `action="/logout"` holds one `<button type="submit">` whose accessible name is the catalog text; no literal text with the sentinel catalog
- [x] Button hit area rule (24 × 24) comes from the shared class already covered by F1
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Complete
**Commit**: `feat(front-end): add logout action component`

---

### T15: Serve register

**What**: `Handler` with `GET /register` and `POST /register`: 64 KiB body cap, validate, call Model, map errors, redirect on success; a shared form-reading helper for T16.
**Where**: `front-end/src/modules/auth/handler.go`
**Depends on**: T2, T3, T4, T6, T9, T10, T11, T12
**Reuses**: `httpx.Render`, `errorpage.Fail`, `session.Manager`
**Requirement**: AUTH-01, AUTH-02, AUTH-03, AUTH-04, AUTH-05, AUTH-06, AUTH-07, AUTH-08, AUTH-24, AUTH-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Integration tests with a fake API: valid post → `303` `/login?registered=1`, no `Set-Cookie`, API hit once with the JSON body
- [x] Each invalid field (username, email, password) → `422`, body holds the Portuguese field error, API hit zero times
- [x] `409 already_exists` → `409` and the taken alert; `422 validation_failed` → `422`, generic alert, the API message text absent from the body; `409` with `{"error":{}}` or plain text → `500` page (L-007)
- [x] `ErrUnavailable` → `503` page body asserted
- [x] Re-render keeps username and email, never the password
- [x] Body of exactly 64 KiB is read; 64 KiB + 1 byte → `413` page body asserted and API hit zero times
- [x] `GET /register` → `200` form; with a `session` cookie → `303` `/`
- [x] Browser `X-Forwarded-For: 9.9.9.9` is not what the API receives; the API receives the peer host
- [x] Full gate passes

**Tests**: integration
**Gate**: full

**Status**: ✅ Complete
**Commit**: `feat(front-end): serve the register page`

---

### T16: Serve login

**What**: `GET /login` and `POST /login` on the same Handler: validate, call Model, set the cookie, redirect to `/`; show the registered toast; redirect when already signed in.
**Where**: `front-end/src/modules/auth/handler_login.go`
**Depends on**: T6, T13, T15
**Reuses**: shared form helper from T15, `Manager.Set`
**Requirement**: AUTH-09, AUTH-10, AUTH-11, AUTH-12, AUTH-13, AUTH-14, AUTH-15, AUTH-16, AUTH-24, AUTH-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Integration tests with a fake API: valid post → `303` `/`, `Set-Cookie` with the token and `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=86400`; with `Secure: true` the cookie also has `Secure`
- [x] Empty email, empty password and both empty → `422`, field errors in the body, API hit zero times
- [x] `401 invalid_credentials` → `401`, one alert, no `Set-Cookie`, email kept, the same alert for an unknown email and a wrong password
- [x] `429` with `Retry-After: 30` → `429`, alert body contains `30`; `429` without the header → the no-seconds alert (same for register)
- [x] `ErrUnavailable` → `503` page body asserted; other API errors → `500` page
- [x] `GET /login?registered=1` → toast text present; `GET /login` → empty toast; with a `session` cookie `GET /login` → `303` `/`
- [x] Body 64 KiB + 1 → `413`; the API receives the peer IP as `X-Forwarded-For`
- [x] Full gate passes

**Tests**: integration
**Gate**: full

**Status**: ✅ Complete
**Commit**: `feat(front-end): serve the login page`

---

### T17: Serve logout

**What**: `POST /logout` clears the cookie and redirects to `/login`; `GET /logout` answers `405`.
**Where**: `front-end/src/modules/auth/handler_logout.go`
**Depends on**: T6, T15
**Reuses**: `Manager.Clear`, `Handler.Routes`
**Requirement**: AUTH-17, AUTH-18

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Integration tests: `POST /logout` with and without a cookie → `303` `/login` and an expiring `session` cookie; fake API hit zero times
- [x] `GET /logout` → `405`, no `Set-Cookie`; `PUT` and `DELETE` → `405`
- [x] Full gate passes

**Tests**: integration
**Gate**: full

**Status**: ✅ Done
**Commit**: `feat(front-end): serve logout`

---

### T18: Wire auth into the app

**What**: `NewAuthClient(cfg)` builds the API client with `apiclient.DefaultTimeout`; `Run` mounts the auth routes with a `session.Manager` using `cfg.CookieSecure`.
**Where**: `front-end/src/app/app.go`
**Depends on**: T1, T3, T15, T16, T17
**Reuses**: `WithRoutes`, `NewRouter`
**Requirement**: AUTH-27, AUTH-25, AUTH-29, AUTH-12

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit test: `NewAuthClient(cfg)` uses `apiclient.DefaultTimeout` and `cfg.APIURL`
- [x] Integration test through `Run`: a fake API that sleeps past 5 s makes `POST /login` and `POST /register` answer `503` with the Portuguese page (no reduced timeout injected)
- [x] Through the real stack: register → login → a protected stub route returns its body with the token → logout → the stub redirects to `/login`; the `Set-Cookie` of login is the only place the token appears
- [x] Captured logs and response bodies of failed and successful logins and registers never contain the password or the token
- [x] `COOKIE_SECURE=true` in the config yields a `Secure` login cookie; unset yields none
- [x] Build gate passes: `go tool templ generate && gofmt -l . | (! grep .) && go vet ./... && go build ./... && go test ./... && git diff --quiet HEAD -- ui`

**Tests**: integration
**Gate**: build

**Status**: ✅ Complete
**Commit**: `feat(front-end): wire auth routes and API client`

---

## Phase Execution Map

```
Phase 1 → Phase 2 → Phase 3 → Phase 4
```

Phase 1 holds T1 to T5 (T3 needs T2, the rest are independent). Phase 2 holds T6 to T8. Phase 3 holds T9 to T17. Phase 4 holds T18.

The arrows that count are the ones in each phase's Execution Plan block above.

Execution is strictly sequential - there is no intra-phase parallelism. 18 tasks pack into 3 batches of whole phases: Phase 1 + Phase 2 (8 tasks), Phase 3 (9 tasks), Phase 4 (1 task, ends with the Verifier). The sub-agent offer is made at Execute.

---

## Task Granularity Check

| Task | Scope | Status |
|------|-------|--------|
| T1 | 1 config field | ✅ Granular |
| T2 | 2 tiny functions, one file | ✅ Granular |
| T3 | 1 header in `Do` | ✅ Granular |
| T4 | 1 error page entry | ✅ Granular |
| T5 | 1 layout field | ✅ Granular |
| T6 | 1 type, 3 cohesive methods | ✅ Granular |
| T7 | 3 small cohesive pieces of one concern | ⚠️ OK, cohesive |
| T8 | 1 method | ✅ Granular |
| T9 | 2 validators, one file | ✅ Granular |
| T10 | 1 function | ✅ Granular |
| T11 | 2 calls, one file | ✅ Granular |
| T12, T13 | 1 page each | ✅ Granular |
| T14 | 1 component | ✅ Granular |
| T15, T16, T17 | 1 route group each | ✅ Granular |
| T18 | 1 wiring function | ✅ Granular |

## Diagram-Definition Cross-Check

Run `validate_tasks.py` for the exact result (see the chat report). The Phase 3 diagram lists every `Depends on` of T9 to T17; T1 to T5 are independent or listed in Phase 1.

## Test Co-location Validation

| Task | Code Layer | Matrix Requires | Task Says | Status |
|------|------------|-----------------|-----------|--------|
| T1 | `shared/config`, `cmd/web` | unit + e2e | e2e | ✅ OK |
| T2, T3 | `shared/apiclient` | unit | unit | ✅ OK |
| T4 | `shared/errorpage` | unit | unit | ✅ OK |
| T5 | `shared/layout` | unit | unit | ✅ OK |
| T6, T7, T8 | `shared/session` | unit | unit | ✅ OK |
| T9, T10, T11 | auth ViewModel, Model | unit | unit | ✅ OK |
| T12, T13, T14 | auth views | unit | unit | ✅ OK |
| T15, T16, T17 | auth handler | integration | integration | ✅ OK |
| T18 | `app` wiring | integration | integration | ✅ OK |

## Requirement Coverage

| Requirement | Tasks |
|-------------|-------|
| AUTH-01 | T12, T15 |
| AUTH-02 | T11, T15 |
| AUTH-03, AUTH-04, AUTH-05 | T9, T15 |
| AUTH-06, AUTH-07 | T10, T15 |
| AUTH-08 | T12, T13, T15 |
| AUTH-09 | T13, T16 |
| AUTH-10 | T11, T16 |
| AUTH-11 | T6, T16 |
| AUTH-12 | T6, T16, T18 |
| AUTH-13 | T9, T16 |
| AUTH-14 | T10, T16 |
| AUTH-15 | T5, T13, T16 |
| AUTH-16 | T10, T16 |
| AUTH-17 | T6, T17 |
| AUTH-18 | T17 |
| AUTH-19 | T14 |
| AUTH-20, AUTH-21, AUTH-22 | T7 |
| AUTH-23 | T8 |
| AUTH-24 | T15, T16 |
| AUTH-25, AUTH-26 | T2, T3, T15, T18 |
| AUTH-27 | T18 |
| AUTH-28 | T4, T15, T16 |
| AUTH-29 | T18 |
| AUTH-30 | T12, T13 |
| AUTH-31 | T1 |

**Coverage:** 31 total, 31 mapped to tasks, 0 unmapped.

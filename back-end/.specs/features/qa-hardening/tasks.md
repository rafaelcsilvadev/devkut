# QA Hardening Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/qa-hardening/design.md`
**Status**: Draft

---

## Test Coverage Matrix

> Generated from the spec, the existing `back-end/tests/` tree and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config or CI - strong defaults applied, same matrix as `http-hardening`. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Shared middleware and helpers (httpx, apperr) | unit | All branches; 1:1 to spec ACs; every listed edge case | `back-end/tests/shared/<pkg>/*_test.go` | `cd back-end && go test ./tests/shared/...` |
| Service (posts) | unit | All branches; 1:1 to spec ACs; every listed edge case | `back-end/tests/modules/posts/service/*_test.go` | `cd back-end && go test ./tests/modules/posts/...` |
| Controller | integration | Every route in scope: happy + edge + error paths; `httptest`, real service, fake repositories that fail the test if called on denied paths | `back-end/tests/modules/<module>/controller/*_test.go` | `cd back-end && go test ./tests/modules/...` |
| App wiring and server | integration | Real HTTP against real PostgreSQL (testcontainers); every wired behavior observable from outside | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| README and docs | none | Build gate only | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI, no golangci-lint) - confirm before Execute.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with shared, service and controller tests only (no Docker) | `cd back-end && go test ./tests/shared/... ./tests/modules/...` |
| Full | Tasks with app-level tests (needs Docker) | `cd back-end && go test ./...` |
| Build | End of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: JSON-only bodies

The 415 error, the test-only prerequisite, and the check in the shared decoder.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1
T2
T1 → T3
T2 → T3
```

### Phase 2: Per-IP login cap

The second limiter in the auth controller and its wiring.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T3 → T4
T3 → T5
T4 → T5
```

### Phase 3: Input and server limits

Post text rules, strict feed query and the header cap. Independent of each other.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T6
T7
T8
```

### Phase 4: Documentation

The deployment note the spec requires.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T5 → T9
T3 → T9
T8 → T9
```

---

## Task Breakdown

### T1: Add the 415 error kind and sentinel

**What**: `KindUnsupportedMediaType` and `ErrUnsupportedMediaType` (`unsupported_media_type`, "content type must be application/json").
**Where**: `back-end/src/shared/apperr/apperr.go`
**Depends on**: None
**Reuses**: existing `New` and sentinel pattern
**Requirement**: QAH-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: unit test fails before the change (symbol missing)
- [x] Unit test: the sentinel exposes the exact kind, code and message from the design
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add unsupported media type error`

---

### T2: Send Content-Type in the existing JSON tests

**What**: Every existing test request that carries a JSON body sets `Content-Type: application/json`, so the T3 check does not break them. Test-only change; behavior unchanged and the suite stays green on the current code.
**Where**: `back-end/tests/`
**Depends on**: None
**Reuses**: the nine test files that build JSON requests (`tests/modules/auth/controller/*`, `tests/modules/posts/controller/post_test.go`, `tests/modules/likes/controller/like_test.go`, `tests/shared/httpx/*`, `tests/app/*`); shared helpers where one already exists
**Requirement**: QAH-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Every request with a body in the test tree sets the header, through a helper where several tests repeat the same request code
- [x] Gate passes: `go test ./...`
- [x] Test count unchanged: no test deleted, skipped or weakened
- [x] Diff touches only files under `back-end/tests/`

**Tests**: none
**Gate**: full
**Commit**: `test(back-end): send Content-Type on JSON test requests`

---

### T3: Require application/json in the shared decoder

**What**: `DecodeJSON` parses `Content-Type` with `mime.ParseMediaType`; an empty, malformed or non-`application/json` value drains the body and returns `ErrPayloadTooLarge` if the drain hits the size limit, otherwise `ErrUnsupportedMediaType`. `statusByKind` maps the new kind to 415.
**Where**: `back-end/src/shared/httpx/response.go`
**Depends on**: T1, T2
**Reuses**: the existing bounded drain and `isTooLarge`
**Requirement**: QAH-03, QAH-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: tests fail before the change for the right reason (`text/plain` returns the old result)
- [x] Unit tests in `tests/shared/httpx`: `text/plain`, `application/x-www-form-urlencoded`, missing header and a malformed value each give `ErrUnsupportedMediaType` and leave the target untouched; `Application/JSON`, `application/json; charset=utf-8` decode; wrong type with a body over 1 MiB gives `ErrPayloadTooLarge`; `statusByKind` gives 415
- [x] Controller tests: `POST /auth/register`, `POST /auth/login` and `POST /posts` each return 415 `unsupported_media_type` for `text/plain`, with the fake hasher and repositories failing the test if called
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): require application/json on JSON request bodies`

---

### T4: Add the per-IP login limiter to the auth controller

**What**: `RateLimits.LoginIP`; `Login` calls `throttle` on it with the client IP after decode and before the email+IP limiter, and returns on rejection.
**Where**: `back-end/src/modules/auth/controller/auth.go`
**Depends on**: T3
**Reuses**: `throttle`, `ratelimit.Limiter`, the fake-clock pattern in `rate_limit_test.go`
**Requirement**: QAH-01, QAH-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the 31-email test fails before the change (31st returns 401)
- [x] Controller tests with a fake clock: 31 logins from one IP with 31 different emails give 30 `invalid_credentials` and then 429 `rate_limited` with `Retry-After`, and the fake hasher and repository are not called for the 31st
- [x] Controller tests: a new window accepts the IP again; a second IP is unaffected; one email from one IP still hits 429 on the 11th request (pair limit kept); the pair limiter is not consulted once the IP limiter rejects
- [x] Controller test: a wrong `Content-Type` login over the IP limit still answers 415 and uses no slot
- [x] Controller test: the rejection logs one `rate_limited` line with `request_id`, route and client IP, and no email, password or token
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): cap login attempts per client IP`

---

### T5: Wire the per-IP limiter into the app

**What**: `app.Run` builds `ratelimit.New(30, time.Minute, time.Now)` as `LoginIP` and passes it in `RateLimits`.
**Where**: `back-end/src/app/app.go`
**Depends on**: T3, T4
**Reuses**: `tests/app` helpers; real PostgreSQL
**Requirement**: QAH-01, QAH-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the app test fails before the wiring (31st login still 401)
- [x] App test over real HTTP: 31 logins with 31 different emails from one IP return 429 on the 31st with `Retry-After`
- [x] App test: with `TrustForwardedFor` true, two different right-most `X-Forwarded-For` values have separate per-IP allowances
- [x] App test: `POST /posts` with `text/plain` returns 415 through the full chain
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): wire the per-IP login cap into the app`

---

### T6: Reject unreadable and invisible post text

**What**: `validatePostText` rejects U+FFFD with `text contains invalid characters` and rejects text with no rune outside whitespace, Unicode Cf and control, with `text must contain a visible character`.
**Where**: `back-end/src/modules/posts/service/post.go`
**Depends on**: None
**Reuses**: the existing rune loop and `apperr.Validation`
**Requirement**: QAH-05, QAH-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the `​`-only and U+FFFD tests fail before the change (both stored)
- [x] Unit tests: `​​`, `﻿`, U+FFFD alone, text with U+FFFD among letters, and a lone-surrogate-derived U+FFFD each give 422 with the exact message and store nothing
- [x] Unit tests: an emoji ZWJ sequence, `a​`, and one visible rune followed by 279 `​` are accepted; 281 visible characters give the existing length message; empty, whitespace-only and control-character text keep their old messages
- [x] Controller test: raw `\xff` bytes and a `\ud800` escape in the JSON body return 422 `validation_failed`
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): reject invisible and malformed post text`

---

### T7: Parse the feed query strictly

**What**: `Feed` calls `url.ParseQuery(r.URL.RawQuery)`; an error writes 400 `bad_request` (`malformed request`) before the service runs; otherwise it uses the first `cursor` value.
**Where**: `back-end/src/modules/posts/controller/post.go`
**Depends on**: None
**Reuses**: `httpx.WriteError`, `apperr.New`
**Requirement**: QAH-08

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the `?cursor=%zz` test fails before the change (returns 200)
- [x] Controller tests: `?cursor=%zz` and `?a=1;b=2` return 400 `bad_request` and the fake repository is not called; `?x=1`, no query and `?cursor=` return the first page; `?cursor=a&cursor=b` still returns 400 `invalid_cursor`; a parseable invalid cursor still returns 400 `invalid_cursor`
- [x] Gate passes: `go test ./tests/shared/... ./tests/modules/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): reject malformed feed query strings`

---

### T8: Cap request header size

**What**: `NewServer` sets `MaxHeaderBytes` to the new `MaxHeaderBytes = 16 << 10` constant.
**Where**: `back-end/src/app/server.go`
**Depends on**: None
**Reuses**: `tests/app/server_test.go` helpers
**Requirement**: QAH-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the field test and the 431 test fail before the change
- [x] App test: `NewServer(...).MaxHeaderBytes == 16384`
- [x] App test over a real listener: `GET /healthz` with a 24 KiB header returns 431 and is not routed; a normal request and one with headers near 16 KiB return 200; `/healthz` and a protected-style route (`/posts` with an `Authorization` header) behave the same on a stub handler, because the cap lives on `http.Server`, not in routing
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): cap request header size at 16 KiB`

---

### T9: Document the new limits for deployment

**What**: A short README section: JSON endpoints need `Content-Type: application/json`, the per-IP login cap is 30 per minute and needs `TRUST_FORWARDED_FOR=true` with a front-end that forwards the real client IP, and headers are capped at 16 KiB.
**Where**: `README.md`
**Depends on**: T3, T5, T8
**Reuses**: existing README structure
**Requirement**: QAH-01, QAH-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] The three notes are present and match the spec numbers
- [x] Gate passes: `go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...`
- [x] No other file changed

**Tests**: none
**Gate**: build
**Commit**: `docs: document content type, login cap and header limit`

---

## Phase Execution Map

```
Phase 1 > Phase 2 > Phase 3 > Phase 4

Phase 1:  T1, T2, T3
Phase 2:  T4, T5
Phase 3:  T6, T7, T8
Phase 4:  T9
```

Execution is strictly sequential within and across phases. Nine tasks pack into two batches of about 7 (Phases 1-2 with 5 tasks, then Phases 3-4 with 4), so the Execute step offers batch sub-agents.

---

## Validation Tables

### Task Granularity

| Task | Scope | Status |
| ---- | ----- | ------ |
| T1 | 1 sentinel in one file | ✅ Granular |
| T2 | Test-only header addition, one concern | ✅ Granular (many files, no behavior) |
| T3 | 1 function plus 1 map entry, one file | ✅ Granular |
| T4 | 1 handler change plus 1 struct field, one file | ✅ Granular |
| T5 | 1 wiring line, one file | ✅ Granular |
| T6 | 1 function, one file | ✅ Granular |
| T7 | 1 handler, one file | ✅ Granular |
| T8 | 1 constructor field, one file | ✅ Granular |
| T9 | 1 README section | ✅ Granular |

### Diagram-Definition Cross-Check

| Task | Depends On (task body) | Diagram Shows | Status |
| ---- | ---------------------- | ------------- | ------ |
| T1 | None | none | ✅ Match |
| T2 | None | none | ✅ Match |
| T3 | T1, T2 | T1, T2 | ✅ Match |
| T4 | T3 | T3 | ✅ Match |
| T5 | T3, T4 | T3, T4 | ✅ Match |
| T6 | None | none | ✅ Match |
| T7 | None | none | ✅ Match |
| T8 | None | none | ✅ Match |
| T9 | T3, T5, T8 | T5, T3, T8 | ✅ Match |

### Test Co-location

| Task | Layer | Matrix says | Task `Tests` | Status |
| ---- | ----- | ----------- | ------------ | ------ |
| T1 | apperr | unit | unit | ✅ |
| T2 | tests only | none | none | ✅ |
| T3 | httpx | unit | unit | ✅ |
| T4 | Controller | integration | integration | ✅ |
| T5 | App wiring | integration | integration | ✅ |
| T6 | Service | unit | unit | ✅ |
| T7 | Controller | integration | integration | ✅ |
| T8 | App wiring and server | integration | integration | ✅ |
| T9 | Docs | none | none | ✅ |

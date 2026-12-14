# Input Hardening Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/input-hardening/design.md`
**Status**: Implemented

---

## Test Coverage Matrix

> Generated from the spec, the existing `back-end/tests/` tree and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config or CI - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Service | unit | All branches; 1:1 to spec ACs; every listed edge case; fake repositories | `back-end/tests/modules/<module>/service/*_test.go` | `cd back-end && go test ./tests/modules/posts/service/... ./tests/modules/auth/service/...` |
| Controller / router | integration | Every route in scope: happy + edge + error paths; `httptest` through the real router, real services, fake repositories | `back-end/tests/modules/<module>/controller/*_test.go` | `cd back-end && go test ./tests/modules/posts/controller/... ./tests/modules/auth/controller/...` |
| Utility (security, cursor) | unit | All branches | `back-end/tests/modules/<module>/<pkg>/*_test.go` | `cd back-end && go test ./tests/modules/auth/security/... ./tests/modules/posts/service/...` |
| App wiring | integration | Real HTTP against real PostgreSQL (testcontainers) | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |

## Gate Check Commands

> Generated from the repo (no CI, no golangci-lint) - confirm before Execute.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with service, hasher and controller tests only (no Docker) | `cd back-end && go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/modules/auth/service/... ./tests/modules/auth/security/... ./tests/modules/auth/controller/...` |
| Full | Tasks with app-level tests (needs Docker) | `cd back-end && go test ./...` |
| Build | End of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Post input (posts module)

Post text and cursor guards. Red tests against real PostgreSQL come first.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1
T2
```

### Phase 2: Auth input (auth module)

Email bounds and the long-password check.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T3
T4
```

---

## Task Breakdown

### T1: Reject unsafe post text

**What**: `validatePostText` rejects NUL, control characters other than `\t \n \r`, and bidi override/isolate characters; emoji joiners and newlines still pass.
**Where**: `back-end/src/modules/posts/service/post.go`
**Depends on**: None
**Reuses**: `apperr.Validation`; existing `Create` flow
**Requirement**: INP-01, INP-02, INP-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] **Red first**: `tests/app/input_hardening_test.go` POSTs `{"text":"a\u0000b"}` through the real app and PostgreSQL; run before any production change; the observed status is recorded in the commit body (hypothesis: 500; any status other than 422 is red)
- [x] Service unit tests: NUL, `U+0001`, `U+007F`, `U+0085` rejected; `\t`, `\n`, `\r\n` inside the text accepted unchanged; each of `U+202A`-`U+202E` and `U+2066`-`U+2069` rejected; family emoji with `U+200D` and `U+FE0F` accepted and stored unchanged; whitespace plus NUL rejected with the same 422
- [x] Every rejection is 422 `validation_failed` and the fake repository records zero stored posts
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `fix(back-end): reject control and bidi characters in post text`

---

### T2: Bound the feed cursor

**What**: `DecodeCursor` rejects cursors over 256 characters and timestamps with year 0000 as `ErrInvalidCursor`.
**Where**: `back-end/src/modules/posts/service/cursor.go`
**Depends on**: None
**Reuses**: `apperr.ErrInvalidCursor`; `tests/app/input_hardening_test.go` from T1
**Requirement**: INP-04, INP-05

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] **Red first**: app-level test GETs `/feed?cursor=<base64url of "0000-01-01T00:00:00Z|<uuid>">`; run before the change; observed status recorded in the commit body (hypothesis: 500)
- [x] Unit tests: year 0000 rejected; 257-character string rejected before decoding; a 256-character valid cursor accepted; a service-issued cursor round-trips; year 9999 cursor returns a page without error
- [x] Rejections are 400 `invalid_cursor` through the real app
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `fix(back-end): bound the feed cursor length and year`

---

### T3: Bound the email

**What**: `validEmail` rejects addresses over 254 bytes and domains without a dot, after normalization.
**Where**: `back-end/src/modules/auth/service/auth.go`
**Depends on**: None
**Reuses**: existing `Register` normalization and `apperr.Validation("email is not valid")`
**Requirement**: INP-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: `a@b` and `user@localhost` rejected; 255-byte address rejected; 254-byte address accepted; `USER@Example.COM` lowercased then accepted; normal address accepted as before
- [x] Rejections are 422 `validation_failed`
- [x] Gate passes: `go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/modules/auth/service/... ./tests/modules/auth/security/... ./tests/modules/auth/controller/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): bound email length and require a dotted domain`

---

### T4: Treat over-long login passwords as wrong passwords

**What**: Characterize login with a password over 72 bytes; add an early `false` in `Compare` only if the characterization is red.
**Where**: `back-end/src/modules/auth/security/hasher.go`
**Depends on**: None
**Reuses**: `tests/modules/auth/fakes`; real hasher at `bcrypt.MinCost`
**Requirement**: INP-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] **Characterize first**: controller test logs in with a 100-byte password for a known and an unknown email; both must be 401 `invalid_credentials` with identical bodies and never 5xx; run before any production change and record the result
- [x] If green before the change: commit the test alone as `test(back-end): ...` and leave `hasher.go` untouched; if red: add the guard and commit as `fix`
- [x] Hasher unit test: `Compare` returns false for a 73-byte password against a valid hash of a 72-byte prefix
- [x] Gate passes: `go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/modules/auth/service/... ./tests/modules/auth/security/... ./tests/modules/auth/controller/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `fix(back-end): reject over-long login passwords like any wrong password`

---

## Phase Execution Map

```
Phase 1 > Phase 2

Phase 1:  T1, T2
Phase 2:  T3, T4
```

Execution is strictly sequential within and across phases.

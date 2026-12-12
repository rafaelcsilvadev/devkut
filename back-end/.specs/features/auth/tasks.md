# Auth Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/auth/design.md`
**Status**: Draft

---

## Test Coverage Matrix

> Generated from the spec, `.specs/features/foundation/design.md` and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config yet - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Service | unit | All branches; 1:1 to spec ACs; every listed edge case; fake repositories | `back-end/tests/modules/auth/service/*_test.go` | `cd back-end && go test ./tests/modules/auth/service/...` |
| Controller / router / middleware | integration | Every route in scope: happy + edge + error paths; `httptest` through the real router, real services, fake repositories | `back-end/tests/modules/auth/controller/*_test.go` | `cd back-end && go test ./tests/modules/auth/controller/...` |
| Repository (postgres) | integration | Key query paths, error paths, constraints; real PostgreSQL via testcontainers | `back-end/tests/modules/auth/repository/*_test.go` | `cd back-end && go test ./tests/modules/auth/repository/...` |
| Utility (token, security, cursor; shared: config, httpx, db runner) | unit | All branches | `back-end/tests/modules/auth/<pkg>/*_test.go`, shared in `back-end/tests/shared/<pkg>/*_test.go` | `cd back-end && go test ./tests/modules/auth/... ./tests/shared/...` |
| App wiring | integration | Boots against real PostgreSQL, serves, shuts down | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| Model / interfaces / SQL schema / Docker files | none | Build gate only; schema is exercised by repository tests | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI yet) - confirm before Execute. No `golangci-lint` installed, so lint = `go vet` + `gofmt`.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with unit/service/controller tests only (no Docker) | `cd back-end && go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...` |
| Full | Tasks with repository or app integration tests (needs Docker) | `cd back-end && go test ./...` |
| Build | Model/interface/schema/Docker tasks and end of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Schema and contracts

Users table, model, repository interface.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1
T1 → T2
T2 → T3
```

### Phase 2: Persistence and security

Postgres repository, JWT, bcrypt.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T3 → T4
T1 → T5
T1 → T6
```

### Phase 3: Service

Register and login rules.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T3 → T7
T6 → T7
T5 → T8
T7 → T8
```

### Phase 4: HTTP

Controller, auth middleware, router and wiring.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T8 → T9
T5 → T10
T3 → T10
T9 → T11
T10 → T11
T4 → T12
T11 → T12
```

---

## Task Breakdown

### T1: Create users migration

**What**: `0001_users.up.sql` / `.down.sql` and `src/shared/migrations/embed.go` exporting `FS` with `go:embed *.sql`; `app.Run` uses it.
**Where**: `back-end/src/shared/migrations/embed.go`
**Depends on**: None
**Reuses**: Foundation design patterns
**Requirement**: AUTH-01, AUTH-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Schema matches `auth/design.md` including the `lower(username)` unique index
- [x] `app.Run` migrates `migrations.FS` (guard from foundation T7 removed)
- [x] Test in `tests/app`: `Run` against the container applies the migration (users table exists); closes the foundation validation gap on the untested migrate branch
- [ ] Applying up then down on the container works (checked in T4 tests)
- [x] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `feat(back-end): add users migration`

---

### T2: Create User model

**What**: `model.User{ID, Username, Email, PasswordHash (json:"-"), CreatedAt}`.
**Where**: `back-end/src/modules/auth/model/user.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: AUTH-01

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Compiles; `PasswordHash` is excluded from JSON
- [ ] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `feat(back-end): add user model`

---

### T3: Create UserRepository interface

**What**: `Create`, `GetByEmail`, `GetByID` as in the design, plus an in-memory fake in `tests/modules/auth/fakes/user_repository.go` that mimics duplicate email and case-insensitive username.
**Where**: `back-end/src/modules/auth/repository/user.go`
**Depends on**: T2
**Reuses**: Foundation design patterns
**Requirement**: AUTH-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Interface and fake compile; fake returns `ErrAlreadyExists` for duplicate email and for username differing only by case
- [ ] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `feat(back-end): add user repository contract and fake`

---

### T4: Implement Postgres UserRepository

**What**: pgx implementation; unique violation `23505` -> `ErrAlreadyExists`; missing row -> `NotFound` `user_not_found`.
**Where**: `back-end/src/modules/auth/repository/postgres/user.go`
**Depends on**: T3
**Reuses**: Foundation design patterns
**Requirement**: AUTH-02, AUTH-07 (user lookup by id)

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests on the real container: create + get by email + get by id
- [ ] Duplicate email and duplicate username (different case) return `ErrAlreadyExists`
- [ ] Unknown id and unknown email return `user_not_found`
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): add postgres user repository`

---

### T5: Create JWT issuer and verifier

**What**: HS256, `sub` = user id, 24h `exp`, injectable clock; verifier rejects other algorithms (including `none`), expired and tampered tokens.
**Where**: `back-end/src/modules/auth/token/jwt.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: AUTH-04, AUTH-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests: round trip, expiry at 24h boundary, tampered signature, wrong alg, `none` alg, wrong secret
- [ ] Gate passes: `go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add JWT issue and verify`

---

### T6: Create bcrypt hasher

**What**: `security.Hasher` interface (`Hash`, `Compare`) with a bcrypt implementation; cost configurable so tests use `MinCost`.
**Where**: `back-end/src/modules/auth/security/hasher.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: AUTH-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests: hash differs from plaintext and between calls, compare accepts right and rejects wrong password
- [ ] Gate passes: `go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add bcrypt hasher`

---

### T7: Implement AuthService.Register

**What**: Normalize email and username, validate (username 3-30 `[a-zA-Z0-9_]`, email via `net/mail`, password >= 8), hash, create. Fake repo + fake hasher.
**Where**: `back-end/src/modules/auth/service/auth.go`
**Depends on**: T3, T6
**Reuses**: Foundation design patterns
**Requirement**: AUTH-01, AUTH-02, AUTH-03, AUTH-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] One test per AC and per rule boundary: username 2/3/30/31 chars, bad characters, email without `@`, password 7/8 chars, missing fields
- [ ] Email stored lowercase and trimmed; duplicate returns `ErrAlreadyExists`; stored value is the hash, never the password
- [ ] Gate passes: `go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add user registration service`

---

### T8: Implement AuthService.Login

**What**: Lookup by normalized email, compare hash, issue token; unknown email and wrong password return the same `ErrInvalidCredentials`, with a dummy compare on unknown email.
**Where**: `back-end/src/modules/auth/service/auth.go (modify)`
**Depends on**: T5, T7
**Reuses**: Foundation design patterns
**Requirement**: AUTH-04, AUTH-05

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests: success returns a token the verifier accepts for that user id; wrong password and unknown email return identical errors; dummy compare is invoked on unknown email (fake hasher counter)
- [ ] Gate passes: `go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add login service`

---

### T9: Create AuthController

**What**: `Register` -> 201 `{id, username, email}`; `Login` -> 200 `{token}`; errors through `httpx.WriteError`.
**Where**: `back-end/src/modules/auth/controller/auth.go`
**Depends on**: T8
**Reuses**: Foundation design patterns
**Requirement**: AUTH-01, AUTH-02, AUTH-03, AUTH-04, AUTH-05

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] httptest: 201 without password data in body, 409, 422 (missing email, short password), 200 with token, 401 identical for both failure causes, 400 `bad_request` for invalid JSON
- [ ] Gate passes: `go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): add auth controller`

---

### T10: Create auth middleware

**What**: Bearer token -> verify -> `UserRepository.GetByID` -> user id in context (`httpx.UserID`); any failure is 401 `unauthorized`.
**Where**: `back-end/src/modules/auth/middleware/auth.go`
**Depends on**: T5, T3
**Reuses**: Foundation design patterns
**Requirement**: AUTH-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] httptest: missing header, wrong scheme, malformed, expired, tampered, valid token for deleted user all return 401 `unauthorized`; valid token reaches the handler with the right user id
- [ ] Gate passes: `go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): add auth middleware`

---

### T11: Create router with default-deny auth

**What**: `controller.NewRouter(Deps)` builds the ServeMux, registers the auth routes, and wraps everything except the public allowlist (`POST /auth/register`, `POST /auth/login`, `GET /healthz`) in the auth middleware, including unknown paths.
**Where**: `back-end/src/app/router.go`
**Depends on**: T9, T10
**Reuses**: Foundation design patterns
**Requirement**: AUTH-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] httptest: allowlisted routes work without token; an unregistered path and a registered protected path without token both return 401
- [ ] Register -> login -> call a protected stub route with the token returns 200
- [ ] Gate passes: `go test ./tests/modules/auth/service/... ./tests/modules/auth/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): add router with default-deny auth`

---

### T12: Wire auth in app.Run

**What**: Build repository, hasher, issuer, services and controllers in `app.Run` and serve the router (`src/app/app.go` also receives the new deps).
**Where**: `back-end/src/app/app.go (modify)`
**Depends on**: T4, T11
**Reuses**: Foundation design patterns
**Requirement**: AUTH-01, AUTH-04, AUTH-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] App test against real PostgreSQL over real HTTP: register, login, protected route 401 without token and 200 with it, duplicate register 409
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): wire auth into the application`

---

## Phase Execution Map

```
Phase 1 > Phase 2 > Phase 3 > Phase 4

Phase 1:  T1, T2, T3
Phase 2:  T4, T5, T6
Phase 3:  T7, T8
Phase 4:  T9, T10, T11, T12
```

Execution is strictly sequential within and across phases.

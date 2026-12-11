# Foundation Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/foundation/design.md`
**Status**: Draft

---

## Test Coverage Matrix

> Generated from the spec, `.specs/features/foundation/design.md` and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config yet - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Service | unit | All branches; 1:1 to spec ACs; every listed edge case; fake repositories | `back-end/tests/service/*_test.go` | `cd back-end && go test ./tests/service/...` |
| Controller / router / middleware | integration | Every route in scope: happy + edge + error paths; `httptest` through the real router, real services, fake repositories | `back-end/tests/controller/*_test.go` | `cd back-end && go test ./tests/controller/...` |
| Repository (postgres) | integration | Key query paths, error paths, constraints; real PostgreSQL via testcontainers | `back-end/tests/repository/*_test.go` | `cd back-end && go test ./tests/repository/...` |
| Utility (token, config, httpx, cursor, security, db runner) | unit | All branches | `back-end/tests/unit/<pkg>/*_test.go` | `cd back-end && go test ./tests/unit/...` |
| App wiring | integration | Boots against real PostgreSQL, serves, shuts down | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| Model / interfaces / SQL schema / Docker files | none | Build gate only; schema is exercised by repository tests | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI yet) - confirm before Execute. No `golangci-lint` installed, so lint = `go vet` + `gofmt`.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with unit/service/controller tests only (no Docker) | `cd back-end && go test ./tests/service/... ./tests/controller/... ./tests/unit/...` |
| Full | Tasks with repository or app integration tests (needs Docker) | `cd back-end && go test ./...` |
| Build | Model/interface/schema/Docker tasks and end of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Scaffold

Module, shared error type, HTTP helpers, config.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1
T1 → T2
T2 → T3
T1 → T4
```

### Phase 2: Platform

Database pool and migration runner.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1 → T5
T5 → T6
```

### Phase 3: Entry and infra

App entry point, Docker image, compose.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T4 → T7
T6 → T7
T7 → T8
T8 → T9
```

---

## Task Breakdown

### T1: Create Go module and directory skeleton

**What**: `go mod init devkurt/back-end` and the empty package folders from the design (`cmd/api`, `internal/*`, `migrations`, `tests/*`), a `.gitignore` for build output, and a `cmd/api/main.go` that only prints and exits 0.
**Where**: `back-end/go.mod`
**Depends on**: None
**Reuses**: Foundation design patterns
**Requirement**: OPS-02 (support)

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] `go build ./...` succeeds from `back-end/`
- [x] Folder layout matches `foundation/design.md`
- [x] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `chore(back-end): scaffold Go module and layout`

---

### T2: Create apperr package

**What**: Typed application error with Kind, Code, Message, `New`, and the sentinels from the design (`ErrAlreadyExists`, `ErrInvalidCredentials`, `ErrUnauthorized`, `ErrPostNotFound`, `ErrInvalidCursor`, `ErrBadRequest`, `Validation(msg)`).
**Where**: `back-end/internal/apperr/apperr.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: Assumption: Error body

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests in `tests/unit/apperr` assert `errors.As` works and each sentinel has the expected Kind and Code
- [ ] Gate passes: `go test ./tests/service/... ./tests/controller/... ./tests/unit/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add typed application errors`

---

### T3: Create httpx JSON and error helpers

**What**: `WriteJSON`, `DecodeJSON` (invalid JSON -> `ErrBadRequest`) and `WriteError` mapping Kind to 400/401/404/409/422 and unknown errors to 500 `internal_error` with a generic message.
**Where**: `back-end/internal/httpx/response.go`
**Depends on**: T2
**Reuses**: Foundation design patterns
**Requirement**: Assumption: Error body

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests assert body shape `{"error":{"code","message"}}` for every Kind and that a plain `errors.New` becomes 500 without leaking its text
- [ ] `DecodeJSON` rejects malformed JSON and trailing garbage
- [ ] Gate passes: `go test ./tests/service/... ./tests/controller/... ./tests/unit/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add JSON response and error mapping helpers`

---

### T4: Create config loader

**What**: `Load(getenv func(string) string) (Config, error)` reading `DATABASE_URL`, `JWT_SECRET` (>= 32 bytes) and `PORT` (default 8080).
**Where**: `back-end/internal/config/config.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: OPS-04 (support)

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests: missing `DATABASE_URL`, missing or short `JWT_SECRET`, default port, explicit port, invalid port all behave as designed
- [ ] Gate passes: `go test ./tests/service/... ./tests/controller/... ./tests/unit/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add environment config loader`

---

### T5: Create database pool and testdb helper

**What**: `db.NewPool(ctx, url)` pings and wraps the cause in the error; `tests/testdb` starts one PostgreSQL testcontainer per test binary and returns its URL.
**Where**: `back-end/internal/platform/db/pool.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: OPS-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Test against the real container: valid URL returns a working pool; unreachable URL returns an error containing the cause
- [ ] Verify `pgx/v5` and `testcontainers-go` API names against module source before writing code, do not rely on memory
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): add pgx pool and testcontainers helper`

---

### T6: Create migration runner

**What**: `db.Migrate(url string, fsys fs.FS, dir string) error` using golang-migrate `iofs` source and the pgx5 driver; `ErrNoChange` is success.
**Where**: `back-end/internal/platform/db/migrate.go`
**Depends on**: T5
**Reuses**: Foundation design patterns
**Requirement**: OPS-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Test with `fstest.MapFS` and a throwaway migration against the real container: applies once, second call is a no-op, a broken SQL file returns an error
- [ ] Verify golang-migrate `iofs` and pgx5 driver import paths against module source
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: full
**Commit**: `feat(back-end): add embedded migration runner`

---

### T7: Create app.Run and main

**What**: `app.Run(ctx, cfg) error` connects the pool, migrates with `migrations.FS` (added with the first real migration; until then an empty-dir guard), serves an `http.Server` on `cfg.Port` and shuts down gracefully when ctx is cancelled. `main.go` loads config, runs, logs the error with `slog` and exits 1.
**Where**: `back-end/internal/app/app.go`
**Depends on**: T4, T6
**Reuses**: `internal/config`, `internal/platform/db`
**Requirement**: OPS-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Test in `tests/app`: Run against the container starts, answers on its port, returns nil after ctx cancel
- [ ] `main.go` calls `os.Exit(1)` only on a non-nil error from Run
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): add app entry point with graceful shutdown`

---

### T8: Create Dockerfile

**What**: Multi-stage Dockerfile building a static `cmd/api` binary into a minimal image.
**Where**: `back-end/Dockerfile`
**Depends on**: T7
**Reuses**: Foundation design patterns
**Requirement**: OPS-02 (support)

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] `docker build -t devkurt-api ./back-end` succeeds
- [ ] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `build(back-end): add Dockerfile`

---

### T9: Create docker-compose

**What**: Root compose with `postgres` (healthcheck) and `api` (`depends_on: service_healthy`, env `DATABASE_URL`, `JWT_SECRET` dev-only value, port 8080).
**Where**: `docker-compose.yml`
**Depends on**: T8
**Reuses**: Foundation design patterns
**Requirement**: OPS-02 (support)

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] `docker compose config -q` passes
- [ ] `docker compose up -d` brings both containers to running and the API container logs a listening line (checked with `docker compose logs api`)
- [ ] `docker compose down -v` leaves nothing running
- [ ] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `build: add docker-compose with PostgreSQL and API`

---

## Phase Execution Map

```
Phase 1 > Phase 2 > Phase 3

Phase 1:  T1, T2, T3, T4
Phase 2:  T5, T6
Phase 3:  T7, T8, T9
```

Execution is strictly sequential within and across phases.

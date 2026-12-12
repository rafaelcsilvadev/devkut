# Ops Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/ops/design.md`
**Status**: Draft

---

## Test Coverage Matrix

> Generated from the spec, `.specs/features/foundation/design.md` and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config yet - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Service | unit | All branches; 1:1 to spec ACs; every listed edge case; fake repositories | `back-end/tests/modules/ops/service/*_test.go` | `cd back-end && go test ./tests/modules/ops/service/...` |
| Controller / router / middleware | integration | Every route in scope: happy + edge + error paths; `httptest` through the real router, real services, fake repositories | `back-end/tests/modules/ops/controller/*_test.go` | `cd back-end && go test ./tests/modules/ops/controller/...` |
| Repository (postgres) | integration | Key query paths, error paths, constraints; real PostgreSQL via testcontainers | `back-end/tests/modules/ops/repository/*_test.go` | `cd back-end && go test ./tests/modules/ops/repository/...` |
| Utility (token, security, cursor; shared: config, httpx, db runner) | unit | All branches | `back-end/tests/modules/ops/<pkg>/*_test.go`, shared in `back-end/tests/shared/<pkg>/*_test.go` | `cd back-end && go test ./tests/modules/ops/... ./tests/shared/...` |
| App wiring | integration | Boots against real PostgreSQL, serves, shuts down | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| Model / interfaces / SQL schema / Docker files | none | Build gate only; schema is exercised by repository tests | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI yet) - confirm before Execute. No `golangci-lint` installed, so lint = `go vet` + `gofmt`.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with unit/service/controller tests only (no Docker) | `cd back-end && go test ./tests/modules/ops/service/... ./tests/modules/ops/controller/... ./tests/shared/...` |
| Full | Tasks with repository or app integration tests (needs Docker) | `cd back-end && go test ./...` |
| Build | Model/interface/schema/Docker tasks and end of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Observability and health

Logging middleware and health endpoint.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1
T2
```

### Phase 2: Startup and wiring

Startup failure behavior and final wiring.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1 → T3
T1 → T4
T2 → T4
T3 → T4
```

---

## Task Breakdown

### T1: Create logging middleware

**What**: `httpx.Logging(*slog.Logger)` capturing status (default 200) and logging `method`, `path`, `status`, `duration_ms` once per request.
**Where**: `back-end/src/shared/httpx/logging.go`
**Depends on**: None
**Reuses**: Foundation design patterns
**Requirement**: OPS-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests with a buffer-backed JSON slog handler: one line per request, correct fields, status 404/500/401 captured, default 200 when the handler never calls WriteHeader
- [ ] Gate passes: `go test ./tests/modules/ops/service/... ./tests/modules/ops/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add request logging middleware`

---

### T2: Create health controller

**What**: `GET /healthz` -> 200 `{"status":"ok"}`, public in the router allowlist.
**Where**: `back-end/src/modules/ops/controller/health.go`
**Depends on**: None
**Reuses**: Foundation design patterns
**Requirement**: OPS-01

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] httptest through the real router: 200 body exact without a token; response when called with an invalid token is still 200
- [ ] Gate passes: `go test ./tests/modules/ops/service/... ./tests/modules/ops/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): add health endpoint`

---

### T3: Verify startup failure behavior

**What**: Make `app.Run` return wrapped errors `connect database: ...` and `run migrations: ...`; `main` logs them and exits 1.
**Where**: `back-end/src/app/app.go (modify)`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: OPS-02, OPS-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Test: Run with an unreachable `DATABASE_URL` returns an error that names the cause and does not start listening
- [ ] Test: Run with a failing migration returns `run migrations:` error
- [ ] `go run ./src/cmd/api` with bad `DATABASE_URL` prints one structured error line and exits with code 1 (checked once by hand)
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): fail fast with a clear error on startup problems`

---

### T4: Wire logging and health in router and app

**What**: Wrap the router with `Logging` as the outermost middleware and register `/healthz`.
**Where**: `back-end/src/app/router.go (modify)`
**Depends on**: T1, T2, T3
**Reuses**: Foundation design patterns
**Requirement**: OPS-01, OPS-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] App test over real HTTP: `/healthz` returns 200; a request to a protected route without token is logged with status 401
- [ ] `docker compose up` then `curl localhost:8080/healthz` returns the ok body
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): wire logging and health into the application`

---

## Phase Execution Map

```
Phase 1 > Phase 2

Phase 1:  T1, T2
Phase 2:  T3, T4
```

Execution is strictly sequential within and across phases.

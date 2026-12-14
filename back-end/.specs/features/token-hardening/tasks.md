# Token and Secret Hardening Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/token-hardening/design.md`
**Status**: Verified

---

## Test Coverage Matrix

> Generated from the spec, the existing `back-end/tests/` tree and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config or CI - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Config and token (utility) | unit | All branches; 1:1 to spec ACs; every listed edge case | `back-end/tests/shared/config/*_test.go`, `back-end/tests/modules/auth/token/*_test.go` | `cd back-end && go test ./tests/shared/config/... ./tests/modules/auth/token/...` |
| Middleware / router | integration | Through the real router: happy + error paths | `back-end/tests/modules/auth/controller/*_test.go` | `cd back-end && go test ./tests/modules/auth/controller/...` |
| App wiring | integration | Real HTTP against real PostgreSQL (testcontainers) | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| Docker and compose files | none | Build gate only | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI, no golangci-lint) - confirm before Execute.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Config, token and controller tests only (no Docker) | `cd back-end && go test ./tests/shared/config/... ./tests/modules/auth/...` |
| Full | App-level tests (needs Docker) | `cd back-end && go test ./...` |
| Build | Compose and end of phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./... && docker compose -f ../docker-compose.yml config -q` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Secret guard

Compose first, so the dev stack never breaks between commits.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1 → T2
```

### Phase 2: Token binding

Issuer and audience on issue and verify.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T3
```

---

## Task Breakdown

### T1: Mark the compose stack as development

**What**: `docker-compose.yml` sets `APP_ENV: development` for the `api` service.
**Where**: `docker-compose.yml`
**Depends on**: None
**Reuses**: existing dev-only secret comment
**Requirement**: TOK-01

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] `docker compose config` shows `APP_ENV: development` under `api`
- [x] Gate passes: `go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./... && docker compose -f ../docker-compose.yml config -q`
- [x] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `chore(compose): run the dev stack with APP_ENV=development`

---

### T2: Refuse dev secrets in production

**What**: `config.Load` reads `APP_ENV`, validates it, and rejects `JWT_SECRET` values containing `dev-only` or `change-me` unless the environment is development.
**Where**: `back-end/src/shared/config/config.go`
**Depends on**: T1
**Reuses**: existing `Load` checks and `tests/shared/config/config_test.go`
**Requirement**: TOK-01, TOK-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: unset `APP_ENV` plus `dev-only-secret-change-me-0123456789abcdef` returns an error naming `JWT_SECRET`; same with `production`; the same secret loads with `APP_ENV=development`; `Dev-Only-...` in mixed case is also rejected in production
- [x] Unit tests: `APP_ENV=staging` and `APP_ENV=Production` return an error naming `APP_ENV`; a 31-byte secret still fails the length check in every environment
- [x] No returned error string contains the secret value, asserted by substring
- [x] `Config.AppEnv` is `production` when unset
- [x] Gate passes: `go test ./tests/shared/config/... ./tests/modules/auth/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): refuse development JWT secrets in production`

---

### T3: Bind tokens to issuer and audience

**What**: `Issue` sets `iss=devkurt-api` and `aud=["devkurt-web"]`; `Verify` requires both.
**Where**: `back-end/src/modules/auth/token/jwt.go`
**Depends on**: None
**Reuses**: `jwt.WithIssuer`, `jwt.WithAudience`; existing `tests/modules/auth/token/jwt_test.go`
**Requirement**: TOK-03, TOK-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Unit tests: an issued token carries the exact `iss` and `aud`; tokens with a missing `iss`, a different `iss`, a missing `aud`, and an `aud` without `devkurt-web` each fail with `ErrUnauthorized`; an `aud` list containing `devkurt-web` plus another value verifies; a correct token still verifies
- [x] Hand-signed tokens in existing tests are updated to carry both claims or use the real `Issuer`; no test is deleted or weakened
- [x] App test through the real router: a token signed with the real secret but `iss: other` gets 401 on `GET /feed`; a token from the real login gets 200 (wiring proof)
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): bind tokens to issuer and audience`

---

## Phase Execution Map

```
Phase 1 > Phase 2

Phase 1:  T1, T2
Phase 2:  T3
```

Execution is strictly sequential within and across phases.

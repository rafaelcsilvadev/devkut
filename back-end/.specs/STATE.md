# Project State

## Decisions

### AD-001
- **Decision**: Two Go services in one repo (`back-end/` REST API, `front-end/` server-rendered web, each its own Go module in a monorepo) that talk only over HTTP.
- **Reason**: Shows clean service boundary; front-end never touches the DB.
- **Trade-off**: Two binaries and an extra network hop vs. one monolith.
- **Scope**: whole project
- **Date**: 2026-12-11
- **Status**: active

### AD-002
- **Decision**: API layering is Controller -> Service -> Repository -> Model. Controllers parse HTTP and map errors; Services hold rules; Repositories are interfaces implemented over PostgreSQL (pgx); Services depend on repository interfaces.
- **Reason**: User-required design; interfaces make Service unit tests DB-free.
- **Trade-off**: More files than a handler-does-all approach.
- **Scope**: back-end/
- **Date**: 2026-12-11
- **Status**: active

### AD-004
- **Decision**: PostgreSQL via docker-compose; auth is email+password (bcrypt) with JWT; web keeps the token in an HttpOnly cookie.
- **Reason**: Realistic for a portfolio, small to build.
- **Trade-off**: Needs Docker to run; no refresh tokens or OAuth.
- **Scope**: back-end/, front-end/
- **Date**: 2026-12-11
- **Status**: active

### AD-005
- **Decision**: Monorepo layout: `back-end/` and `front-end/` at the repo root, each with its own `go.mod`, plus root `docker-compose.yml` and `.specs/`.
- **Reason**: User requirement; independent build and test per service.
- **Trade-off**: Two modules to maintain (`go.work` for local dev).
- **Scope**: whole project
- **Date**: 2026-12-11
- **Status**: active

### AD-006
- **Decision**: Back-end uses stdlib `net/http` ServeMux (default-deny auth with a public allowlist), golang-migrate with `go:embed` SQL applied at startup, pgx v5, UUIDv7 ids, and all tests under `back-end/tests/` (black-box).
- **Reason**: Fewer dependencies, one binary, tests apart from production code per CLAUDE.md.
- **Trade-off**: Hand-written middleware; tests cannot reach unexported symbols.
- **Scope**: back-end/
- **Date**: 2026-12-11
- **Status**: active

## Handoff

- **Feature**: back-end (foundation, auth, posts, likes, ops)
- **Phase / Task**: Tasks drafted for all 5 features; awaiting approval of designs and tasks
- **Completed**: specs confirmed by user; designs and tasks written and validated
- **Next step**: user approves tasks, then Execute `foundation` T1
- **Blockers**: none
- **Uncommitted files**: everything (no commits yet)
- **Branch**: HEAD

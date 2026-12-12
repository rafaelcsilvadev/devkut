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
- **Status**: active (layers now live inside each module, see AD-007)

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

### AD-007
- **Decision**: Back-end is a modular monolith: `src/modules/{auth,posts,likes,ops}` each own their Controller -> Service -> Repository -> Model layers, `src/shared/` is the kernel (apperr, config, httpx, db, migrations), and `src/app/` is the only composition root. A module never imports another module; cross-module needs go through `shared/` or an interface the consumer defines. Tests mirror it under `tests/modules/<module>/` and `tests/shared/`.
- **Reason**: User requirement; features stay independent and replaceable, and layering (AD-002) is kept inside each module.
- **Trade-off**: A few small duplicated types or interfaces between modules (e.g. likes returns its own counts) instead of reusing `posts` types; the database schema stays shared.
- **Scope**: back-end/
- **Date**: 2026-12-11
- **Status**: active
- **Refines**: AD-002

## Handoff

- **Feature**: back-end (foundation done; auth, posts, likes, ops pending)
- **Phase / Task**: Modular layout (AD-007) applied to foundation code and to all specs; next is Execute `auth` T1
- **Completed**: foundation T1-T7 (moved to `src/shared/`), specs and tasks paths updated to `src/modules/<name>/`
- **Next step**: run the push/PR for foundation, then Execute `auth` T1
- **Blockers**: none
- **Branch**: HEAD

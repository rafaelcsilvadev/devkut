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

### AD-008
- **Decision**: Cross-cutting HTTP middleware (request id, logging, security headers, CORS, body limit) lives in `src/shared/httpx` and is composed only in `src/app/app.go`, outermost first: RequestID, Logging, SecurityHeaders, CORS, MaxBody, router. Generic helpers (`shared/ratelimit`, `httpx.ClientIP`) stay in `shared/`; a module that needs one receives it as a constructor option from the composition root.
- **Reason**: Keeps modules independent (AD-007) while sharing one hardened edge; logging stays outermost so every rejected request is logged.
- **Trade-off**: A module throttle is optional by constructor, so a wiring test must prove the real limiter is installed.
- **Scope**: back-end/
- **Date**: 2026-12-13
- **Status**: active
- **Refines**: AD-007

### AD-009
- **Decision**: `APP_ENV` is `production` when unset, and the only other value is `development`. Developer conveniences (the compose dev `JWT_SECRET`) are accepted only under `development`; anything else fails startup.
- **Reason**: Forgetting a variable must never weaken a security check.
- **Trade-off**: A plain `go run` with the compose secret needs `APP_ENV=development`.
- **Scope**: back-end/
- **Date**: 2026-12-13
- **Status**: active

### AD-010
- **Decision**: The API's CORS accepts only `http(s)://localhost` and `http(s)://127.0.0.1` origins on any port, with no credentials. No configurable origin list exists.
- **Reason**: The production front-end is server-rendered and calls the API server-to-server (AD-001, AD-004); CORS exists only for local browser work.
- **Trade-off**: A real browser origin in production needs a new spec and a superseding decision.
- **Scope**: back-end/
- **Date**: 2026-12-13
- **Status**: active

### AD-011
- **Decision**: Every route that reads a JSON body requires `Content-Type: application/json` (parameters and letter case ignored) and answers 415 `unsupported_media_type` otherwise. The check lives in `httpx.DecodeJSON`, so new JSON routes get it by calling the shared decoder.
- **Reason**: A `text/plain` or form request is a cross-site "simple" request that needs no CORS preflight; refusing it closes that path for the public routes.
- **Trade-off**: Every client, including the future front-end API client, must set the header.
- **Scope**: back-end/
- **Date**: 2026-12-14
- **Status**: active
- **Refines**: AD-008

## Handoff

- **Feature**: qa-hardening (back-end)
- **Phase / Task**: Specify approved 2026-12-14; Design and Tasks written and validated (9 tasks, 4 phases); Execute not started
- **Completed**: input-hardening, http-hardening and token-hardening executed (see their validation.md); qa-hardening spec, design and tasks; AD-011 recorded
- **Next step**: approve design and tasks, then Execute T1 (red test first). Nine tasks pack into two batches, so offer batch sub-agents
- **Blockers**: none
- **Branch**: feat/token-hardening (create `feat/qa-hardening` from main or from it before Execute)

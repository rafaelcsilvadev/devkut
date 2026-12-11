# Project State

## Decisions

### AD-001
- **Decision**: Two Go services in one repo (`back-end/` REST API, `front-end/` server-rendered web, each its own Go module in a monorepo) that talk only over HTTP.
- **Reason**: Shows clean service boundary; front-end never touches the DB.
- **Trade-off**: Two binaries and an extra network hop vs. one monolith.
- **Scope**: whole project
- **Date**: 2026-12-11
- **Status**: active

### AD-003
- **Decision**: Front-end uses simple MVVM: View = html/template (+ htmx), ViewModel = plain structs built per page, Model = typed HTTP client of the API.
- **Reason**: User-required design; no JS framework.
- **Trade-off**: Server-side rendering limits rich client interactions.
- **Scope**: front-end/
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

## Handoff

- **Feature**: front-end (spec not written yet)
- **Phase / Task**: Specify (awaiting spec confirmation)
- **Completed**: none
- **Next step**: user confirms specs, then Design
- **Blockers**: none
- **Uncommitted files**: all
- **Branch**: HEAD

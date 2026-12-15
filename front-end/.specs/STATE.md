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
- **Status**: superseded by AD-006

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
- **Decision**: Front-end is Go web with templ (type-checked components) + htmx, organized as modular MVVM: one folder per module under `src/modules/` with model, viewmodel, view and handler; shared client, session and layout under `src/shared/`. Tests in `front-end/tests/`.
- **Reason**: templ is the market choice for Go web; modules mirror the back-end layout and keep each feature isolated.
- **Trade-off**: templ adds a code-generation step (`templ generate`) vs. stdlib `html/template`.
- **Scope**: front-end/
- **Date**: 2026-12-15
- **Status**: active

### AD-007
- **Decision**: The web is Portuguese-only for now. Text still goes through a single `pt-BR.json` catalog via `T(key)`; no language switcher, no `Accept-Language`, no `POST /language`.
- **Reason**: User wants the web simple; the catalog keeps English a cheap later add-on.
- **Trade-off**: Adding English later needs a second catalog and a locale resolver.
- **Scope**: front-end/
- **Date**: 2026-12-15
- **Status**: active

## Handoff

- **Feature**: web-foundation (F1)
- **Phase / Task**: Design and Tasks written (18 tasks, 5 phases); awaiting approval before Execute
- **Completed**: spec confirmed, design.md, tasks.md (validate_spec 0 errors; validate_tasks 0 errors, 2 expected `Tests: none` warnings)
- **Next step**: user approves tasks and the open brand-contrast item, then Execute T1 (offer batch sub-agents: 18 tasks > 8)
- **Blockers**: none
- **Uncommitted files**: front-end/ui (moved), front-end/.specs/*
- **Branch**: feat/ui-base-layout

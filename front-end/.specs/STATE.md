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
- **Phase / Task**: Execute done (T1-T18); Verifier PASS at iteration 3 of 3 (29/29 ACs, 20/20 mutants killed)
- **Completed**: all tasks, fix tasks for FND-04, 08, 16, 21, 22, 23, spec amendments for FND-15, 17, 23, `validation.md`
- **Next step**: commit the pending changes in small commits, ask before push and PR, then Specify F2 `web-auth`
- **Blockers**: none
- **Carry-forward**: F2 spec needs an AC and a test that its API client is built with `apiclient.DefaultTimeout` (FND-23 wiring)
- **Open items for the user**: manual UAT in a browser (FND-15 DOM order = visual order; Tab/Enter/Space on the 404 page); brand text contrast about 4.0:1 on white
- **Uncommitted files**: fixes from validation iterations 1-3 under front-end/, `.specs/LESSONS.md`, `.specs/lessons.json`, `validation.md`

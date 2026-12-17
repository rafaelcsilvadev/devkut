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

### AD-008
- **Decision**: The web session is one cookie named `session` holding the raw API JWT: `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=86400`, plus `Secure` when `COOKIE_SECURE=true`. Only `src/shared/session/` reads or writes it. State changes are POST-only; there is no CSRF token.
- **Reason**: The API token lasts 24 h with no refresh, so the cookie expires with it; one owner keeps modules away from cookie details.
- **Trade-off**: `SameSite=Lax` does not stop same-site subdomain attacks; `Secure` is opt-in so plain `http://localhost` works.
- **Scope**: front-end/
- **Date**: 2026-12-15
- **Status**: active

### AD-009
- **Decision**: Modules pass the session token explicitly as the `token` argument of `apiclient.Do` (read with `session.TokenFrom(ctx)`). The browser IP rides the request context (`apiclient.WithClientIP`) and `Do` sends it as `X-Forwarded-For`. Only browser-facing handlers set it, from the TCP peer of the request; a browser-sent `X-Forwarded-For` is never forwarded.
- **Reason**: Keeps the F1 `Do` signature (FND-20) and makes the login rate limit see the real visitor.
- **Trade-off**: A context value is implicit; behind a reverse proxy the peer IP is the proxy until a trusted-proxy setting exists.
- **Scope**: front-end/
- **Date**: 2026-12-15
- **Status**: active

## Handoff

- **Feature**: web-wrap-up (F6), the last feature of the roadmap
- **Phase / Task**: Execute closed. T1-T18 done; Verifier iteration 7 PASS; PR #20 merged into `main` (`3ef901d`)
- **Completed**: F1-F6. `docker compose up --build` starts postgres, api and web; root README, `go.work` and `TRUST_FORWARDED_FOR` on the api are in place
- **Next step**: none planned; pick a follow-up below
- **Blockers**: none
- **Carry-forward**: none
- **Open items for the user**:
  - manual UAT in a browser (LIKE-13, LIKE-18, keyboard path on login and register); brand text contrast about 4.0:1 on white
  - residual test risk accepted in `web-wrap-up/validation.md`: Dockerfile wiring (build output path vs `COPY`, `ENTRYPOINT`, `COPY . .`, base image tag) needs a real `docker build`
  - CI has no front-end job (`make check` runs only locally); out of scope for F6, a follow-up feature
  - `go.work.sum` is untracked: commit it or add it to `.gitignore`
- **Uncommitted files**: none

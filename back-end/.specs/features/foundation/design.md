# Foundation Design

**Spec**: `.specs/features/ops/spec.md` (`OPS-02`) plus the error-body assumption shared by all specs
**Status**: Draft

Shared architecture for the whole back-end. Feature designs (`auth`, `posts`, `likes`, `ops`) extend it and do not repeat it.

---

## Architecture Overview

Controller -> Service -> Repository -> Model (AD-002). Dependencies point inward only: controllers know services, services know repository *interfaces*, repositories know the model. Only `src/repository/postgres` knows SQL.

```mermaid
graph TD
    C[Client] --> MW[Middleware: logging, auth]
    MW --> CT[Controller: parse HTTP, map errors]
    CT --> SV[Service: rules, no HTTP, no SQL]
    SV --> RI[Repository interfaces]
    RI --> PG[postgres implementation - pgx]
    PG --> DB[(PostgreSQL)]
    SV --> M[Model]
    PG --> M
    SV --> TK[token.Issuer / security.Hasher interfaces]
```

Router: stdlib `net/http` ServeMux with method+path patterns (e.g. `PUT /posts/{id}/like`). Auth is default-deny: an outer handler lets only the public allowlist through (`POST /auth/register`, `POST /auth/login`, `GET /healthz`); everything else, including unknown paths, goes through the auth middleware first.

---

## Repository Layout

```
back-end/
├── go.mod                       module devkurt/back-end
├── Dockerfile
├── src/                         all app code; no internal/ so tests/ can import it
│   ├── cmd/api/main.go          loads config, calls app.Run, exits 1 on error
│   ├── app/app.go               Run(ctx, cfg) error: connect DB, migrate, wire, serve, graceful shutdown
│   ├── config/config.go         env -> Config (DATABASE_URL, JWT_SECRET, PORT)
│   ├── apperr/apperr.go         typed application errors (Code, Message)
│   ├── model/                   User, Post, PostView, FeedPage
│   ├── repository/              interfaces: UserRepository, PostRepository, LikeRepository
│   ├── repository/postgres/     pgx implementations
│   ├── service/                 AuthService, PostService, LikeService
│   ├── controller/              handlers + router.go
│   ├── httpx/                   JSON helpers, error mapping, middlewares
│   ├── token/                   JWT issue/verify
│   ├── security/                bcrypt hasher
│   ├── platform/db/             pgx pool + golang-migrate runner
│   └── migrations/              NNNN_name.{up,down}.sql + embed.go (go:embed)
└── tests/                       all tests, black-box, never beside production code
    ├── unit/<pkg>/              token, config, httpx, cursor
    ├── service/                 service tests with fakes
    ├── controller/              httptest through the real router, real services, fake repos
    ├── repository/              real PostgreSQL via testcontainers
    ├── fakes/                   in-memory repository fakes
    └── testdb/                  testcontainers helper
repo root: docker-compose.yml (postgres + back-end)
```

`tests/` sits inside the `back-end` module root, so it may import `src/...`. Packages are not under `internal/`: Go would block `tests/` from importing them.

---

## Components

### apperr

- **Purpose**: One error type the layers share, so Service never knows HTTP and Controller never inspects SQL.
- **Location**: `src/apperr/apperr.go`
- **Interfaces**:
  - `type Error struct { Kind Kind; Code string; Message string }` implementing `error`
  - Kinds: `KindValidation`, `KindConflict`, `KindUnauthorized`, `KindNotFound`, `KindBadRequest`, `KindInternal` (prefixed so `Validation` stays free for the constructor)
  - `New(kind, code, message string) *Error`; sentinels used by services: `ErrAlreadyExists`, `Validation(msg)` (constructor, code `validation_failed`), `ErrInvalidCredentials`, `ErrUnauthorized`, `ErrPostNotFound`, `ErrInvalidCursor`, `ErrBadRequest`
- **Dependencies**: none

### httpx

- **Purpose**: JSON in/out and the single error body `{"error":{"code","message"}}`.
- **Location**: `src/httpx/`
- **Interfaces**:
  - `WriteJSON(w, status, v)`; `DecodeJSON(r, &v) error` (invalid JSON -> `ErrBadRequest`)
  - `WriteError(w, err)` maps Kind -> 400/401/404/409/422/500; unknown errors become 500 `internal_error` with a generic message (details only in logs)
  - Kind mapping: `KindValidation`->422, `KindConflict`->409, `KindUnauthorized`->401, `KindNotFound`->404, `KindBadRequest`->400

### config

- **Purpose**: Typed env config. `DATABASE_URL` and `JWT_SECRET` (>= 32 bytes) required; `PORT` defaults to `8080`.
- **Location**: `src/config/config.go`; `Load(getenv func(string) string) (Config, error)` so tests do not touch the process env.

### platform/db

- **Purpose**: `NewPool(ctx, url) (*pgxpool.Pool, error)` (pings; error wraps the cause) and `Migrate(url string, fsys fs.FS, dir string) error` using golang-migrate with the `iofs` source and the pgx5 database driver. `ErrNoChange` is not an error.

### app

- **Purpose**: `Run(ctx, cfg) error` is the testable main. It returns the error that `main` logs before `os.Exit(1)` (`OPS-04`).

---

## Data Models

Schema lives in feature designs (`users` in `auth`, `posts` and `likes` in `posts`). Conventions: UUIDv7 ids generated in Go (`google/uuid`, time-ordered), `timestamptz` columns, snake_case.

---

## Error Handling Strategy

| Error scenario | Handling | Client sees |
| -------------- | -------- | ----------- |
| Invalid JSON body | `DecodeJSON` -> `ErrBadRequest` | 400 `bad_request` |
| Rule violation | Service returns `Validation(msg)` | 422 `validation_failed` |
| Unexpected DB/other error | Logged with detail, mapped to `Internal` | 500 `internal_error`, generic text |
| Panic in handler | Not handled in MVP (see Risks) | connection reset |

---

## Risks & Concerns

| Concern | Location | Impact | Mitigation |
| ------- | -------- | ------ | ---------- |
| Repository tests need Docker | `tests/testdb` | Tests fail on a machine without Docker | README states the requirement; Docker is already needed for `docker compose up` |
| `JWT_SECRET` leaked or weak | `src/config` | Forged tokens | Config rejects secrets shorter than 32 bytes; compose uses a dev-only value documented as such |
| No panic recovery middleware | `src/httpx` | A panic kills only that request (net/http recovers per connection) but logs noisily | Accepted for MVP; `net/http` recovers handler panics itself |
| golang-migrate pgx5 driver / `iofs` API names | `src/platform/db` | Compile error if names are wrong | Verify against the module source when implementing T6, do not rely on memory |

---

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Router | stdlib `net/http` ServeMux | Go 1.22+ patterns cover method and `{id}`; zero dependency |
| Migrations | golang-migrate, SQL files via `go:embed`, applied in `app.Run` | Market standard, one binary |
| DB driver | pgx v5 pool | Native Postgres, error codes (`23505`, `23503`) |
| IDs | UUIDv7 generated in Go | Sortable, usable as feed tie-breaker, no DB extension |
| Test location | `back-end/tests/`, black-box | CLAUDE.md rule: tests apart from production code |
| Logging | `log/slog` JSON handler | Stdlib, structured (`OPS-03`) |
| Module path | `devkurt/back-end` | No remote decided yet; rename is one `go mod edit` |

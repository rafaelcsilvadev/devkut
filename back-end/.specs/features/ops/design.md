# Ops Design

**Spec**: `.specs/features/ops/spec.md`
**Foundation**: `.specs/features/foundation/design.md` (`app.Run`, `platform/db`; `OPS-02` is built there)
**Status**: Draft

---

## Architecture Overview

```mermaid
graph TD
    M[main] --> A[app.Run]
    A --> DB[db.NewPool: ping]
    A --> MG[db.Migrate]
    A --> SRV[http.Server]
    SRV --> LOG[Logging middleware] --> RT[Router]
    RT --> H[GET /healthz]
```

## Components

### Health controller (`src/modules/ops/controller/health.go`)

- `Health(w, r)`: 200 `{"status":"ok"}`; no database call (liveness only). Public through the router allowlist (`OPS-01`).

### Logging middleware (`src/shared/httpx/logging.go`)

- `Logging(logger *slog.Logger) func(http.Handler) http.Handler`: wraps the `ResponseWriter` to capture status (default 200), logs one `slog` line with `method`, `path`, `status`, `duration_ms` (`OPS-03`). It is the outermost middleware so 401s from auth are logged too.

### Startup failure (`src/app/app.go`, extends foundation)

- `app.Run` returns `fmt.Errorf("connect database: %w", err)` or `fmt.Errorf("run migrations: %w", err)`. `main` logs it with `slog.Error` and calls `os.Exit(1)` (`OPS-04`, migration failure edge case).

## Data Models

None.

## Error Handling Strategy

| Scenario | Handling | Result |
| -------- | -------- | ------ |
| Database unreachable at start | `Run` returns wrapped error | log line with cause, exit code 1 |
| Migration fails | `Run` returns wrapped error | same |

## Risks & Concerns

| Concern | Location | Impact | Mitigation |
| ------- | -------- | ------ | ---------- |
| `/healthz` does not check the DB | `health.go` | Reports ok if DB dies later | Intentional liveness check, documented; compose uses `depends_on` health on Postgres |
| Wrapped ResponseWriter hides `Flusher`/`Hijacker` | `logging.go` | None for this API (no streaming) | Accepted |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Logs | `slog.NewJSONHandler(os.Stdout)` | Structured, stdlib |

# API Contract: Design

## Goal

Keep `openapi.yaml` (repo root) correct and in sync with the router, so the
front-end can trust it (CONTRACT-01..08, see `spec.md`).

## Decisions

### D1. Format: OpenAPI 3.1 YAML at the repo root

Already done. Front-end tooling (codegen, Postman, Swagger UI) reads it directly.

### D2. How to enforce sync (CONTRACT-08)

| Option | What it does | Trade-off |
|--------|--------------|-----------|
| A (recommended) | Go test in the back-end test project. It loads `openapi.yaml` and compares its `METHOD path` set with the routes the app registers. Fails on any route missing on either side. | Needs the route list to be reachable from tests. Catches drift on every `go test`. Small code change. |
| B | Only lint with `npx @redocly/cli lint openapi.yaml` in CI. | Catches invalid YAML, not drift. No Go change. |
| C | Generate the spec from Go annotations. | Adds a dependency and annotations in every controller. Too heavy for 6 routes. |

Recommendation: A, plus B as a manual check. A is the only one that catches the
failure that matters: a route added or removed without touching the contract.

### D3. Exposing the route list for A

`app.go` builds the `Routes` map inline inside `Run`, so a test cannot read it.
Extract a small function `app.APIRoutes(...)` that returns the patterns
(`"POST /posts"`, `"GET /feed"`, ...). `Run` uses it, and the test uses it with
nil-safe handlers. Public auth routes (`POST /auth/register`, `POST /auth/login`)
stay in `NewRouter`; the test adds them from the `publicRoutes` allowlist.
Pure refactor, no behavior change.

### D4. Path syntax

ServeMux uses `{id}`, same as OpenAPI, so patterns compare as plain strings
after splitting method and path.

### D5. Out of scope

Request and response schema checks against real handlers (contract tests per
route). Revisit if the contract drifts on fields instead of routes.

## Files touched

| File | Change |
|------|--------|
| `back-end/src/app/app.go` | Extract route map into `APIRoutes` (refactor only). |
| `back-end/tests/contract/openapi_routes_test.go` | New. Route-set comparison. |
| `back-end/go.mod` | Add a YAML parser (`gopkg.in/yaml.v3`) if not already present. |

## Risks

- A route listed only in `publicRoutes` (like `GET /healthz`) must be counted once.
- Test must read `../../../openapi.yaml`; path breaks if the test moves.

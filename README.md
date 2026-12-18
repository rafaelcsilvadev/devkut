# DevKurt

A small social feed for developers: sign up, publish short posts, read a paginated feed and like posts. It is a portfolio project, built to show a complete, tested and documented full-stack Go application, not just the code.

## Demo

[▶ Watch the demo (53 s)](docs/demo.mp4)

<video src="docs/demo.mp4" controls muted width="100%"></video>

## What it does

- **Accounts.** Register and log in with email and password. Passwords are hashed with bcrypt and sessions use a JWT access token (24 h, no refresh).
- **Posts.** Publish text posts of 1 to 280 characters.
- **Feed.** Read posts newest first, 20 per page, with opaque cursor pagination.
- **Likes.** Like and unlike a post.
- **Operations.** Liveness check at `GET /healthz`, per-email and per-IP login rate limits, request size caps and JSON content-type enforcement.

## Tech stack

| Layer | Choices |
|---|---|
| Back-end | Go, `net/http`, PostgreSQL 17 via `pgx`, SQL migrations with `golang-migrate`, JWT, bcrypt |
| Front-end | Go server-rendered web with [templ](https://templ.guide) components and [htmx](https://htmx.org), talking to the API over HTTP |
| Contract | OpenAPI 3.1 in `openapi.yaml`, linted with Redocly |
| Tests | Go tests in separate `tests/` directories; back-end integration tests run against a real Postgres through `testcontainers` |
| Delivery | Docker Compose (Postgres + API + web), GitHub Actions CI |

## Architecture

```text
 Browser ──HTML/htmx──▶  web (front-end/, :3000)  ──JSON + Bearer token──▶  api (back-end/, :8080)  ──▶  PostgreSQL
```

- The monorepo is a Go workspace (`go.work`) with two modules: `back-end/` and `front-end/`.
- Both sides are organized by feature module (`auth`, `posts`, `likes`, `feed`, `ops`) with shared infrastructure in `shared/` (config, db, migrations, rate limiting, error handling, HTTP helpers).
- The back-end splits each module into controller, service and repository layers. Production code lives in `src/` and tests live in `tests/`, never mixed.
- The web keeps the session in a cookie and calls the API on behalf of the user. The static design in `front-end/ui/` is the visual base and is never edited. `make check` fails if it changes.
- `openapi.yaml` is the single written contract between the two sides. It must change in the same pull request as any route, field or error code.

## How it was built: Spec-Driven Development

This project was built with **Spec-Driven Development (SDD)**, using the `tlc-spec-driven` workflow. No feature starts with code. Each one goes through four phases, and every phase leaves a file in `.specs/features/<feature>/`:

1. **Specify** (`spec.md`). The problem, the scope and testable requirements written in EARS notation, such as `WHEN ..., THE system SHALL ...`. Each requirement has an ID (for example `CONTRACT-01`).
2. **Design** (`design.md`). How the requirements will be met, and the decisions behind it.
3. **Tasks** (`tasks.md`). Atomic tasks, each one tied to requirement IDs and small enough for one reviewable commit.
4. **Execute and validate** (`validation.md`). Tasks run one at a time. A check against the spec confirms each requirement with evidence, which gives traceability from requirement to task, test and commit.

Rules that came with the workflow:

- **Red first.** Write the test, watch it fail for the right reason, then write the code.
- **Small commits.** One logical change per commit, Conventional Commits, tests in the same commit as the code, and every commit builds and passes.
- **One task at a time.** The author picks the next task. Nothing is chained.
- **Reviewable pull requests.** Each feature is a pull request that lists its tasks, decisions and open items.

You can read the specs of the API contract and CI features in [`.specs/features/`](.specs/features/). The project rules for working with an AI assistant are in [`CLAUDE.md`](CLAUDE.md).

## Repository layout

```text
back-end/     Go API (src/ code, tests/ tests, Dockerfile)
front-end/    Go + templ + htmx web (src/, tests/, static/, ui/ design base)
openapi.yaml  API contract (OpenAPI 3.1)
.specs/       Specs, designs, tasks and validation per feature
.github/      CI workflow (format, vet, tests with -race, OpenAPI lint)
docker-compose.yml
```

## API at a glance

| Method and path | Auth | Purpose |
|---|---|---|
| `POST /auth/register` | public | Create an account |
| `POST /auth/login` | public | Exchange credentials for an access token |
| `POST /posts` | Bearer | Publish a post |
| `GET /feed` | Bearer | Read one page of the feed, newest first |
| `POST /posts/{id}/like` | Bearer | Like a post |
| `DELETE /posts/{id}/like` | Bearer | Remove the like |
| `GET /healthz` | public | Liveness check |

Errors share one body: `{"error":{"code","message"}}`. See [`openapi.yaml`](openapi.yaml) for every field and code.

## Continuous integration

GitHub Actions runs on every pull request and on `main`: `gofmt`, `go vet` and `go test -race` for the back-end (with Postgres through Docker), the web build and tests, and the OpenAPI lint.

## Run with Docker

```bash
docker compose up --build
```

- Web: http://localhost:3000
- API: http://localhost:8080

The stack starts Postgres, the API and the web. Stop it with `docker compose down`. Data lives in the `pgdata` volume and survives `down`; use `docker compose down -v` to wipe it.

**Warning.** The compose file sets `TRUST_FORWARDED_FOR=true` on the `api` service, so the per-IP login cap counts each visitor through the web. That is safe only when clients cannot reach the API directly. In the compose file the `api` port (`8080`) is published for local use only. Do not publish that port in a real deployment, or anyone can forge `X-Forwarded-For` and dodge the cap.

## Run locally

Web (from `front-end/`):

```bash
make run
```

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `3000` | Port the web listens on. |
| `API_URL` | `http://localhost:8080` | Absolute http or https URL of the API. |
| `COOKIE_SECURE` | `false` | `true` or `false`. Set `true` behind HTTPS. Any other value stops the web with exit status 1. |

API (from `back-end/`, needs a reachable Postgres):

```bash
DATABASE_URL=postgres://user:pass@localhost:5432/db JWT_SECRET=<long-secret> PORT=8080 go run ./src/cmd/api
```

## Tests

- Web: `make check` in `front-end/` (format, vet, build, Go tests, script tests).
- API: `go test ./...` in `back-end/`.

## Deployment notes (back-end)

- **JSON bodies.** Every endpoint that reads a JSON body (`POST /auth/register`, `POST /auth/login`, `POST /posts`) requires `Content-Type: application/json`. Parameters such as `; charset=utf-8` and letter case are accepted. Any other value answers `415 unsupported_media_type`.
- **Per-IP login cap.** `POST /auth/login` is limited to 30 requests per minute per client IP, whatever the email. The 31st request in the window answers `429 rate_limited` with a `Retry-After` header. The existing email+IP limit still applies. Behind a reverse proxy or the front-end, set `TRUST_FORWARDED_FOR=true` and make sure it forwards the real client IP in `X-Forwarded-For`. Without that, every user shares the proxy's IP and the cap becomes global for the whole site.
- **Header size.** Request headers are capped at 16 KiB (`MaxHeaderBytes`). Go adds 4 KiB of read slop, so requests above about 20 KiB answer `431 Request Header Fields Too Large`.

## API contract

- **Lint the OpenAPI contract.** Run `npx @redocly/cli lint openapi.yaml` from the repo root. It must report no errors.

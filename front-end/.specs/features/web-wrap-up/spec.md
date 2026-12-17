# Web Wrap-up Specification

## Problem Statement

The web (F1–F5) runs only with `make run`, and the root `docker-compose.yml` starts just `postgres` and `api`. A reader of the repo cannot start the whole system with one command, the root README says nothing about the front-end, the back-end rate limit is global when the web sits in front of it (`TRUST_FORWARDED_FOR` is off), and there is no workspace file for local development of the two Go modules. This feature closes those gaps so the full system starts with `docker compose up`.

## Goals

- [x] `docker compose up --build` from the repo root starts `postgres`, `api` and `web`; the web answers `GET /healthz` with `200` on `http://localhost:3000`.
- [x] The login rate limit sees the real visitor IP when the request comes through the web.
- [x] A new reader finds in the root README how to run, configure and test both services.
- [x] `go.work` lets an editor and `go` commands see `back-end` and `front-end` together.

## Out of Scope

| Feature | Reason |
|---------|--------|
| Healthcheck on `api` and `service_healthy` on `web` | User decision: `depends_on: api` only; the web already maps an unreachable API to `ErrUnavailable` (FND-23) |
| CI workflow changes (build image, compose check) | User decision: the `ci` feature stays as is |
| HTTPS, reverse proxy, production deploy | Local portfolio run only |
| Running the web tests inside Docker | `make check` in `front-end/` stays the gate |
| Manual browser checks (LIKE-13, LIKE-18, keyboard UAT) and the brand contrast of about 4.0:1 | They need the user in a browser; reported as open items, not code |
| Editing `front-end/ui/` | It stays the visual base |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
|-----------------------|----------------|-----------|------------|
| Requirement ID prefix | `OPS-NN` | Matches the roadmap | y |
| Branch | `feat/web-wrap-up` from updated `main` (F1–F5 PRs merged) | User decision | y |
| Web compose environment | `API_URL=http://api:8080`, `PORT=3000`, `COOKIE_SECURE=false` | Access is plain `http://localhost`; `Secure` cookies would not be sent | y (user decided) |
| Web start order | `depends_on: api` with no health condition | User decision | y (user decided) |
| Image base | Same pattern as `back-end/Dockerfile`: `golang` build stage, `distroless/static nonroot` runtime | One pattern for both services | n |
| Image build steps | The build stage runs `go tool templ generate` before `go build`, because `*_templ.go` files are git-ignored | The generated files are not in the build context | n |
| Static assets in the image | `front-end/assets.go` embeds `static/`, so the binary needs no extra files | Existing embed; checked while writing the Dockerfile task | n |
| Build context | `./front-end` (its own `go.mod`, no dependency on `back-end`) | The modules are independent (AD-005) | y |
| Compose test | A Go test in `front-end/tests/ops/` reads `../docker-compose.yml` as plain text (no YAML dependency in `go.mod`) and asserts the services, variables and ports; `docker compose config` and `docker build` run once by hand as the final gate | Dockerfiles cannot be unit tested; the file content can | y (user chose C) |
| `go.work` contents | `go 1.27.4` and `use ./back-end` and `use ./front-end`; committed | The roadmap and AD-005 name it for local development | n |
| README language and place | English, root `README.md`, new section above "Deployment notes" | Docs follow the repo language rule | n |
| `TRUST_FORWARDED_FOR` risk | Safe in compose only because the `api` port is also published to the host; the README states that exposing the API directly lets a client spoof its IP | Honest trade-off for a dev setup | n |

**Open questions:** none.

---

## User Stories

### P1: Run everything with one command (MVP)

**Story**: As a reader of the repo, I run `docker compose up --build` and use the site.

**Acceptance Criteria**

1. The `front-end/Dockerfile` SHALL build the web binary from `./src/cmd/web` after running `go tool templ generate`. <!-- OPS-01 -->
2. The runtime image SHALL run as a non-root user and SHALL expose port `3000`. <!-- OPS-02 -->
3. The root `docker-compose.yml` SHALL define a `web` service built from `./front-end` and publishing `3000:3000`. <!-- OPS-03 -->
4. The `web` service SHALL set `API_URL` to `http://api:8080`, `PORT` to `3000` and `COOKIE_SECURE` to `false`. <!-- OPS-04 -->
5. The `web` service SHALL declare `depends_on` for `api` with no health condition. <!-- OPS-05 -->
6. WHEN the stack is up THEN `GET http://localhost:3000/healthz` SHALL answer `200`. <!-- OPS-06 -->
7. The repo SHALL carry `front-end/.dockerignore` listing `bin/`, `.specs/` and `*_templ.go`. <!-- OPS-07 -->

### P1: Real client IP reaches the login limit

**Story**: As the system owner, I want the per-IP login cap to count each visitor, not the web container.

**Acceptance Criteria**

1. The `api` service in `docker-compose.yml` SHALL set `TRUST_FORWARDED_FOR` to `true`. <!-- OPS-08 -->
2. The root README SHALL warn that `TRUST_FORWARDED_FOR=true` is safe only when the API is not reachable by clients directly, and that the compose file publishes the `api` port for local use only. <!-- OPS-09 -->

### P2: README and workspace

**Story**: As a new contributor, I want to know how to run and test the project.

**Acceptance Criteria**

1. The root README SHALL describe how to run with Docker (`docker compose up --build`) and the URLs `http://localhost:3000` (web) and `http://localhost:8080` (API). <!-- OPS-10 -->
2. The root README SHALL describe how to run each service locally (`make run` in `front-end/`, the back-end command from its own docs) and the environment variables of the web (`PORT`, `API_URL`, `COOKIE_SECURE`). <!-- OPS-11 -->
3. The root README SHALL list the test commands for both services. <!-- OPS-12 -->
4. The repo root SHALL carry a `go.work` that uses `./back-end` and `./front-end`. <!-- OPS-13 -->
5. WHEN `go build ./...` runs in `back-end/` and `front-end/` with `go.work` present THEN both SHALL still succeed. <!-- OPS-14 -->

### P2: Config failure

**Acceptance Criteria**

1. IF `COOKIE_SECURE` holds a value other than `true` or `false` THEN the web SHALL exit with status 1 and a message naming `COOKIE_SECURE`. <!-- OPS-15 -->

---

## Requirement Traceability

| Requirement ID | Story | Status |
|----------------|-------|--------|
| OPS-01 | Run everything with one command | Verified |
| OPS-02 | Run everything with one command | Verified |
| OPS-03 | Run everything with one command | Verified |
| OPS-04 | Run everything with one command | Verified |
| OPS-05 | Run everything with one command | Verified |
| OPS-06 | Run everything with one command | Verified |
| OPS-07 | Run everything with one command | Verified |
| OPS-08 | Real client IP reaches the login limit | Verified |
| OPS-09 | Real client IP reaches the login limit | Verified |
| OPS-10 | README and workspace | Verified |
| OPS-11 | README and workspace | Verified |
| OPS-12 | README and workspace | Verified |
| OPS-13 | README and workspace | Verified |
| OPS-14 | README and workspace | Verified |
| OPS-15 | Config failure | Verified |

## Success Criteria

- [x] `docker compose up --build` brings the stack up and `/healthz` answers `200`.
- [x] A visitor registers, logs in and sees the feed through `http://localhost:3000` in the compose stack.
- [x] `make check` in `front-end/` and the back-end tests still pass.

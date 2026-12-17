# devkut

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

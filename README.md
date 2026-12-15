# devkut

## Deployment notes (back-end)

- **JSON bodies.** Every endpoint that reads a JSON body (`POST /auth/register`, `POST /auth/login`, `POST /posts`) requires `Content-Type: application/json`. Parameters such as `; charset=utf-8` and letter case are accepted. Any other value answers `415 unsupported_media_type`.
- **Per-IP login cap.** `POST /auth/login` is limited to 30 requests per minute per client IP, whatever the email. The 31st request in the window answers `429 rate_limited` with a `Retry-After` header. The existing email+IP limit still applies. Behind a reverse proxy or the front-end, set `TRUST_FORWARDED_FOR=true` and make sure it forwards the real client IP in `X-Forwarded-For`. Without that, every user shares the proxy's IP and the cap becomes global for the whole site.
- **Header size.** Request headers are capped at 16 KiB (`MaxHeaderBytes`). Go adds 4 KiB of read slop, so requests above about 20 KiB answer `431 Request Header Fields Too Large`.

## API contract

- **Lint the OpenAPI contract.** Run `npx @redocly/cli lint openapi.yaml` from the repo root. It must report no errors.

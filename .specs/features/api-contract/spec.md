# API Contract

## Problem

The front-end needs one written source of truth for how to call the back-end:
routes, bodies, errors, auth and limits. Without it, it has to read Go code.

## Scope

- In: `openapi.yaml` at the repo root (OpenAPI 3.1) describing every route the
  back-end serves today.
- Out: generating clients, mock servers, or changing back-end behavior.

## Requirements

| ID | Requirement |
|----|-------------|
| CONTRACT-01 | WHEN the front-end reads `openapi.yaml`, THE contract SHALL list every route registered in `back-end/src/app/app.go` and `router.go`, with method, path, auth need, request body and responses. |
| CONTRACT-02 | THE contract SHALL document the shared error body `{"error":{"code","message"}}` and every `code` the back-end can emit. |
| CONTRACT-03 | THE contract SHALL state that only `POST /auth/register`, `POST /auth/login` and `GET /healthz` are public and all other routes need `Authorization: Bearer <token>`. |
| CONTRACT-04 | THE contract SHALL document request rules the front-end must respect: `Content-Type: application/json`, 1 MiB body cap, field validation (username, email, password, post text). |
| CONTRACT-05 | THE contract SHALL document feed pagination: `cursor` query, opaque `next_cursor`, `null` on the last page, 20 posts per page. |
| CONTRACT-06 | THE contract SHALL document rate limits and the `Retry-After` header on `429`. |
| CONTRACT-07 | THE contract SHALL document CORS limits (localhost origins only, no credentials) and the 24 h token lifetime without refresh. |
| CONTRACT-08 | WHEN a route, field or error code changes in the back-end, THE contract SHALL be updated in the same pull request. |

## Source of truth

Derived from: `app/router.go` (routes, public allowlist), `modules/*/controller`
(bodies, status codes), `modules/*/service` (validation rules, page size),
`shared/httpx` (errors, CORS, body cap, request id), `shared/apperr` (codes),
`modules/auth/token/jwt.go` (token lifetime).

## Validation

- `openapi.yaml` parses as valid OpenAPI 3.1 (e.g. `npx @redocly/cli lint openapi.yaml`).
- Each route in `app.go` has a matching path and method in the contract.

## Open items

- No automated check yet that keeps the contract in sync with the router (CONTRACT-08 is manual).
- Error `message` texts are not part of the contract; clients branch on `code`.

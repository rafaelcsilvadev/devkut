# Front-end Roadmap

Go server-rendered web in `front-end/` (templ + htmx, simple modular MVVM). Consumes the back-end HTTP API only, per `openapi.yaml`. Static visual reference: `ui/` (brand color `#ED2590`).

## Architecture in one view

Same layout as the back-end (`src/` + `tests/`, one folder per module). Each module is a self-contained MVVM slice:

```
front-end/
├── go.mod
├── src/
│   ├── app/                 # config, server wiring, router
│   ├── shared/
│   │   ├── apiclient/       # Model base: HTTP client, error mapping (error.code), bearer injection
│   │   ├── session/         # HttpOnly cookie <-> token, auth middleware
│   │   └── layout/          # base layout.templ, nav, flash, error pages
│   └── modules/
│       ├── auth/            # model.go (API calls) · viewmodel.go · view.templ · handler.go
│       ├── feed/
│       ├── posts/
│       └── likes/
└── tests/                   # mirrors src/; ViewModels without HTTP, client against httptest
```

| Layer | What it is | Rule |
|-------|------------|------|
| Model | Typed API client per module (`model.go`) over `shared/apiclient` | Only layer that speaks HTTP to the back-end; returns domain structs and typed errors |
| ViewModel | Plain struct built per page/fragment (`viewmodel.go`) | No HTTP, no `http.Request`; holds display-ready fields, form values and field errors |
| View | `*.templ` components | Receives a ViewModel only; no logic beyond rendering |
| Handler | Thin `net/http` glue (`handler.go`) | Reads request → calls Model → builds ViewModel → renders View |

## Features

| # | Feature (`.specs/features/…`) | Delivers | Spec IDs | Depends on |
|---|-------------------------------|----------|----------|------------|
| F1 | `web-foundation` | Go module, templ + tooling, config, server/router, static assets, base layout from `ui/`, error pages, `apiclient` base with `error.code` mapping, `GET /healthz` of the web | `FND-*` | none |
| F2 | `web-auth` | Register, login, logout, HttpOnly cookie session, auth middleware (redirect to login on missing/expired token or `401`), forward client IP in `X-Forwarded-For`; builds its API client with `apiclient.DefaultTimeout` (carry-forward of FND-23, needs its own AC and test) | `AUTH-*` | F1 |
| F3 | `web-feed` | Feed page, newest first, "load more" with opaque `next_cursor` via htmx, empty state | `FEED-*` | F2 |
| F4 | `web-posts` | Post form, validation errors (`422`) inline, new post shows at the top without reload | `POST-*` | F3 |
| F5 | `web-likes` | Like/unlike toggle per post via htmx fragment swap, count and `liked_by_me` from the server | `LIKE-*` | F3 |
| F6 | `web-wrap-up` | Root README (how to run), `front-end` service in root `docker-compose.yml`, `go.work`, Verifier fixes | `OPS-*` | F1–F5 |

F4 and F5 are independent of each other; do F4 first (it feeds the feed with data to like).

## Order and gates

`F1 → F2 → F3 → F4 → F5 → F6`. Each feature runs Specify → (Design) → Tasks → Execute with its own spec, branch and PR.

- ViewModels tested without HTTP; each Model tested against `httptest` servers; handlers tested end to end with a fake API.
- Tests live in `front-end/tests/`, never next to production code.
- Before a feature closes: `validate_tasks.py` and `validate_state.py` must pass.

## Known constraints from the API contract

- No logout endpoint: logout clears the cookie. Token lasts 24 h, no refresh: `401` means go to login.
- CORS does not apply (calls are server-to-server). The token never reaches browser JS.
- Login is capped per IP; behind the web the back-end needs `TRUST_FORWARDED_FOR=true` and the web must forward the real client IP.
- Register does not log in: redirect to login after success.
- Branch on `error.code`, never on `message` (English, not for end users). UI text goes through one i18n resource file.

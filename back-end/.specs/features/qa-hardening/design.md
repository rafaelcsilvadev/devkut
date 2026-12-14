# QA Hardening Design

**Spec**: `.specs/features/qa-hardening/spec.md`
**Status**: Draft

---

## Architecture Overview

No new layer and no new module. Five small changes land in code that already exists: the auth controller (second login limiter), `httpx.DecodeJSON` (content type), the posts service (text rules), the posts controller (strict query), and `app.NewServer` (header cap). The composition root in `app.go` only builds one more limiter. Modules still never import each other (AD-007); everything shared stays in `shared/`.

Approaches considered for the content-type check:

- **A. Middleware on the three routes** - needs a route list kept in step with the router, and a second place that knows which routes read JSON. Rejected.
- **B. Check inside `httpx.DecodeJSON` (recommended)** - the three body-reading handlers already call it, so the check cannot be forgotten on a new JSON route, and it runs before any hash or database work. It drains the body (bounded by `MaxBytesReader`) before answering 415 so a wrong type with an oversized body still gets 413, as the spec assumes.
- **C. Global middleware for every `POST`/`PUT`** - would also hit the bodyless like routes. Rejected.

Request path for `POST /auth/login`, changes marked:

```mermaid
graph TD
    C[client] --> SRV["http.Server: MaxHeaderBytes 16 KiB (new), 431 above"]
    SRV --> CH[RequestID, Logging, SecurityHeaders, CORS, MaxBody 1 MiB]
    CH --> RT[Router]
    RT --> AC[AuthController.Login]
    AC --> DJ["DecodeJSON: media type must be application/json (new), else 415"]
    DJ --> IP["LoginIP limiter: 30 per IP (new), else 429"]
    IP --> PAIR["Login limiter: 10 per email+IP, else 429"]
    PAIR --> SVC[AuthService]
```

Order inside the controller follows the spec: decode and content type first (a wrong type costs no limiter slot), then the per-IP limiter, then the pair limiter. A rejection returns immediately, so a request the IP limiter rejects never reaches the pair limiter.

## Code Reuse Analysis

### Existing Components to Leverage

| Component | Location | How to Use |
| --------- | -------- | ---------- |
| `ratelimit.Limiter` | `src/shared/ratelimit/limiter.go` | Second instance, `New(30, time.Minute, time.Now)`; no change to the type |
| `AuthController.throttle` | `src/modules/auth/controller/auth.go` | Reused for both limiters: sets `Retry-After`, writes `ErrRateLimited`, logs `rate_limited` |
| `RateLimits` and `WithRateLimits` | `src/modules/auth/controller/auth.go` | Gains one field, `LoginIP` |
| `httpx.DecodeJSON` and its drain | `src/shared/httpx/response.go:43` | Add the media-type check next to the existing 413 detection |
| `statusByKind` | `src/shared/httpx/response.go` | One new entry, 415 |
| `apperr` sentinels | `src/shared/apperr/apperr.go` | `ErrUnsupportedMediaType` beside `ErrPayloadTooLarge` |
| `validatePostText` | `src/modules/posts/service/post.go:91` | Two more rules in the same loop |
| `PostController.Feed` | `src/modules/posts/controller/post.go:40` | Parse the query strictly before calling the service |
| `NewServer` | `src/app/server.go` | Set `MaxHeaderBytes` |
| `mime.ParseMediaType` | stdlib | Parses the `Content-Type` header, lowercases the type, drops parameters, errors on malformed values |
| `url.ParseQuery` | stdlib | Returns an error for bad percent-encoding that `URL.Query()` swallows |
| `tests/app` helpers | `tests/app/http_hardening_test.go` | Real-HTTP wiring tests |

### Integration Points

| System | Integration Method |
| ------ | ------------------ |
| Front-end (server-rendered) | Must send `Content-Type: application/json` on register, login and post. The front-end has no API client yet (no `fetch` found), so nothing breaks today; the rule goes in the spec and the README |
| Reverse proxy | The per-IP login cap depends on the real client IP reaching the API (`TRUST_FORWARDED_FOR=true` and a forwarding front-end); otherwise all users share one bucket |

---

## Components

### ErrUnsupportedMediaType (`src/shared/apperr/apperr.go`)

- `KindUnsupportedMediaType` and `ErrUnsupportedMediaType` = `New(KindUnsupportedMediaType, "unsupported_media_type", "content type must be application/json")`.

### DecodeJSON and status map (`src/shared/httpx/response.go`)

- **Interfaces**: `DecodeJSON(r, v)` first reads `r.Header.Get("Content-Type")` and `mime.ParseMediaType`. If the header is empty, malformed, or the type is not `application/json`, it drains the body (same bounded drain as today) and returns `ErrPayloadTooLarge` if the drain hits `*http.MaxBytesError`, otherwise `ErrUnsupportedMediaType`. Otherwise it decodes as before. `statusByKind` gains `KindUnsupportedMediaType: 415`.
- **Reuses**: the existing drain and `isTooLarge`.

### AuthController second limiter (`src/modules/auth/controller/auth.go`)

- **Interfaces**: `RateLimits` gains `LoginIP *ratelimit.Limiter`. In `Login`, after `DecodeJSON` and before the pair check: `c.throttle(w, r, c.limits.LoginIP, c.limits.ClientIP(r))`; if it rejects, return. The existing pair check follows unchanged. With no option the controller still does not throttle, so existing unit tests are unchanged.
- **Reuses**: `throttle`, which already writes the audit line without email, password or token.

### Post text rules (`src/modules/posts/service/post.go`)

- **Interfaces**: `validatePostText` keeps its signature. In the existing rune loop it also rejects `r == utf8.RuneError` (U+FFFD) with `text contains invalid characters`, and tracks `visible |= !unicode.IsSpace(r) && !unicode.Is(unicode.Cf, r) && !unicode.IsControl(r)`. After the loop, `!visible` returns `apperr.Validation("text must contain a visible character")`. The existing trim and empty check keep running first, so empty and whitespace-only text keep the old message.
- **Note**: `unicode.IsControl` already covers category Cc; controls other than tab, LF and CR are rejected earlier, and tab, LF and CR are whitespace, so they never count as visible.

### Strict feed query (`src/modules/posts/controller/post.go`)

- **Interfaces**: `Feed` calls `url.ParseQuery(r.URL.RawQuery)`; on error it writes `ErrBadQuery` (`KindBadRequest`, code `bad_request`, message `malformed request`) and returns before the service. Otherwise it reads `values.Get("cursor")`, the first value, exactly as `URL.Query().Get` does today, so repeated `cursor` parameters behave as before.
- **Reuses**: `apperr.New`, `httpx.WriteError`.

### Server header cap (`src/app/server.go`)

- **Interfaces**: `const MaxHeaderBytes = 16 << 10`; `NewServer` sets `MaxHeaderBytes: MaxHeaderBytes`. Go answers 431 above `MaxHeaderBytes + 4096`.

### Wiring (`src/app/app.go`)

- Builds `ratelimit.New(30, time.Minute, time.Now)` as `LoginIP` and passes it in `RateLimits`. Constant `loginIPLimit = 30` beside `loginLimit` and `registerLimit`.

## Data Models

None. No migration.

## Error Handling Strategy

| Error Scenario | Handling | User Impact |
| -------------- | -------- | ----------- |
| Wrong, missing or malformed `Content-Type` | `DecodeJSON` returns `ErrUnsupportedMediaType` | 415 `unsupported_media_type` |
| Wrong `Content-Type` and body over 1 MiB | Drain hits `MaxBytesError` | 413 `payload_too_large` |
| More than 30 logins per IP per minute | `throttle` on `LoginIP` | 429 `rate_limited` with `Retry-After` |
| Post text with U+FFFD | `validatePostText` | 422 `text contains invalid characters` |
| Post text with no visible rune | `validatePostText` | 422 `text must contain a visible character` |
| Headers over 20,480 bytes | `net/http` | 431 from the standard library, connection closed |
| Unparseable feed query | `url.ParseQuery` error | 400 `bad_request` |

## Risks & Concerns

| Concern | Location (file:line) | Impact | Mitigation |
| ------- | -------------------- | ------ | ---------- |
| Behind the front-end without `TRUST_FORWARDED_FOR`, every user shares one IP, so 30 logins per minute becomes a site-wide cap | `src/app/app.go:46` (new wiring) | A busy site could lock all users out of login for up to a minute | Spec assumption flagged it; README note (T9) says production must set `TRUST_FORWARDED_FOR=true` and forward the real IP. Maintainer may raise the 30 |
| Go adds 4,096 bytes to `MaxHeaderBytes`, so the cutoff is 20,480, not 16,384 | `src/app/server.go` (new), `/usr/local/go/src/net/http/server.go:956` | A boundary test at exactly 16,384 would pass for the wrong reason | Spec AC states 20,480; tests use 24 KiB for 431 and a normal request for 200. Versions of Go other than the one in `go.mod` are not verified |
| 9 existing test files send JSON without `Content-Type` | `tests/` (T2) | They fail once the check lands | T2 adds the header first in a test-only commit that passes on the current code, so no commit is broken |
| `url.ParseQuery` rejects a semicolon in the query (Go 1.17+) | `src/modules/posts/controller/post.go` (new) | `?a=1;b=2` now answers 400, where `URL.Query()` dropped it silently | Intended: it is a malformed query; covered by a test |
| Repeated `cursor` parameter | `src/modules/posts/controller/post.go` (new) | None expected: `Get` and `URL.Query().Get` both take the first value | A test pins `?cursor=a&cursor=b` to 400 `invalid_cursor`, as seen in the QA sweep |
| Rejecting U+FFFD also rejects a user who types it on purpose | `src/modules/posts/service/post.go:91` | A rare post is refused | Accepted in the spec assumption |
| Content type 415 comes after `MaxBody` but before login throttling, so a flood of wrong-type logins is not throttled | `src/modules/auth/controller/auth.go` | Unthrottled but cheap: no hash, no database, body capped at 1 MiB | Accepted; the spec edge case states the order |
| Throttle is optional by constructor, so a wiring slip would ship without the new limiter | `src/modules/auth/controller/auth.go:18` | No per-IP cap in production | `tests/app` wiring test sends 31 logins with different emails through the real app (lesson L-001) |
| Test gap: no automated check that the compose dev stack sends the header the front-end will need | - | None today (no front-end client) | Revisit when the front-end API client is written |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Content-type check location | Inside `DecodeJSON` (approach B) | Single place; cannot be forgotten on a new JSON route |
| Order for 415 vs 413 | Drain first, 413 wins | Matches the spec assumption and the `http-hardening` rule that size comes first |
| Per-IP limiter placement | Second limiter in the auth controller, after decode | Reuses `throttle`; a wrong content type costs no slot |
| Header cap | `MaxHeaderBytes` field only | Standard library does the work; no custom middleware |
| Visible-character test | Reject U+FFFD and require one rune outside space, Cf and Cc | Keeps ZWJ emoji sequences legal |
| Strict query scope | `/feed` only | Only route that reads parameters |

> **Project-level decisions:** the JSON-only body rule is a convention future routes must follow; it is recorded as AD-011 in `.specs/STATE.md`.

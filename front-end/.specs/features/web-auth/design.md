# Web Auth Design

**Spec**: `front-end/.specs/features/web-auth/spec.md`
**Status**: Approved

---

## Architecture Overview

F2 adds one module, `src/modules/auth/` (model, viewmodel, view, handler), and one shared package, `src/shared/session/` (cookie, protect wrapper, token in context). Two small edits reach into F1 code: `apiclient` learns to send per-request headers, and `errorpage` learns the `413` page.

Request path is unchanged: `RequestID → Logger → Recover → SecurityHeaders → ServeMux`. Auth routes are plain mux entries. Later features wrap their routes with `session.Protect`.

```mermaid
graph TD
    B[Browser form POST] --> H[auth.Handler]
    H --> BR[bodyLimit 64 KiB]
    H --> VM[auth ViewModel: validate fields]
    VM -- invalid --> V[auth views templ]
    VM -- valid --> M[auth.Model]
    M --> C[apiclient.Client DefaultTimeout]
    C -- X-Forwarded-For from ctx --> API[(Back-end API)]
    M -- token --> S[session.Set cookie]
    M -- APIError --> VM
    C -. ErrUnavailable .-> EP[errorpage 503]
    P[session.Protect] -- cookie token in ctx --> FH[future handler]
    FH -- APIError 401 --> SR[session.Unauthorized]
    SR --> LG[/login redirect + cookie cleared/]
    V --> L[shared/layout Auth shell]
```

### Approaches considered (token and client IP to the API)

| Option | Trade-off | Pick |
|--------|-----------|------|
| **A. Both ride the request `context`: `session.TokenFrom(ctx)` for handlers, `apiclient.WithClientIP(ctx, ip)` for the client** | `Client.Do` keeps its signature; F3-F5 modules keep calling `Do(ctx, ..., token, ...)` with the token from `TokenFrom`; IP is added once at the edge | ✅ |
| B. Add a `headers http.Header` or options argument to `Do` | Explicit, but touches every future call site and every F1 test | ❌ |
| C. Wrap the client per request (`client.ForRequest(r)`) | Clean at call sites, but builds an object per request and hides the timeout wiring AUTH-27 must pin | ❌ |

Token stays an explicit `Do` argument (F1 contract, FND-20). Only the client IP uses context, because it is cross-cutting and only the browser-facing hop knows it.

---

## Code Reuse Analysis

### Existing Components to Leverage

| Component | Location | How to Use |
|-----------|----------|------------|
| `apiclient.Client`, `APIError`, `ErrUnavailable`, `DefaultTimeout` | `src/shared/apiclient/` | Auth model calls `Do` for `/auth/register` and `/auth/login`; `errors.As` on `*APIError` branches on `Code` and `Status` |
| `errorpage.Write` / `Fail` | `src/shared/errorpage/errorpage.go` | `Fail` already maps `ErrUnavailable` to 503 (AUTH-27); extend the status map with 413 |
| `layout.Auth` shell, `PageVM`, `Brand` | `src/shared/layout/` | Login and register render in `Auth`; `PageVM` gains `ToastKey` for AUTH-15 |
| `httpx.Render` | `src/shared/httpx/render.go` | All pages and re-renders; it already sets `Cache-Control: no-store` |
| `i18n.T(ctx, key)` + `pt-BR.json` | `src/shared/i18n/` | Every label, hint, error and alert; `layout.logout` already exists |
| `config.Load(getenv)` | `src/shared/config/config.go` | Add `CookieSecure bool` parsed from `COOKIE_SECURE` (AUTH-12, AUTH-31) |
| `app.Run`, `WithRoutes`, `Routes` | `src/app/` | `Run` builds the client from `cfg.APIURL` with `DefaultTimeout` and registers auth routes |
| `testutil` helpers | `tests/testutil/testutil.go` | Fake API server and router builders for black-box tests |
| Mock markup and classes | `ui/login.html`, `ui/register.html`, `ui/css/styles.css` (`.card`, `.field`, `.hint`, `.error`, `.alert`, `.auth__*`) | Views reproduce these byte-for-byte in templ |

### Integration Points

| System | Integration Method |
|--------|--------------------|
| Back-end `POST /auth/register`, `POST /auth/login` | JSON via `apiclient.Do`; branch on `error.code` (`already_exists`, `validation_failed`, `invalid_credentials`, `rate_limited`) |
| Back-end login rate limit | `X-Forwarded-For` from the browser peer IP; back-end must run with `TRUST_FORWARDED_FOR=true` (F6 sets it in compose) |
| Browser | `session` cookie; `303` redirects; `HX-Redirect` for htmx |

---

## Components

### `session` (shared)

- **Purpose**: Own the cookie and the "is there a session" rule, so no module touches the cookie.
- **Location**: `src/shared/session/`
- **Interfaces**:
  - `Config{Secure bool}` and `New(cfg Config) *Manager`
  - `(*Manager) Set(w http.ResponseWriter, token string)` - AUTH-11, AUTH-12: `HttpOnly`, `SameSite=Lax`, `Path=/`, `MaxAge=86400`
  - `(*Manager) Clear(w http.ResponseWriter)` - AUTH-17: same name and path, `MaxAge=-1` (Go writes `Max-Age=0`), `HttpOnly`
  - `(*Manager) Token(r *http.Request) (string, bool)` - non-empty cookie only
  - `(*Manager) Protect(next http.Handler) http.Handler` - AUTH-20..22: no token → redirect; token → `next` with `WithToken(ctx)`
  - `(*Manager) Unauthorized(w, r)` - AUTH-23: `Clear` then redirect to `/login`
  - `TokenFrom(ctx context.Context) string`
  - `Redirect(w, r, to string)` - `303`, or `200` + `HX-Redirect` when `HX-Request: true` (AUTH-21, AUTH-23)
- **Dependencies**: `net/http` only. No API, no templ.
- **Reuses**: nothing; new.

### `apiclient` additions

- **Purpose**: Carry the browser IP to the API without changing `Do`'s signature.
- **Location**: `src/shared/apiclient/client.go`, new `src/shared/apiclient/clientip.go`
- **Interfaces**:
  - `WithClientIP(ctx context.Context, ip string) context.Context`
  - `Do` sets `X-Forwarded-For` from the context value when present, and never copies a header from anywhere else (AUTH-25, AUTH-26)
  - `ClientIP(r *http.Request) string` - host part of `r.RemoteAddr` via `net.SplitHostPort`; falls back to `RemoteAddr` when it has no port; ignores `X-Forwarded-For` (AUTH-26)
- **Dependencies**: stdlib.
- **Reuses**: `Client.Do` as is.

### `auth.Model`

- **Purpose**: The only code that speaks HTTP to the auth endpoints.
- **Location**: `src/modules/auth/model.go`
- **Interfaces**:
  - `NewModel(c *apiclient.Client) *Model`
  - `Register(ctx, RegisterInput) error`
  - `Login(ctx, LoginInput) (token string, err error)`
- **Dependencies**: `apiclient`.
- **Reuses**: `Client.Do`. The client given to `NewModel` is built in `app.Run` with `apiclient.DefaultTimeout`; a test over `app` wiring pins AUTH-27 (see Tech Decisions).

### `auth.ViewModel`

- **Purpose**: Hold form values, per-field error keys and the form-level alert key; run the field rules without HTTP.
- **Location**: `src/modules/auth/viewmodel.go`
- **Interfaces**:
  - `RegisterVM{Username, Email string; Errors FieldErrors; AlertKey string}`; `LoginVM{Email string; ...}` (no password field, AUTH-08)
  - `FieldErrors map[string]string` - field name to catalog key
  - `ValidateRegister(in RegisterInput) FieldErrors` - AUTH-03/04/05: username regexp `^[a-zA-Z0-9_]{3,30}$` on the trimmed value; e-mail empty, `> 254`, or no `@` + dotted domain; password `< 8` runes or `> 72` bytes
  - `ValidateLogin(in LoginInput) FieldErrors` - AUTH-13
  - `AlertForError(err error) (key string, status int, handled bool)` - 409 `already_exists`, 401 `invalid_credentials`, 422 `validation_failed`, 429 (also returns the seconds) - AUTH-06/07/14/16
- **Dependencies**: stdlib, `apiclient` error types.
- **Reuses**: nothing; pure functions.

### `auth` views

- **Purpose**: Render the forms exactly as the mock does.
- **Location**: `src/modules/auth/view.templ`
- **Interfaces**: `RegisterPage(vm RegisterVM)`, `LoginPage(vm LoginVM)`, `LogoutAction()` (AUTH-19), inside `layout.Auth` / as a topbar fragment
- **Dependencies**: `layout`, `i18n`.
- **Reuses**: mock classes. Field errors render as `<span class="error" id="<field>-error">`; the input gets `aria-invalid="true"` and `aria-describedby` listing the hint and error ids (AUTH-30). Form-level alert uses `<div class="alert" role="alert">`.

### `auth.Handler`

- **Purpose**: Thin glue: read form, validate, call Model, set cookie or re-render.
- **Location**: `src/modules/auth/handler.go`
- **Interfaces**:
  - `NewHandler(m *Model, s *session.Manager) *Handler`
  - `Routes() map[string]http.Handler`: `GET /login`, `POST /login`, `GET /register`, `POST /register`, `POST /logout`, `GET /logout` (405)
  - Each `POST` wraps the body with `http.MaxBytesReader(w, r.Body, 64<<10)` before `ParseForm` and answers the `413` page on `*http.MaxBytesError` (AUTH-28)
  - `GET /login` and `GET /register` redirect to `/` when `Token` is present (AUTH-24)
  - Puts `WithClientIP(ctx, ClientIP(r))` on the context before calling the Model (AUTH-25)
- **Dependencies**: `Model`, `session.Manager`, `errorpage`, `httpx`.
- **Reuses**: `errorpage.Fail` for `ErrUnavailable` and unexpected errors.

### `app` wiring

- **Purpose**: Build the one API client with `DefaultTimeout` and mount the auth routes.
- **Location**: `src/app/app.go`, `src/app/router.go`
- **Interfaces**: `Run` creates `apiclient.New(cfg.APIURL.String(), apiclient.DefaultTimeout)` and passes `auth.NewHandler(...).Routes()` through `WithRoutes`. A small exported `NewAuthClient(cfg)` function holds the construction so a test can assert the timeout (AUTH-27). It is exported because tests live in `tests/`, outside the `app` package.
- **Dependencies**: `config`, `apiclient`, `auth`, `session`.
- **Reuses**: `WithRoutes`.

### `layout` and `errorpage` edits

- `PageVM.ToastKey string`: when set, `document` renders the message inside `#toast` with class `is-visible` (AUTH-15). No JS needed; the `role="status"` region already exists.
- `errorpage` adds `http.StatusRequestEntityTooLarge` with keys `error.413.title`, `error.413.message` (AUTH-28).
- `config.Config.CookieSecure`: `COOKIE_SECURE` must be `""`, `true` or `false`; anything else returns an error and `main` exits 1 (AUTH-31).

---

## Data Models

```go
type RegisterInput struct{ Username, Email, Password string }
type LoginInput    struct{ Email, Password string }
// API wire shapes (openapi.yaml): RegisterRequest, LoginRequest, LoginResponse{Token string}.
```

No persistence in the web. The only state is the `session` cookie holding the raw JWT.

---

## Error Handling Strategy

| Error Scenario | Handling | User Impact |
|----------------|----------|-------------|
| Web-side field rule fails | `422`, re-render with field errors, no API call | Portuguese error beside the field |
| API `409 already_exists` | `409`, form alert | "Usuário ou e-mail já em uso" |
| API `422 validation_failed` | `422`, generic alert, API message dropped | "Confira os dados e tente de novo" |
| API `401 invalid_credentials` | `401`, one alert, email kept | "E-mail ou senha inválidos" |
| API `429` | `429`, alert with `RetryAfter` seconds (fallback text when `0`) | "Muitas tentativas. Tente de novo em N s" |
| API unreachable or `>5 s` | `errorpage.Fail` → `503` page | Portuguese 503 page |
| Any other API error or decode failure | `errorpage.Fail` → `500` page, logged without body | Portuguese 500 page |
| Body `> 64 KiB` | `413` page, API not called | Portuguese 413 page |
| Protected route, no cookie | `303` `/login` (`HX-Redirect` for htmx) | Login page |
| Protected call returns `401` | `Unauthorized`: clear cookie, redirect to `/login` | Login page, session gone |

---

## Risks & Concerns

| Concern | Location (file:line) | Impact | Mitigation |
|---------|----------------------|--------|------------|
| `errorpage.Write` silently renders any unknown status as 500, so a missing 413 entry would hide behind a 500 page | `src/shared/errorpage/errorpage.go:29` | AUTH-28 passes the status check by luck or fails with the wrong page | Add the 413 entry; the test asserts status and body text, not only status (lesson L-002) |
| `Client.Do` never closes over a header source; adding the IP to context risks a stale or spoofed value if a later feature passes a context that carries it from the wrong request | `src/shared/apiclient/client.go:35` | Wrong IP reaches the login limiter | `WithClientIP` is called only in `auth.Handler` from `r.RemoteAddr`; test asserts the browser's own `X-Forwarded-For` never reaches the API (AUTH-26) |
| `DefaultTimeout` was unused in production in F1 (lessons L-005, L-008) | `src/shared/apiclient/client.go:21` | AUTH-27 could pass with an unused constant | `NewAuthClient` is the only constructor `Run` uses; the test calls the real `app` wiring against a fake API that sleeps past 5 s |
| Toast text relies on `is-visible` set server-side and never hidden again (the mock hides it with JS after a delay) | `ui/css/styles.css:154-160`, `ui/js/app.js:18` | Success message stays on screen until the next navigation | Accepted: the page is a fresh navigation; the message is one line and `role="status"`. Reported as open item for UAT |
| Brand-color text contrast about 4.0:1 on white (open since F1) | `ui/css/styles.css` | Links on the auth pages | Unchanged; `ui/` must not change |
| No CSRF token; defense is `SameSite=Lax` plus POST-only (confirmed assumption) | `src/modules/auth/handler.go` | A cross-site top-level `POST` is blocked by `Lax`; same-site subdomain attacks are not | Accepted for scope; tests assert no mutation by `GET /logout` (AUTH-18) |

---

## Tech Decisions (only non-obvious ones)

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Token and IP transport | Token explicit argument to `Do`, client IP via context | See approaches table; keeps F1's `Do` signature and FND-20 intact |
| Session package location | `src/shared/session/`, not inside `auth` | Roadmap puts it in `shared/`; F3-F5 import `Protect` without importing `auth` |
| Unauthorized handling | A helper handlers call (`Unauthorized`), not response inspection in the middleware | The middleware never sees the API answer; the handler does |
| AUTH-27 test | Black-box: real `app` wiring plus a fake API that sleeps past 5 s, asserting `503`; one extra unit test asserts `NewAuthClient` uses `DefaultTimeout` | The outcome test proves the behavior, the unit test keeps it fast to run in the mutation sensor |
| Email format check | `@` present, non-empty local part, dotted domain; no RFC 5322 parser | Matches the API's "must have a dot in the domain"; the API stays the authority |
| Password length | `utf8.RuneCountInString >= 8` and `len([]byte) <= 72` | Spec: at least 8 characters, at most 72 bytes |

> **Project-level decisions:** the session cookie name and attributes and the "token explicit, client IP in context" rule are conventions F3-F5 must follow. Both are recorded as AD-008 and AD-009 in `.specs/STATE.md`.

# Web Foundation Design

**Spec**: `front-end/.specs/features/web-foundation/spec.md`
**Status**: Draft

---

## Architecture Overview

One Go module `devkurt/front-end`, same shape as the back-end: `src/` for code, `tests/` for black-box tests, `src/cmd/web` as the entry point, one folder per module under `src/modules/`, shared pieces under `src/shared/`. F1 ships the shared pieces and the `ops` module only; later features add their own module folders.

Request path: `RequestID → Logger → Recover → SecurityHeaders → ServeMux`. The mux holds `GET /healthz`, `GET /static/`, and a catch-all `/` that renders the 404 page. Views are templ components; handlers render through `httpx.Render`.

```mermaid
graph TD
    main[cmd/web main] --> app[app.Run]
    app --> cfg[shared/config]
    app --> router[app.NewRouter]
    router --> mw[httpx: RequestID, Logger, Recover, SecurityHeaders]
    mw --> mux[ServeMux]
    mux --> ops[modules/ops health]
    mux --> static[assets.Static]
    mux --> nf[errorpage 404]
    nf --> layout[shared/layout App / Auth]
    layout --> i18n[shared/i18n T ctx key]
    static --> ui[ui/css/styles.css + static/a11y.css]
    mw -. panic .-> ep[errorpage 500]
    handlers[future module handlers] --> api[shared/apiclient]
    api -. ErrUnavailable .-> ep503[errorpage 503]
```

### Approaches considered (layout and text)

| Option | Trade-off | Pick |
|--------|-----------|------|
| **A. `T(ctx, key)` with a catalog read from the context, default pt-BR** | Tiny; tests can swap in a sentinel catalog to prove no literal text; English later means one new catalog and a resolver | ✅ |
| B. Global `T(key)` | Simplest, but tests cannot swap the catalog without mutable globals | ❌ |
| C. Inject a translator into every ViewModel | Explicit, but every ViewModel carries it | ❌ |

Static assets: **A. composite `fs.FS` in a root `assets.go`** (maps `styles.css` to `ui/css/styles.css`, everything else to `static/`). `go:embed` cannot reach files outside its package directory, and `ui/` must stay untouched, so the embedding package sits at the module root. Alternative B (copy `styles.css` into `static/` at build) duplicates the file and risks drift, so it is rejected.

---

## Code Reuse Analysis

### Existing Components to Leverage

| Component | Location | How to Use |
|-----------|----------|------------|
| Base layout, classes, tokens | `front-end/ui/*.html`, `ui/css/styles.css` | Copied into `layout.templ`; CSS served as-is |
| Server and shutdown shape | `back-end/src/app/server.go`, `app.go` | Same timeouts, `Run(ctx, cfg)` with graceful shutdown |
| Route map pattern | `back-end/src/app/app.go` `APIRoutes` | Same `map[pattern]http.Handler` passed to `NewRouter` |
| Error body shape | `openapi.yaml` `Error` schema | Decoded by `apiclient.NewAPIError` |
| Test layout | `back-end/tests/` | `front-end/tests/` mirrors `src/` |

### Integration Points

| System | Integration Method |
|--------|--------------------|
| Back-end API | `apiclient.Client` over HTTP to `API_URL`; F1 calls no endpoint yet, it is proven against `httptest` servers |
| Browser | HTML from templ, CSS from `/static/`, no JavaScript in F1 |

---

## Components

### config

- **Purpose**: Read `PORT` and `API_URL` from the environment and validate them.
- **Location**: `src/shared/config/config.go`
- **Interfaces**:
  - `Load(getenv func(string) string) (Config, error)` - defaults `3000` and `http://localhost:8080`; error when `API_URL` is not an absolute `http(s)` URL
- **Dependencies**: stdlib `net/url`
- **Reuses**: back-end `shared/config` idea (function takes `getenv` so tests need no real env)

### i18n

- **Purpose**: Resolve text keys to Portuguese strings.
- **Location**: `src/shared/i18n/i18n.go`, `src/shared/i18n/pt-BR.json` (embedded)
- **Interfaces**:
  - `type Catalog map[string]string`
  - `Default() Catalog` - the embedded pt-BR catalog
  - `WithCatalog(ctx, Catalog) context.Context`
  - `T(ctx context.Context, key string) string` - ctx catalog, else default; missing key returns the key and logs a warning
- **Dependencies**: `embed`, `encoding/json`, `log/slog`

### apiclient

- **Purpose**: The only way modules talk to the API; turns every failure into a typed error.
- **Location**: `src/shared/apiclient/errors.go`, `client.go`
- **Interfaces**:
  - `New(baseURL string, timeout time.Duration) *Client`
  - `(*Client).Do(ctx, method, path, token string, in, out any) error` - `in` encoded as JSON when non-nil, `out` decoded on 2xx when non-nil
  - `type APIError struct { Status int; Code, Message string; RetryAfter int }` with `Error()`
  - `NewAPIError(resp *http.Response) *APIError` - tolerant of non-JSON bodies (`Code: "unknown"`), reads `Retry-After` seconds
  - `var ErrUnavailable` - network failure or timeout; a cancelled caller context returns `ctx.Err()` instead
- **Dependencies**: `net/http`, `encoding/json`
- **Reuses**: error shape from `openapi.yaml`

### httpx

- **Purpose**: Cross-cutting HTTP pieces.
- **Location**: `src/shared/httpx/` - `requestid.go`, `logger.go`, `headers.go`, `render.go`, `recover.go`
- **Interfaces**:
  - `RequestID(next) http.Handler`, `RequestIDFrom(ctx) string` - 16 random bytes as hex, header `X-Request-Id`
  - `Logger(*slog.Logger) func(http.Handler) http.Handler` - one line: method, path, status, duration_ms, request_id; recorder implements `Unwrap`
  - `SecurityHeaders(next)` - CSP, nosniff, DENY
  - `Render(w, r, status int, c templ.Component)` - renders to a buffer first, then writes `Content-Type: text/html; charset=utf-8`, `Cache-Control: no-store`, status; a render error answers a plain `500`
  - `Recover(*slog.Logger, onPanic http.HandlerFunc) func(http.Handler) http.Handler`
- **Dependencies**: `templ`, `log/slog`
- **Reuses**: back-end `shared/httpx` middleware style

### layout

- **Purpose**: The two page shells from the mock plus the accessibility additions.
- **Location**: `src/shared/layout/layout.templ`, `viewmodel.go`
- **Interfaces**:
  - `type PageVM struct { TitleKey string; Actions templ.Component }`
  - `templ App(vm PageVM)` - skip link, `header.topbar` (logo + optional actions), `main#main.container.stack[tabindex=-1]`, toast; children render inside `main`
  - `templ Auth(vm PageVM)` - skip link, `main#main.auth[tabindex=-1] > .auth__box` with the logo and children, toast
  - Shared `document` head: charset, viewport, theme-color `#ED2590`, `<title>`, `/static/styles.css`, `/static/a11y.css`, `<html lang="pt-BR">`
  - The layout never emits `<h1>`; each page owns exactly one
- **Dependencies**: `i18n`, `templ`
- **Reuses**: `ui/index.html`, `ui/login.html` markup; toast `role="status" aria-live="polite"`

### a11y.css

- **Purpose**: Accessibility rules the mock lacks, added without editing `styles.css`.
- **Location**: `static/a11y.css`
- **Rules**: `.skip-link` (off-screen until `:focus`, then visible at top-left); solid `:focus-visible` outline in `var(--brand)` (see Risks); `min-width`/`min-height` 24 px on `.btn`, `.like`, `.topbar a`
- **Dependencies**: variables from `styles.css`

### assets

- **Purpose**: Serve `/static/` from embedded files.
- **Location**: `assets.go` (package `frontend`, module root)
- **Interfaces**:
  - `Static() http.Handler` - `http.FileServerFS` over a composite `fs.FS`; `styles.css` → `ui/css/styles.css`, other names → `static/<name>`
- **Dependencies**: `embed`, `io/fs`

### errorpage

- **Purpose**: Localized 404, 500 and 503 pages.
- **Location**: `src/shared/errorpage/errorpage.templ`, `errorpage.go`
- **Interfaces**:
  - `type ViewModel struct { Status int; TitleKey, MessageKey string }`
  - `Write(w, r, status int)` - 404, 500, 503; any other status renders as 500
  - `Fail(w, r, err error)` - `ErrUnavailable` → 503, anything else → 500 and logs the error
- **Dependencies**: `layout`, `httpx`, `apiclient`, `i18n`

### ops module

- **Purpose**: `GET /healthz` of the web itself.
- **Location**: `src/modules/ops/handler.go`
- **Interfaces**: `NewHandler() *Handler`, `(*Handler).Health(w, r)` answers `200 {"status":"ok"}` as JSON. JSON only, so no view or ViewModel.

### app

- **Purpose**: Wire and run.
- **Location**: `src/app/router.go`, `server.go`, `app.go`; `src/cmd/web/main.go`
- **Interfaces**:
  - `Routes(ops *ops.Handler) map[string]http.Handler`
  - `NewRouter(Deps{Logger, Routes}) http.Handler` - mux plus `GET /static/` plus catch-all 404, wrapped in the middleware chain
  - `Run(ctx, cfg) error` - serves, shuts down within 10 s on ctx cancel
  - `main` - `signal.NotifyContext(SIGINT, SIGTERM)`, `config.Load`, exit 1 with the reason on error

---

## Data Models

No persistence. In-memory structs only: `Config{Port string; APIURL *url.URL}`, `Catalog`, `PageVM`, `errorpage.ViewModel`, `APIError`.

---

## Error Handling Strategy

| Error Scenario | Handling | User Impact |
|----------------|----------|-------------|
| Invalid `API_URL` | `Load` returns error, `main` prints it, exit 1 | Process does not start |
| Unknown path | Catch-all renders 404 page | Portuguese page with link to `/` |
| Handler panic | `Recover` logs stack, renders 500 page | Portuguese page, no panic text |
| API down or slow (> 5 s) | `Do` returns `ErrUnavailable`; handler calls `errorpage.Fail` | 503 page |
| API 4xx/5xx with error body | `Do` returns `*APIError`; the module decides (F2+) | Module-specific |
| Template render error | `Render` buffers, answers plain `500` | Blank 500, logged |
| Missing text key | `T` returns the key, logs a warning | Key visible, caught by tests |

---

## Risks & Concerns

| Concern | Location (file:line) | Impact | Mitigation |
|---------|----------------------|--------|------------|
| Focus ring is brand color at 35% alpha: about 1.4:1 on white, below the 3:1 non-text contrast of WCAG 2.2 AA | `front-end/ui/css/styles.css:49` | Keyboard users may not see focus | `a11y.css` overrides `:focus-visible` with a solid `var(--brand)` outline (about 4.0:1 on white, 4.7:1 on dark). Spec FND-16 amended |
| Brand `#ED2590` as text or button background is about 4.0:1 on white, below 4.5:1 for normal text (WCAG 1.4.3) | `ui/css/styles.css` (`a`, `.btn`) | Low-vision readability | Out of F1 scope and a design call; left untouched and listed as an open item for the user |
| `ui/index.html` has no `<h1>` | `front-end/ui/index.html` | Missing page heading | Layout never emits `<h1>`; every page template adds one; layout tests assert it per page |
| Inline `style=""` in the mock | `ui/index.html:25`, `ui/login.html:16` | Blocks a strict CSP | CSP allows `style-src 'unsafe-inline'` (confirmed assumption); scripts stay `'self'` |
| `templ` CLI is not installed on this machine | n/a | `templ generate` fails | Pin it as a module tool (`go get -tool`); run `go tool templ generate`; no global install |
| 24 × 24 target size cannot be measured without a browser | n/a | Rule could regress unseen | Test asserts the CSS rules exist; a real check needs a browser run, offered to the user at the end |
| `/` has no route until F2/F3, so the 404 page's home link also lands on 404 | `errorpage.templ` | Dead link in F1 only | Accepted; F2 adds the redirect, F3 the feed |
| `go:embed` cannot reach `ui/` from `src/` | n/a | Static route cannot embed styles | Root `assets.go` (see Approaches) |

---

## Tech Decisions (only non-obvious ones)

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Text lookup | `T(ctx, key)` with catalog in context | Tests swap a sentinel catalog to prove no literal text; English later is a new catalog plus a resolver |
| "No literal text" check | Render each page with a sentinel catalog, assert every visible text node and `aria-label`/`placeholder`/`title`/`alt` carries the sentinel | Behavioral, no template parsing; brand name `devkut` comes from a Go constant |
| A11y automated check | Structural HTML test with `golang.org/x/net/html` (skip link first focusable, `main#main`, one `h1` per page, no positive `tabindex`, interactive elements have names) | Go has no axe; the full audit would need a browser |
| htmx file | Vendored in F3 with its first use; F1 loads no JavaScript | Nothing in F1 needs it; keeps CSP script rule trivial |
| Generated code | `*_templ.go` git-ignored; `go tool templ generate` before build and test | Confirmed assumption |
| Module tools | `templ` pinned with `go get -tool` | Reproducible, no global install |
| Dependencies | `github.com/a-h/templ`, `golang.org/x/net` (tests only) | Nothing else; stdlib for the rest |

> **Project-level decisions:** none new. The design conforms to AD-001, AD-005, AD-006 and AD-007.

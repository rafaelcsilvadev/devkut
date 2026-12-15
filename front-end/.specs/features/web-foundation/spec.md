# Web Foundation Specification

## Problem Statement

The front-end has no code yet, only a static mock in `front-end/ui/`. Every later feature (auth, feed, posts, likes) needs the same base: a running Go server, a templ layout that matches the mock, Portuguese text, keyboard-friendly pages, and a typed client for the API. This feature builds that base and nothing else.

## Goals

- [ ] `front-end/` builds from a clean checkout with `templ generate && go build ./...` and serves a page on `PORT`.
- [ ] The base layout reproduces the markup and CSS classes of `front-end/ui/` without editing any file under `front-end/ui/`.
- [ ] Every page is fully usable with the keyboard alone and written in Portuguese (`pt-BR`).
- [ ] A shared API client turns every API failure into one typed error, ready for the feature modules.

## Out of Scope

| Feature | Reason |
|---------|--------|
| Register, login, logout, session cookie, auth middleware | `web-auth` (F2) |
| Feed, posts, likes pages and htmx fragments | F3, F4, F5 |
| Forwarding the client IP in `X-Forwarded-For` | Needed by login only; `web-auth` |
| Editing `front-end/ui/` files | It is the visual base; the web copies it into templ, never changes it |
| `front-end/ui/js/app.js` (mock data, client-side validation) | Replaced by server-side rendering and htmx |
| Dockerfile, root `docker-compose.yml`, `go.work` | `web-wrap-up` (F6) |
| English, language switcher, `Accept-Language`, `lang` cookie, `POST /language` | Deferred: the web stays simple and Portuguese-only for now (AD-007) |
| Right-to-left layouts, per-user language saved in the API | Not needed for the portfolio |
| Light/dark toggle | The CSS already follows `prefers-color-scheme` |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
|-----------------------|----------------|-----------|------------|
| Requirement ID prefix | `FND-NN` | `validate_spec.py` accepts one hyphen only; the feature prefix keeps IDs unique across features | y |
| Translation storage | One embedded `pt-BR.json` plus a small `T(key)` helper, no library, no locale switching | Keeps views free of literal text so English is a later add-on; zero dependency | y |
| Keyboard standard | WCAG 2.2 AA for focus order, visible focus, bypass blocks, target size | Recognized, testable target | y |
| Accessibility additions | Added in the Go layout (skip link markup plus an additive `a11y.css` linked by it); `ui/css/styles.css` stays untouched | Respects "do not change the UI base" | y |
| htmx delivery | One vendored `htmx.min.js` under `static/`, no CDN | No third-party request at runtime; works with a strict CSP | y |
| Content-Security-Policy | `default-src 'self'; style-src 'self' 'unsafe-inline'` | The mock uses inline `style=""` attributes that must keep working; scripts stay `'self'` only | y |
| Default port and API URL | `PORT=3000`, `API_URL=http://localhost:8080` | Back-end already uses 8080 | y |
| Contrast of brand text (about 4.0:1 on white) | Left untouched; reported as an open item | It is a design call and `ui/` must not change | n |
| Generated `*_templ.go` | Git-ignored; produced by `templ generate` in build and test | Avoids noisy diffs | y |
| Time budget for API calls | 5 seconds per request | Short enough for a page load, long enough for local use | y |

**Open questions:** none - all resolved or logged above. The brand-contrast assumption is the user's call (see design Risks).

---

## User Stories

### P1: Server boots and reports health ⭐ MVP

**User Story**: As an operator, I want the web to start from environment variables and answer a health check so that I know it is alive.

**Why P1**: Every other story needs a running server.

**Acceptance Criteria**:

1. WHEN the process starts THEN the web SHALL listen on `PORT` (default `3000`) and read `API_URL` (default `http://localhost:8080`). <!-- FND-01 -->
2. IF `API_URL` is not an absolute `http` or `https` URL THEN the web SHALL print the reason and exit with code 1 before listening. <!-- FND-02 -->
3. WHEN a client requests `GET /healthz` THEN the web SHALL answer `200` with `{"status":"ok"}` and SHALL NOT call the API. <!-- FND-03 -->
4. WHEN the process receives `SIGTERM` or `SIGINT` THEN the web SHALL stop accepting connections and finish in-flight requests within 10 seconds. <!-- FND-04 -->

**Independent Test**: Start with `API_URL=ftp://x` and see exit code 1; start normally and `curl /healthz` returns `{"status":"ok"}`.

---

### P1: Base layout from the UI mock ⭐ MVP

**User Story**: As a visitor, I want pages that look like the approved mock so that the product has one consistent face.

**Why P1**: All later pages render inside this layout.

**Acceptance Criteria**:

1. WHEN a page renders THEN the web SHALL emit the `<head>`, `topbar`, `container` and `toast` markup and CSS classes found in `front-end/ui/index.html`, `login.html` and `register.html`. <!-- FND-05 -->
2. WHEN a client requests `GET /static/<file>` for a file in the static directory THEN the web SHALL serve it with its content type, and `/static/styles.css` SHALL be the unchanged `front-end/ui/css/styles.css`. <!-- FND-06 -->
3. IF a client requests a path with no route THEN the web SHALL answer `404` with a Portuguese page rendered in the base layout and a link to `/`. <!-- FND-07 -->
4. IF a handler panics THEN the web SHALL answer `500` with a Portuguese page in the base layout and SHALL NOT expose the panic text. <!-- FND-08 -->
5. The web SHALL leave every file under `front-end/ui/` byte-for-byte unchanged. <!-- FND-09 -->

**Independent Test**: Render the layout in a test and compare its class list with the mock; `git diff --stat front-end/ui` is empty; `curl /nope` returns `404` HTML.

---

### P1: Text in Portuguese from one catalog ⭐ MVP

**User Story**: As a visitor, I want every label and message in Portuguese so that I understand the site.

**Why P1**: Text keys are the base of every later view; adding them late means rewriting views. English can be added later by adding a second catalog, with no view changes.

**Acceptance Criteria**:

1. The web SHALL render every user-facing string through a catalog key resolved from one embedded `pt-BR.json`, and no `.templ` file SHALL hold literal user-facing text. <!-- FND-10 -->
2. WHEN a page renders THEN the web SHALL set `<html lang="pt-BR">`. <!-- FND-11 -->
3. IF a key is missing from the catalog THEN the web SHALL render the key itself and SHALL log a warning. <!-- FND-12 -->

**Independent Test**: A test scans the `.templ` sources for literal text; a test renders a view with an unknown key and sees the key in the output.

---

### P1: Keyboard-first pages ⭐ MVP

**User Story**: As a keyboard user, I want to move through every page with Tab, Enter and Space so that I never need a mouse.

**Why P1**: Accessibility is hardest to retrofit; the layout is where it is decided.

**Acceptance Criteria**:

1. WHEN a page renders THEN the web SHALL place a "skip to content" link as the first focusable element, hidden until focused, that moves focus to `<main id="main">`. <!-- FND-13 -->
2. WHEN a page renders THEN the web SHALL expose a `main` landmark and, on pages with the topbar, a `header` landmark; each page template SHALL hold exactly one `<h1>`. <!-- FND-14 -->
3. The web SHALL NOT use a positive `tabindex`. DOM order equal to visual order is a manual UAT check (needs a browser). <!-- FND-15 -->
4. WHILE an interactive element has keyboard focus THE web SHALL draw a solid 3 px outline in the brand color (`a11y.css` overrides the translucent ring of `styles.css`, which is about 1.4:1 on white), and no stylesheet SHALL remove it. <!-- FND-16 -->
5. WHEN a keyboard user presses Enter on a link, or Enter or Space on a button, THEN the web SHALL activate it. <!-- FND-17 -->
6. The web SHALL give every interactive element an accessible name and a hit area of at least 24 × 24 CSS pixels. <!-- FND-18 -->
7. WHEN the toast shows a message THEN the web SHALL announce it through the existing `role="status"` live region without moving focus. <!-- FND-19 -->

**Independent Test**: Tab once on any page and see the skip link; activate it and focus lands on `main`; an automated check (axe or equivalent in the test suite) reports no violations for the layout.

---

### P1: Typed API client ⭐ MVP

**User Story**: As a module author, I want one client that calls the API and returns typed errors so that every module handles failures the same way.

**Why P1**: Auth, feed, posts and likes all depend on it.

**Acceptance Criteria**:

1. WHEN a module calls the client with a token THEN the client SHALL send `Authorization: Bearer <token>`, and WHEN it sends a body THEN it SHALL send `Content-Type: application/json`. <!-- FND-20 -->
2. WHEN the API answers with status ≥ 400 and a body `{"error":{"code","message"}}` THEN the client SHALL return an `APIError` holding the HTTP status, the `code` and the `message`. <!-- FND-21 -->
3. IF the API answers with status ≥ 400 and a body that is not that shape THEN the client SHALL return an `APIError` with the status and the code `unknown`. <!-- FND-22 -->
4. IF the API is unreachable or does not answer within 5 seconds THEN the client SHALL return `ErrUnavailable`. Callers SHALL build the client with `apiclient.DefaultTimeout` (5 s); the wiring is asserted by the first feature that creates a client. <!-- FND-23 -->
5. WHEN a handler receives `ErrUnavailable` THEN the web SHALL answer `503` with a Portuguese page in the base layout. <!-- FND-24 -->
6. WHEN the API answers `429` THEN the client SHALL expose the `Retry-After` value in seconds on the `APIError`. <!-- FND-25 -->

**Independent Test**: Run the client against `httptest` servers returning `200`, `422` with the error shape, `500` with plain text, `429` with `Retry-After: 30`, and a handler that sleeps past the timeout.

---

### P2: Safe defaults, logs and tooling

**User Story**: As an operator and a developer, I want safe response headers, request logs and one command to build and test so that the base is production-shaped.

**Why P2**: Not needed to see a page, but cheaper now than after four features.

**Acceptance Criteria**:

1. The web SHALL send `Content-Security-Policy: default-src 'self'; style-src 'self' 'unsafe-inline'`, `X-Content-Type-Options: nosniff` and `X-Frame-Options: DENY` on every response. <!-- FND-26 -->
2. The web SHALL send `Cache-Control: no-store` on every HTML response. <!-- FND-27 -->
3. WHEN a request finishes THEN the web SHALL log one structured line (`slog`) with method, path, status, duration in ms and a request ID, and SHALL return that ID in `X-Request-Id`. <!-- FND-28 -->
4. WHEN a developer runs the documented test command THEN the project SHALL run `templ generate` and `go test ./...` from `front-end/` and exit non-zero if any test fails. <!-- FND-29 -->

**Independent Test**: `curl -i /` shows the headers; the log shows one line per request; the test command passes on a clean checkout.

---

## Edge Cases

- WHEN a request path is `/static/../go.mod` THEN the web SHALL NOT return that file (the mux redirects to the cleaned path, which answers `404`). <!-- covered by FND-06 -->

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
|----------------|-------|-------|--------|
| FND-01 | P1: Server boots | Tasks | In Tasks |
| FND-02 | P1: Server boots | Tasks | In Tasks |
| FND-03 | P1: Server boots | Tasks | In Tasks |
| FND-04 | P1: Server boots | Tasks | In Tasks |
| FND-05 | P1: Base layout | Tasks | In Tasks |
| FND-06 | P1: Base layout | Tasks | In Tasks |
| FND-07 | P1: Base layout | Tasks | In Tasks |
| FND-08 | P1: Base layout | Tasks | In Tasks |
| FND-09 | P1: Base layout | Tasks | In Tasks |
| FND-10 | P1: Text in Portuguese | Tasks | In Tasks |
| FND-11 | P1: Text in Portuguese | Tasks | In Tasks |
| FND-12 | P1: Text in Portuguese | Tasks | In Tasks |
| FND-13 | P1: Keyboard-first pages | Tasks | In Tasks |
| FND-14 | P1: Keyboard-first pages | Tasks | In Tasks |
| FND-15 | P1: Keyboard-first pages | Tasks | In Tasks |
| FND-16 | P1: Keyboard-first pages | Tasks | In Tasks |
| FND-17 | P1: Keyboard-first pages | Tasks | In Tasks |
| FND-18 | P1: Keyboard-first pages | Tasks | In Tasks |
| FND-19 | P1: Keyboard-first pages | Tasks | In Tasks |
| FND-20 | P1: Typed API client | Tasks | In Tasks |
| FND-21 | P1: Typed API client | Tasks | In Tasks |
| FND-22 | P1: Typed API client | Tasks | In Tasks |
| FND-23 | P1: Typed API client | Tasks | In Tasks |
| FND-24 | P1: Typed API client | Tasks | In Tasks |
| FND-25 | P1: Typed API client | Tasks | In Tasks |
| FND-26 | P2: Safe defaults | Tasks | In Tasks |
| FND-27 | P2: Safe defaults | Tasks | In Tasks |
| FND-28 | P2: Safe defaults | Tasks | In Tasks |
| FND-29 | P2: Safe defaults | Tasks | In Tasks |

**Coverage:** 29 total, 29 mapped to tasks, 0 unmapped.

---

## Success Criteria

- [ ] `templ generate && go test ./...` passes from a clean checkout of `front-end/`.
- [ ] `git diff --stat front-end/ui` is empty after the feature.
- [ ] Tab, Enter and Space alone reach and activate every control on the 404 page.
- [ ] No `.templ` file holds literal user-facing text, enforced by a test.

# Web Feed Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

Project rules that apply on top: see the test fail first, tests live in `front-end/tests/` (never beside production code), Conventional Commits, one commit per task, never push without an explicit request.

Lessons applied (candidates from web-foundation and web-auth, used as guidance): assert error page bodies and not only status (L-002); test every trigger of a rule (L-003); test exact boundary values (L-004); pin a spec budget in the production path that uses it (L-005, L-008); test every listed edge case (L-009); state and test the outcome for every value of a query parameter (L-010); exact-match rules get near-miss negatives (L-012); keyboard and order criteria as checkable outcomes (L-006).

---

**Design**: skipped (user decision: no architectural choice left; the module mirrors `modules/auth`). Decisions live in `spec.md` (Assumptions table).
**Spec**: `front-end/.specs/features/web-feed/spec.md`
**Status**: Draft

All commands run from `front-end/`. Execute on branch `feat/web-feed` (cut from `main`, which already holds F1 and F2).

Module layout (new): `src/modules/feed/` with `model.go`, `reltime.go`, `viewmodel.go`, `post.templ`, `more.templ`, `fragment.templ`, `page.templ`, `handler.go`; tests in `tests/modules/feed/`.

Notes every task shares:

- The route is `GET /{$}` (exact root). A bare `GET /` pattern would swallow every unknown path, and the router's catch-all must keep answering the 404 page.
- Catalog text has no format arguments (`i18n.T(ctx, key)` only). Relative-time keys hold a `%d` verb and the view does `fmt.Sprintf(i18n.T(ctx, key), n)`.
- Portuguese literals never appear in `.templ` or `.go` sources; the F1 literal-text test enforces it.

---

## Test Coverage Matrix

> Generated from codebase, project guidelines, and spec - confirm before Execute. Guidelines found: root `CLAUDE.md` (tests apart from production code, see red first); the F1/F2 `tests/` tree as the style sample (`tests/testutil/` has `FakeAPI`, `RenderDoc`, `Find*`, `AuditStructure`); no coverage thresholds or CI config exist - strong defaults applied.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
|------------|--------------------|----------------------|------------------|-------------|
| `modules/feed` Model, relative time, ViewModel | unit (ViewModel and time without HTTP; Model against `httptest`) | All branches; 1:1 to spec ACs; every boundary value of the time rule; every cursor value (absent, empty, valid, special chars) | `tests/modules/feed/*_test.go` | `go tool templ generate && go test ./tests/modules/feed/...` |
| `modules/feed` views (templ), `shared/layout` change | unit (render to HTML, parse, assert) | Every AC about markup, ARIA, htmx attributes, text source | `tests/modules/feed/*_test.go`, `tests/shared/layout/*_test.go` | `go tool templ generate && go test ./tests/shared/... ./tests/modules/feed/...` |
| `modules/feed` handler, `app` wiring | integration (`httptest`, real mux, middleware and fake API) | All routes: happy + edge + error paths; assert status, headers, body; every query-parameter value the spec names | `tests/modules/feed/*_test.go`, `tests/app/*_test.go` | `go tool templ generate && go test ./tests/modules/... ./tests/app/...` |
| `static/` assets, catalog `pt-BR.json` | none for the catalog (build gate only); the htmx file is served-and-checked by T1 | - | `tests/assets/*_test.go` | build gate |

## Gate Check Commands

> Generated from codebase - confirm before Execute. No linter config exists; `go vet` and `gofmt` are the lint step (see `make check`).

| Gate Level | When to Use | Command |
|------------|-------------|---------|
| Quick | After tasks with unit tests only | `go tool templ generate && go test ./tests/shared/... ./tests/modules/feed/... ./tests/assets/...` |
| Full | After tasks with integration tests | `go tool templ generate && go test ./...` |
| Build | After phase completion | `make check` (templ generate, gofmt, go vet, go build, go test ./..., `ui/` untouched) |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Shared groundwork

```
T1 → T2
```

### Phase 2: Model and ViewModel

```
T2 → T3 → T4 → T5
```

### Phase 3: Views

```
T5 → T6 → T7 → T8 → T9
```

### Phase 4: Handler and wiring

```
T9 → T10 → T11 → T12 → T13 → T14
```

---

## Task Breakdown

### T1: Vendor htmx into `static/` ✅

**What**: Add the pinned htmx 2.x minified file so the web serves it from `/static/htmx.min.js`.
**Where**: `static/htmx.min.js`
**Depends on**: None
**Reuses**: `assets.go` (the `//go:embed static` already embeds the directory), `tests/assets/assets_test.go`
**Requirement**: FEED-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the asset test requesting `/static/htmx.min.js` fails with 404.
- [x] File comes from the official htmx release (npm tarball or GitHub release), not a CDN link at runtime; the commit body records the version and the SHA-256.
- [x] `GET /static/htmx.min.js` answers `200` with a JavaScript content type, and the body contains the `htmx` global.
- [x] Gate check passes: quick gate command
- [x] Test count: 1 new test passes (no silent deletions)

**Tests**: unit (asset served through `frontend.Static()`)
**Gate**: quick

**Commit**: `feat(web-feed): vendor htmx under static`

---

### T2: Load htmx from the base layout ✅

**What**: Add `<script src="/static/htmx.min.js" defer>` to the shared document head, with no inline script.
**Where**: `src/shared/layout/layout.templ` (modify)
**Depends on**: T1
**Reuses**: `tests/shared/layout/layout_test.go`
**Requirement**: FEED-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: a layout test asserting the script tag fails.
- [x] Both shells (`App` and `Auth`) render exactly one `<script>` and it has `src="/static/htmx.min.js"` and `defer`.
- [x] No `<script>` without `src` exists in either shell, and no `src` points to another host.
- [x] Existing layout tests still pass, including the skip-link-first rule.
- [x] Gate check passes: quick gate command
- [x] Test count: existing layout tests + 3 new pass

**Tests**: unit
**Gate**: quick

**Commit**: `feat(web-feed): load htmx from the base layout`

---

### T3: Feed Model ✅

**What**: `GetFeed(ctx, token, cursor)` calls `GET /feed` and returns a typed page.
**Where**: `src/modules/feed/model.go`
**Depends on**: T2
**Reuses**: `src/modules/auth/model.go` (shape), `apiclient.Client.Do`
**Requirement**: FEED-01, FEED-11, FEED-17, FEED-22

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the Model tests fail to compile or fail on assertions.
- [x] Returns `Page{Posts []Post, NextCursor string, HasMore bool}`; `Post` carries `ID`, `Text`, `Username`, `CreatedAt time.Time`, `LikeCount int`, `LikedByMe bool`.
- [x] Empty `cursor` sends no `cursor` query; a non-empty cursor is sent URL-encoded and arrives decoded once at the fake API, including `+`, `/`, `=` and `&`.
- [x] Sends the token as `Authorization: Bearer` and forwards `X-Forwarded-For` from the context IP.
- [x] `posts: null` decodes to an empty slice; `next_cursor: null` gives `HasMore == false`; a string gives `HasMore == true` with the value unchanged.
- [x] API errors come back as `*apiclient.APIError` with status and code; a dead server returns `ErrUnavailable`; a body that is not JSON returns an error that is neither.
- [x] Gate check passes: quick gate command
- [x] Test count: >= 9 tests pass

**Tests**: unit (against `httptest`)
**Gate**: quick

**Commit**: `feat(web-feed): add the feed model`

---

### T4: Relative post time ✅

**What**: Pure function that turns `created_at` and "now" into a catalog key plus a number, or a formatted date.
**Where**: `src/modules/feed/reltime.go`
**Depends on**: T3
**Reuses**: nothing (new)
**Requirement**: FEED-04, FEED-27

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: boundary tests fail.
- [x] Age 0 s and 59 s → `agora`; 60 s → `há 1 min`; 59 min 59 s → `há 59 min`; 60 min → `há 1 h`; 23 h 59 min → `há 23 h`; 24 h → `dd/mm/aaaa`.
- [x] A future `created_at` (+1 s and +1 day) → `agora`.
- [x] The date is formatted in `America/Sao_Paulo`: `2026-12-17T02:30:00Z` prints `16/12/2026`, and a `23:59` UTC near midnight prints the local day.
- [x] Catalog keys `feed.time.now`, `feed.time.minutes`, `feed.time.hours` exist in `pt-BR.json`; the two with a number hold one `%d`.
- [x] The clock is a parameter; no `time.Now()` inside the function.
- [x] Gate check passes: quick gate command
- [x] Test count: >= 10 tests pass

**Tests**: unit
**Gate**: quick

**Commit**: `feat(web-feed): format post time relative to now`

---

### T5: Feed ViewModel ✅

**What**: Build the page ViewModel from a `Page`: post cards, empty flag, load-more link.
**Where**: `src/modules/feed/viewmodel.go`
**Depends on**: T4
**Reuses**: T3 `Page`, T4 time function, `modules/auth/viewmodel.go` (style)
**Requirement**: FEED-02, FEED-03, FEED-08, FEED-09, FEED-10, FEED-17

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: ViewModel tests fail.
- [x] Each `PostVM` holds `Initial` (first rune of the username, upper-cased; multi-byte `é` becomes `É`; empty username gives an empty string, no panic), `Username`, `Text` unchanged, `DateTime` (the original `created_at` in RFC 3339), `TimeKey`/`TimeN`/`TimeDate`, `LikeCount`.
- [x] `Empty` is true only when there are no posts and no cursor; zero posts with a cursor is not empty.
- [x] `LoadMoreHref` is `/?cursor=` plus the URL-encoded cursor, `""` when `HasMore` is false; a cursor with `+ / = & space %` round-trips through `url.ParseQuery` to the original.
- [x] ViewModel imports no `net/http`.
- [x] Gate check passes: quick gate command
- [x] Test count: >= 10 tests pass

**Tests**: unit (no HTTP)
**Gate**: quick

**Commit**: `feat(web-feed): build the feed view model`

---

### T6: Post card view ✅

**What**: templ component for one post `<article>`.
**Where**: `src/modules/feed/post.templ`
**Depends on**: T5
**Reuses**: mock markup in `ui/index.html` (`#post-template`), `tests/testutil` `RenderDoc`/`Find`
**Requirement**: FEED-02, FEED-03, FEED-04, FEED-05, FEED-25, FEED-27

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: render tests fail.
- [x] Classes and structure match the mock (`card post`, `avatar`, `post__head`, `post__author`, `post__time`, `post__text`, `like`).
- [x] Avatar and heart `svg` carry `aria-hidden="true"`.
- [x] `<time datetime="…">` holds the original timestamp and the relative text from the catalog (with `fmt.Sprintf` for the number).
- [x] The like count renders as plain text next to a visually hidden label from the catalog; there is no `<button>`, `<form>` or `aria-pressed` in the card.
- [x] `<script>` and `<b>` in username and text render escaped; a text with `\n` keeps it in the output (the CSS `white-space: pre-wrap` shows it).
- [x] New catalog keys (`feed.likes_label`) added; no Portuguese literal in the `.templ` (F1 literal test passes).
- [x] Gate check passes: quick gate command
- [x] Test count: >= 8 tests pass

**Tests**: unit (render and parse)
**Gate**: quick

**Commit**: `feat(web-feed): render the post card`

---

### T7: "Load more" control and retry alert ✅

**What**: templ component for the load-more link (with htmx attributes) and the variant that shows a failure alert above it.
**Where**: `src/modules/feed/more.templ`
**Depends on**: T6
**Reuses**: `modules/auth` alert markup (`role="alert"`)
**Requirement**: FEED-09, FEED-10, FEED-14, FEED-15, FEED-21, FEED-24, FEED-27

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: render tests fail.
- [x] With a link: one `<a href="/?cursor=…">` with class `btn btn--ghost`, `hx-get` equal to the same URL, `hx-swap="outerHTML"` and `hx-target="this"` or a wrapping element id so the control is replaced by the fragment, `hx-disabled-elt="this"`, and `hx-push-url` absent or `false`.
- [x] Without a link: renders nothing.
- [x] The failure variant renders a `role="alert"` element with catalog text and the same link; it never prints API text.
- [x] Catalog keys `feed.load_more` and `feed.error.load_more` added.
- [x] Gate check passes: quick gate command
- [x] Test count: >= 6 tests pass

**Tests**: unit (render and parse)
**Gate**: quick

**Commit**: `feat(web-feed): render the load more control`

---

### T8: htmx fragment view ✅

**What**: templ component for the htmx answer: new post cards plus the next control; the first card gets focus.
**Where**: `src/modules/feed/fragment.templ`
**Depends on**: T7
**Reuses**: T6 card, T7 control
**Requirement**: FEED-12, FEED-14, FEED-16

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: render tests fail.
- [x] Output has no `<html>`, `<head>`, `<main>` or topbar; it is the list of `<article>` elements followed by the control, in API order.
- [x] The first `<article>` has `tabindex="-1"` and `autofocus`; the others have neither.
- [x] A page with zero posts and a cursor renders only the control; zero posts and no cursor renders nothing.
- [x] The full-page card (T9) has no `autofocus`: the card component takes a focus flag that defaults to false.
- [x] Gate check passes: quick gate command
- [x] Test count: >= 5 tests pass

**Tests**: unit (render and parse)
**Gate**: quick

**Commit**: `feat(web-feed): render the load more fragment`

---

### T9: Feed page view ✅

**What**: templ page in the signed-in layout: title, logout, post list, empty state, load-more control.
**Where**: `src/modules/feed/page.templ`
**Depends on**: T8
**Reuses**: `layout.App`, `auth.LogoutAction`, `testutil.AuditStructure`
**Requirement**: FEED-01, FEED-07, FEED-08, FEED-24, FEED-26, FEED-27

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: render tests fail.
- [x] Page uses `layout.App` with `TitleKey: "feed.title"` and `Actions` set to `auth.LogoutAction()`; the topbar holds one POST form to `/logout`.
- [x] Posts sit inside one element with `aria-label` from the catalog ("Feed"), in API order; the load-more control comes after that element in document order.
- [x] The empty state renders the catalog message, no list and no control; the non-empty state renders no empty message.
- [x] Tab order is: skip link, logout button, then post content, then the load-more link (assert by walking focusable elements in document order, L-006).
- [x] `AuditStructure` passes with one `<h1>` (visually hidden is allowed) and the page `<title>` is `feed.title` plus the brand.
- [x] Catalog keys `feed.title`, `feed.list_label`, `feed.empty` added.
- [x] Gate check passes: quick gate command
- [x] Test count: >= 8 tests pass

**Tests**: unit (render and parse)
**Gate**: quick

**Commit**: `feat(web-feed): render the feed page`

---

### T10: Handler - first page and cursor page ✅

**What**: `GET /{$}` calls the Model and answers the full page (no `HX-Request`).
**Where**: `src/modules/feed/handler.go`
**Depends on**: T9
**Reuses**: `modules/auth/handler.go` (shape), `session.TokenFrom`, `apiclient.WithClientIP`, `httpx.Render`
**Requirement**: FEED-01, FEED-06, FEED-07, FEED-08, FEED-11, FEED-13, FEED-22

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: handler tests fail.
- [x] `Routes()` returns `"GET /{$}"`; `NewHandler(model, session)` mirrors the auth handler.
- [x] Success: `200`, `Content-Type: text/html`, `Cache-Control: no-store`, full page in order, the fake API saw one `GET /feed` with `Authorization: Bearer <token>` and no `cursor`.
- [x] `?cursor=abc` calls the API with `cursor=abc`; `?cursor=` (empty) and no query call it with no `cursor`; `?cursor=a+b%2Fc%3D%26x` reaches the API decoded once.
- [x] A cursor request without `HX-Request` answers the full page of that page only.
- [x] The browser's TCP peer IP reaches the API as `X-Forwarded-For`; a browser-sent `X-Forwarded-For` is not forwarded.
- [x] Empty feed answers `200` with the empty-state message and no control.
- [x] The handler never reads `GET /` for any other path: `GET /x` still answers the 404 page (router test).
- [x] Gate check passes: full gate command
- [x] Test count: >= 9 tests pass

**Tests**: integration (`httptest`, fake API, real mux with `session.Protect` stub that injects a token)
**Gate**: full

**Commit**: `feat(web-feed): serve the feed page`

---

### T11: Handler - htmx fragment ✅

**What**: A cursor request with `HX-Request: true` answers the fragment, not the page.
**Where**: `src/modules/feed/handler.go` (modify)
**Depends on**: T10
**Reuses**: T8 fragment
**Requirement**: FEED-12, FEED-14

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: fragment handler tests fail.
- [x] `HX-Request: true` with `?cursor=c` answers `200`, `Cache-Control: no-store`, body is the fragment (no `<html>`, no topbar), first `<article>` focused, next control present when the API returned a cursor and absent when it returned `null`.
- [x] `HX-Request: true` without a cursor answers the full page (the first page is never a fragment).
- [x] `HX-Request: false` and any other header value answer the full page (exact-match negatives, L-012).
- [x] Gate check passes: full gate command
- [x] Test count: >= 6 tests pass

**Tests**: integration
**Gate**: full

**Commit**: `feat(web-feed): answer load more with a fragment`

---

### T12: Handler - session and cursor failures ✅

**What**: Handle API `401` and `400 invalid_cursor` for both plain and htmx requests.
**Where**: `src/modules/feed/handler.go` (modify)
**Depends on**: T11
**Reuses**: `session.Manager.Unauthorized`, `session.Redirect`
**Requirement**: FEED-18, FEED-19

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: failure tests fail.
- [x] API `401`: plain request → `303` to `/login` and `Set-Cookie` expiring `session`; htmx request → `200` with `HX-Redirect: /login` and the same expired cookie.
- [x] API `400` with code `invalid_cursor`: plain → `303` to `/`; htmx → `200` with `HX-Redirect: /`; the cookie is kept.
- [x] API `400` with code `bad_request` and `400` with a body that is not the error shape do NOT redirect (they fall to T13; assert here that no redirect headers appear).
- [x] Gate check passes: full gate command
- [x] Test count: >= 6 tests pass

**Tests**: integration
**Gate**: full

**Commit**: `feat(web-feed): redirect on expired session and bad cursor`

---

### T13: Handler - unavailable and other API failures ✅

**What**: Any other failure answers the 503 page, or an inline retry alert for htmx.
**Where**: `src/modules/feed/handler.go` (modify)
**Depends on**: T12
**Reuses**: `errorpage.Write`, T7 alert variant
**Requirement**: FEED-20, FEED-21

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: failure tests fail.
- [x] Plain request, each of: API unreachable, API slow past the client timeout, API `500`, API `429`, API `400 bad_request`, `200` with a body that is not JSON → `503` with the Portuguese 503 page body in the base layout (assert title and message, L-002), no API `message` text leaked.
- [x] htmx request with the same failures → `200` with the alert (`role="alert"`) and the same load-more link; no `<article>` in the answer and no layout.
- [x] The failure is logged without the token.
- [x] Gate check passes: full gate command
- [x] Test count: >= 8 tests pass

**Tests**: integration
**Gate**: full

**Commit**: `feat(web-feed): show a retry alert when the API fails`

---

### T14: Wire the feed into the app ✅

**What**: Build the feed client with `apiclient.DefaultTimeout`, register the route behind `session.Protect`, and prove the whole journey through the real router.
**Where**: `src/app/app.go` (modify)
**Depends on**: T13
**Reuses**: `NewAuthClient` (pattern), `tests/app/auth_wiring_test.go` (harness)
**Requirement**: FEED-22, FEED-23, FEED-06, FEED-13, FEED-28

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: wiring tests fail (`GET /` still answers 404).
- [x] `NewFeedClient(cfg)` builds the client with `apiclient.DefaultTimeout`, and `Run` builds the feed client only through it (L-005, L-008); a test with a fake API slower than 5 s through `Run` gets the 503 page.
- [x] `GET /` without a cookie → `303` to `/login`; with `HX-Request: true` → `200` + `HX-Redirect: /login`; the fake API gets no call (FEED-23).
- [x] With a cookie, `GET /` reaches the handler and the API sees the cookie token as Bearer.
- [x] Journey: fake API holds 45 posts in three pages (20, 20, 5); loading page 1, then following `hx-get` twice with `HX-Request: true`, yields 45 distinct posts in order and a last page without a control; following plain links yields the same 45 (success criteria 1 and 2).
- [x] Back after logout: the feed response is `no-store`.
- [x] `GET /nope` still answers the 404 page; `GET /static/htmx.min.js` answers `200` through the real router.
- [x] Gate check passes: build gate command (`make check`)
- [x] Test count: >= 8 tests pass

**Tests**: integration
**Gate**: build

**Commit**: `feat(web-feed): wire the feed route behind the session guard`

---

## Phase Execution Map

```
Phase 1 → Phase 2 → Phase 3 → Phase 4

Phase 1:  T1 ------→ T2
Phase 2:  T3 ------→ T4 ------→ T5
Phase 3:  T6 ------→ T7 ------→ T8 ------→ T9
Phase 4:  T10 -----→ T11 -----→ T12 -----→ T13 -----→ T14
```

Execution is strictly sequential. 14 tasks is more than one batch (~7 tasks, whole phases): batch A = Phases 1+2 (5 tasks), batch B = Phase 3 (4 tasks), batch C = Phase 4 (5 tasks). Execute offers sub-agents before starting; inline is also valid.

## Diagram-Definition Cross-Check

| Task | Depends On (task body) | Diagram Shows | Status |
|------|------------------------|---------------|--------|
| T1 | None | none | ✅ Match |
| T2 | T1 | T1 → T2 | ✅ Match |
| T3 | T2 (earlier phase) | none in phase | ✅ Match |
| T4 | T3 | T3 → T4 | ✅ Match |
| T5 | T4 | T4 → T5 | ✅ Match |
| T6 | T5 (earlier phase) | none in phase | ✅ Match |
| T7 | T6 | T6 → T7 | ✅ Match |
| T8 | T7 | T7 → T8 | ✅ Match |
| T9 | T8 | T8 → T9 | ✅ Match |
| T10 | T9 (earlier phase) | none in phase | ✅ Match |
| T11 | T10 | T10 → T11 | ✅ Match |
| T12 | T11 | T11 → T12 | ✅ Match |
| T13 | T12 | T12 → T13 | ✅ Match |
| T14 | T13 | T13 → T14 | ✅ Match |

## Test Co-location Validation

| Task | Code Layer Created/Modified | Matrix Requires | Task Says | Status |
|------|-----------------------------|-----------------|-----------|--------|
| T1: Vendor htmx | `static/` asset | served-and-checked (unit) | unit | ✅ OK |
| T2: Layout script | `shared/layout` templ | unit | unit | ✅ OK |
| T3: Model | `modules/feed` Model | unit | unit | ✅ OK |
| T4: Relative time | `modules/feed` logic | unit | unit | ✅ OK |
| T5: ViewModel | `modules/feed` ViewModel | unit | unit | ✅ OK |
| T6: Post card | `modules/feed` view | unit | unit | ✅ OK |
| T7: Load more | `modules/feed` view | unit | unit | ✅ OK |
| T8: Fragment | `modules/feed` view | unit | unit | ✅ OK |
| T9: Page | `modules/feed` view | unit | unit | ✅ OK |
| T10: Handler page | `modules/feed` handler | integration | integration | ✅ OK |
| T11: Handler fragment | `modules/feed` handler | integration | integration | ✅ OK |
| T12: Handler redirects | `modules/feed` handler | integration | integration | ✅ OK |
| T13: Handler failures | `modules/feed` handler | integration | integration | ✅ OK |
| T14: Wiring | `app` wiring | integration | integration | ✅ OK |

## Requirement Coverage

| Requirement | Tasks |
|-------------|-------|
| FEED-01 | T3, T9, T10 |
| FEED-02 | T5, T6 |
| FEED-03 | T5, T6 |
| FEED-04 | T4, T6 |
| FEED-05 | T6 |
| FEED-06 | T10, T14 |
| FEED-07 | T9, T10 |
| FEED-08 | T5, T9, T10 |
| FEED-09 | T5, T7 |
| FEED-10 | T5, T7 |
| FEED-11 | T3, T10 |
| FEED-12 | T8, T11 |
| FEED-13 | T10, T14 |
| FEED-14 | T7, T8, T11 |
| FEED-15 | T7 |
| FEED-16 | T8 |
| FEED-17 | T3, T5 |
| FEED-18 | T12 |
| FEED-19 | T12 |
| FEED-20 | T13 |
| FEED-21 | T7, T13 |
| FEED-22 | T3, T10, T14 |
| FEED-23 | T14 |
| FEED-24 | T7, T9 |
| FEED-25 | T6 |
| FEED-26 | T9 |
| FEED-27 | T4, T6, T7, T9 |
| FEED-28 | T1, T2, T14 |

**Coverage:** 28 total, 28 mapped to tasks, 0 unmapped.

# Web Posts Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

Project rules that apply on top: see the test fail first, tests live in `front-end/tests/` (never beside production code), Conventional Commits, one commit per task, never push without an explicit request.

Lessons applied (confirmed L-006, plus candidates from earlier features used as guidance): assert error page bodies and not only status (L-002); test every trigger of a rule (L-003); test exact boundary values (L-004); pin a spec budget in the production path that uses it (L-005, L-008); test every listed edge case (L-009); state and test the outcome for every value of a query parameter and header (L-010); exact-match rules get near-miss negatives (L-012); keyboard and order criteria as checkable outcomes (L-006).

---

**Design**: skipped (user decision: no architectural choice left; the work extends `modules/feed`). Decisions live in `spec.md` (Assumptions table).
**Spec**: `front-end/.specs/features/web-posts/spec.md`
**Status**: Implemented and verified (T1 to T12, see validation.md)

All commands run from `front-end/`. Execute on branch `feat/web-posts` (cut from `main`, which already holds F1 to F3).

Module layout: no new module. The composer, the create call and the handler live in `src/modules/feed/`, because the feed page renders the composer and the create answer renders a feed post card, and two packages would import each other. Tests go in `tests/modules/feed/` and `tests/app/`.

Notes every task shares:

- The new route is `POST /posts`, registered next to `GET /{$}` and wrapped by `sessions.Protect`.
- `HX-Request` counts as htmx only when its value is exactly `true` (the rule `isLoadMore` already uses).
- Catalog text has no format arguments (`i18n.T(ctx, key)` only); Portuguese literals never appear in `.templ` or `.go` sources.
- `#feed` must always exist on the feed page, because a new post is inserted into it with `afterbegin`; T7 changes the empty feed page to match, and the F3 tests that assumed no section on an empty feed are updated, never weakened.

---

## Test Coverage Matrix

> Generated from codebase, project guidelines, and spec - confirm before Execute. Guidelines found: root `CLAUDE.md` (tests apart from production code, see red first); the F1 to F3 `tests/` tree as the style sample (`tests/testutil/` has `FakeAPI`, `RenderDoc`, `Find*`, `AuditStructure`); no coverage thresholds or CI config exist - strong defaults applied.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
|------------|--------------------|----------------------|------------------|-------------|
| `modules/feed` create Model, `ValidatePost`, `ComposerVM` | unit (validator and ViewModel without HTTP; Model against `httptest`) | All branches; 1:1 to spec ACs; exact boundaries 0, 1, 280, 281; multi-byte runes; every API error status | `tests/modules/feed/*_test.go` | `go tool templ generate && go test ./tests/modules/feed/...` |
| `modules/feed` views (templ) | unit (render to HTML, parse, assert) | Every AC about markup, ARIA, htmx attributes, escaping, out-of-band swaps | `tests/modules/feed/*_test.go` | `go tool templ generate && go test ./tests/modules/feed/...` |
| `modules/feed` handler, `app` wiring | integration (`httptest`, real mux, middleware and fake API) | `POST /posts`: happy + every edge case + every error path, with and without `HX-Request`; assert status, headers, body | `tests/modules/feed/*_test.go`, `tests/app/*_test.go` | `go tool templ generate && go test ./tests/modules/... ./tests/app/...` |
| Catalog `pt-BR.json` | none | - (build gate only) | - | build gate |

## Gate Check Commands

> Generated from codebase - confirm before Execute. No linter config exists; `go vet` and `gofmt` are the lint step (see `make check`).

| Gate Level | When to Use | Command |
|------------|-------------|---------|
| Quick | After tasks with unit tests only | `go tool templ generate && go test ./tests/shared/... ./tests/modules/feed/...` |
| Full | After tasks with integration tests | `go tool templ generate && go test ./...` |
| Build | After phase completion or catalog-only tasks | `make check` (templ generate, gofmt, go vet, go build, go test ./..., `ui/` untouched) |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Model, validation and ViewModel

```
T1 → T2 → T3 → T4
```

### Phase 2: Views

```
T4 → T5 → T6 → T7 → T8
```

### Phase 3: Handler and wiring

```
T8 → T9 → T10 → T11 → T12
```

---

## Task Breakdown

### T1: Add `Model.CreatePost`

**What**: Call `POST /posts` with `{"text": <text>}` and the Bearer token; return the created post as a `Post`.
**Where**: `src/modules/feed/model_create.go`
**Depends on**: None
**Reuses**: `model.go` (`Model`, `Post`, `client.Do`)
**Requirement**: POST-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the model test fails because `CreatePost` does not exist.
- [x] The fake API receives method `POST`, path `/posts`, header `Authorization: Bearer <token>`, `Content-Type: application/json` and the exact body `{"text":"<text>"}`.
- [x] A `201` body maps to a `Post` with id, text, username, `created_at`, `like_count` 0 and `liked_by_me` false.
- [x] A `422`, a `401` and a `500` come back as the `*apiclient.APIError` the client built, unchanged; a hanging server ends with a timeout error.
- [x] Quick gate passes
- [x] Test count: 4 new tests pass (7 runs with subtests) (no silent deletions)

**Tests**: unit (Model against `httptest`)
**Gate**: quick

**Commit**: `feat(web-posts): add model call to create a post`

---

### T2: Add `ValidatePost`

**What**: Trim the text and check the 1 to 280 code point rule; return the trimmed text and the catalog error key, or none.
**Where**: `src/modules/feed/validate.go`
**Depends on**: T1
**Reuses**: `modules/auth` `ValidateRegister` (shape of the validators)
**Requirement**: POST-08, POST-09, POST-10

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the validator test fails because `ValidatePost` does not exist.
- [x] Empty text and whitespace-only text (spaces, tabs, newlines) return `post.error.empty`.
- [x] Boundaries: 1 code point passes, 280 pass, 281 return `post.error.too_long`; a 280-rune text made of emoji and accented letters passes (runes, not bytes).
- [x] A text with surrounding whitespace returns the trimmed text; inner line breaks and tabs stay untouched.
- [x] Near-miss: 280 code points plus trailing spaces passes (the count is after the trim).
- [x] Quick gate passes
- [x] Test count: 6 new tests pass (no silent deletions)

**Tests**: unit
**Gate**: quick

**Commit**: `feat(web-posts): validate post text length before sending`

---

### T3: Add the post catalog keys

**What**: Add the Portuguese text of the composer to the catalog: label, placeholder, button, counter label, the two field errors and the generic alert.
**Where**: `src/shared/i18n/pt-BR.json`
**Depends on**: T2
**Reuses**: existing `feed.*` and `auth.alert.*` keys
**Requirement**: POST-01, POST-08, POST-09, POST-16

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Keys exist: `post.label`, `post.placeholder`, `post.submit`, `post.counter_label`, `post.error.empty`, `post.error.too_long`, `post.alert.failed`.
- [x] Text matches the mock labels (`Novo post`, `O que está acontecendo?`, `Publicar`).
- [x] The F1 literal-text test and the catalog tests still pass.
- [x] Build gate passes: `make check`

**Tests**: none (catalog: build gate only)
**Gate**: build

**Commit**: `feat(web-posts): add composer text to the catalog`

---

### T4: Add `ComposerVM`

**What**: Build the composer ViewModel: typed text, field error key, alert key and the remaining count (`280` minus the code points typed).
**Where**: `src/modules/feed/composer_vm.go`
**Depends on**: T3
**Reuses**: `viewmodel.go` (`ViewModel`, `initialOf`)
**Requirement**: POST-04, POST-14

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the ViewModel test fails because `NewComposerVM` does not exist.
- [x] Empty input gives `Remaining` 280, no error, no alert.
- [x] Typed `héllo 👍` gives `Remaining` 280 minus its rune count; 281 runes give `Remaining` -1.
- [x] The typed text is kept verbatim (no trim, no escape: escaping is the view's job).
- [x] Quick gate passes
- [x] Test count: 4 new tests pass (no silent deletions)

**Tests**: unit (ViewModel without HTTP)
**Gate**: quick

**Commit**: `feat(web-posts): add composer view model`

---

### T5: Render the composer

**What**: Create the composer templ from the mock: form `id="composer"`, labelled `textarea name="text"`, error element, alert, counter and "Publicar" button, with the htmx and plain-form attributes.
**Where**: `src/modules/feed/composer.templ`
**Depends on**: T4
**Reuses**: `post.templ` and `more.templ` (catalog text, `hx-*` style), `front-end/ui/index.html` (markup and classes)
**Requirement**: POST-01, POST-06, POST-14

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the view test fails because `Composer` does not exist.
- [x] The form has `id="composer"`, `method="post"`, `action="/posts"`, `hx-post="/posts"`, `hx-target="#feed"`, `hx-swap="afterbegin"` and `hx-disabled-elt` pointing at the submit button; markup and classes match the mock.
- [x] The `textarea` has a visible-to-screen-reader `<label for>` and `aria-describedby` listing the counter and, when an error exists, the error element.
- [x] With an error key, the `data-error-for="text"` element holds the catalog text and the textarea has `aria-invalid="true"`; with an alert key, a `role="alert"` element holds the catalog text.
- [x] Typed text `<script>alert(1)</script>` is escaped inside the textarea; the counter shows `Remaining`.
- [x] The submit button is enabled (no `disabled` attribute) and no `<script>` or inline handler exists.
- [x] Quick gate passes
- [x] Test count: 6 new tests pass (no silent deletions)

**Tests**: unit (render, parse, assert)
**Gate**: quick

**Commit**: `feat(web-posts): render the post composer`

---

### T6: Carry the composer in the feed `ViewModel`

**What**: Add a `Composer` field to `ViewModel` and set it to an empty composer in `NewViewModel`, so every feed page has one.
**Where**: `src/modules/feed/viewmodel.go` (modify)
**Depends on**: T5
**Reuses**: `composer_vm.go`
**Requirement**: POST-01

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: a ViewModel test asserting `vm.Composer.Remaining == 280` fails.
- [x] `NewViewModel` for a page with posts, an empty page and a page with `HasMore` all carry an empty composer.
- [x] Existing ViewModel tests still pass.
- [x] Quick gate passes
- [x] Test count: 2 new tests pass, existing ViewModel tests unchanged (no silent deletions)

**Tests**: unit
**Gate**: quick

**Commit**: `refactor(web-posts): give the feed view model a composer`

---

### T7: Show the composer on the feed page

**What**: Render the composer above the feed, make `#feed` always exist (the new post lands in it) and move the empty message inside it as `#feed-empty`.
**Where**: `src/modules/feed/page.templ` (modify)
**Depends on**: T6
**Reuses**: `composer.templ`, `FeedPage`
**Requirement**: POST-01, POST-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: page view tests for the composer and for `#feed` on an empty feed fail.
- [x] `GET /` markup has the composer before `<section id="feed">` in tab order: skip link, logo, logout, textarea, button, then the first post link or control.
- [x] An empty feed renders `<section id="feed">` holding `<p id="feed-empty">` with the `feed.empty` text and no load-more control.
- [x] A non-empty feed renders the cards inside `#feed` and no `#feed-empty`.
- [x] Existing page, fragment and handler tests are updated for the new always-present `#feed`, with no assertion weakened.
- [x] Quick gate passes
- [x] Test count: existing page tests updated + 4 new pass (4 new: empty inside #feed, non-empty cards inside #feed, zero posts with cursor, composer before #feed)

**Tests**: unit (render, parse, assert)
**Gate**: quick

**Commit**: `feat(web-posts): show the composer above the feed`

---

### T8: Render the published-post fragment

**What**: Create the htmx answer to a successful publish: the new post card, plus out-of-band swaps that reset the composer and delete `#feed-empty`.
**Where**: `src/modules/feed/created.templ`
**Depends on**: T7
**Reuses**: `post.templ` `PostCard`, `composer.templ`
**Requirement**: POST-03, POST-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the fragment test fails because `CreatedFragment` does not exist.
- [x] The first element is an `<article>` with avatar initial, username, `agora`, the escaped text and like count `0`; there is no document shell.
- [x] An element `#composer` with `hx-swap-oob="outerHTML"` follows, empty, with counter `280` and no error.
- [x] An element `#feed-empty` with `hx-swap-oob="delete"` follows.
- [x] A text with `<script>` and line breaks is escaped and keeps its breaks in the card.
- [x] Quick gate passes
- [x] Test count: 4 new tests pass (no silent deletions)

**Tests**: unit (render, parse, assert)
**Gate**: quick

**Commit**: `feat(web-posts): render the published post fragment`

---

### T9: Handle `POST /posts` on success

**What**: Add the route and the happy path: read the form under the 64 KiB cap, validate, call the Model, answer the fragment for htmx or `303` to `/`, with `no-store`.
**Where**: `src/modules/feed/handler_create.go`
**Depends on**: T8
**Reuses**: `modules/auth/handler.go` (`readForm`, `maxFormBytes`), `handler.go` (`Routes`, API client IP)
**Requirement**: POST-02, POST-03, POST-05, POST-07, POST-19

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the handler test fails because the route does not exist.
- [x] Valid text with `HX-Request: true` answers `200` with the fragment of T8; the fake API got the trimmed text and the Bearer token.
- [x] Valid text without the header answers `303` with `Location: /`.
- [x] `HX-Request: false` or any value other than `true` is treated as no htmx (`303`).
- [x] Both answers carry `Cache-Control: no-store`.
- [x] A body above 64 KiB answers the `413` page and the fake API sees no call; a body of exactly 64 KiB is read.
- [x] Quick gate passes
- [x] Test count: 6 new tests pass (12 runs with subtests) (no silent deletions)

**Tests**: integration (`httptest`, fake API)
**Gate**: full

**Commit**: `feat(web-posts): publish a post and answer with the new card`

---

### T10: Answer invalid text

**What**: Handle validation failures: htmx gets the composer as a `200` fragment with retarget headers; plain forms get the `422` full page with the first feed page.
**Where**: `src/modules/feed/handler_create.go` (modify)
**Depends on**: T9
**Reuses**: `handler.go` feed rendering, `composer.templ`
**Requirement**: POST-08, POST-09, POST-10, POST-11, POST-12, POST-13, POST-14

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: handler tests for empty text fail (the handler still calls the API).
- [x] Empty, whitespace-only and 281-code-point text make no API call to `POST /posts`.
- [x] With `HX-Request: true`: `200`, headers `HX-Retarget: #composer` and `HX-Reswap: outerHTML`, the composer with the catalog error and the typed text; `post.error.empty` and `post.error.too_long` each asserted by body.
- [x] Without the header: `422`, the full feed page (the fake API got `GET /feed`) with the composer showing the error and the typed text.
- [x] If the `GET /feed` of that page fails, the answer is the `503` page.
- [x] A request with `Content-Type: application/json` or with no `text` field is treated as empty text (POST-08 outcome).
- [x] Exactly 280 code points (emoji) reaches the API (POST-10).
- [x] Quick gate passes
- [x] Test count: 8 new tests pass (no silent deletions)

**Tests**: integration
**Gate**: full

**Commit**: `feat(web-posts): show validation errors next to the field`

---

### T11: Answer API failures

**What**: Handle failures of the create call: `401` clears the session, anything else becomes the generic alert for htmx or the `503` page for plain forms, never showing the API message.
**Where**: `src/modules/feed/handler_create.go` (modify)
**Depends on**: T10
**Reuses**: `handler.go` `fail`, `session.Manager.Unauthorized`, `errorpage.Write`
**Requirement**: POST-15, POST-16, POST-17, POST-18

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: handler tests for `401` and `500` fail.
- [x] `401`: the `session` cookie is cleared and the answer is `303` to `/login`; with htmx it is `200` with `HX-Redirect: /login`.
- [x] `422`, `500`, `429`, `400` and a hanging API with htmx: `200`, retarget headers, the composer with the typed text and the `post.alert.failed` text.
- [x] The same failures without htmx: the `503` page of FND-24, asserted by body.
- [x] A `422` whose message is `text must not be blank` never shows that message in the body.
- [x] The failure is logged with `slog` and carries no token or text.
- [x] Quick gate passes
- [x] Test count: 5 new tests pass (21 runs with subtests) (no silent deletions)

**Tests**: integration
**Gate**: full

**Commit**: `feat(web-posts): handle API failures when publishing`

---

### T12: Wire `POST /posts` behind the session guard

**What**: Register the new route in the app wiring behind `sessions.Protect`, and test the real mux end to end.
**Where**: `src/app/app.go` (modify)
**Depends on**: T11
**Reuses**: `feed_wiring_test.go` (wiring test style)
**Requirement**: POST-20, POST-01, POST-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: not applicable. The route and `sessions.Protect` wiring already existed from T9 (`Routes()` + `Run`), so the new tests passed at once; removing `Protect` made two of them fail (checked, then restored).
- [x] Without a cookie, or with an empty one, `POST /posts` answers `303` to `/login` and the fake API sees no call.
- [x] With a cookie, a valid post reaches the fake API and answers as T9 says; `GET /` carries the composer.
- [x] Unknown paths still answer the 404 page; `GET /{$}` still answers the feed.
- [x] Full gate passes
- [x] Build gate passes: `make check`
- [x] Test count: existing wiring tests + 3 new tests (4 runs with subtests) pass

**Tests**: integration (real mux, middleware, fake API)
**Gate**: build

**Commit**: `feat(web-posts): wire the post route behind the session guard`

---

## Phase Execution Map

```
Phase 1 → Phase 2 → Phase 3

Phase 1:  T1 ------→ T2 ------→ T3 ------→ T4
Phase 2:  T5 ------→ T6 ------→ T7 ------→ T8
Phase 3:  T9 ------→ T10 -----→ T11 -----→ T12
```

Execution is strictly sequential. The feature has 12 tasks, which packs into two batches (Phase 1 and 2 = 8 tasks, Phase 3 = 4) or three (one per phase); the sub-agent offer is made before Execute.

---

## Task Granularity Check

| Task | Scope | Status |
|------|-------|--------|
| T1: `CreatePost` | 1 function, 1 file | ✅ Granular |
| T2: `ValidatePost` | 1 function, 1 file | ✅ Granular |
| T3: Catalog keys | 1 file, data only | ✅ Granular |
| T4: `ComposerVM` | 1 type + constructor | ✅ Granular |
| T5: Composer templ | 1 component | ✅ Granular |
| T6: `Composer` field in `ViewModel` | 1 field, 1 line of wiring | ✅ Granular |
| T7: Feed page change | 1 component modified | ✅ Granular |
| T8: Created fragment | 1 component | ✅ Granular |
| T9: Handler happy path | 1 endpoint | ✅ Granular |
| T10: Handler validation failures | 1 branch of the endpoint | ✅ Granular |
| T11: Handler API failures | 1 branch of the endpoint | ✅ Granular |
| T12: Wiring | 1 registration | ✅ Granular |

## Diagram-Definition Cross-Check

| Task | Depends On (task body) | Diagram Shows | Status |
|------|------------------------|---------------|--------|
| T1 | None | none | ✅ Match |
| T2 | T1 | T1 → T2 | ✅ Match |
| T3 | T2 | T2 → T3 | ✅ Match |
| T4 | T3 | T3 → T4 | ✅ Match |
| T5 | T4 | T4 → T5 (T4 repeated at the head of the phase) | ✅ Match |
| T6 | T5 | T5 → T6 | ✅ Match |
| T7 | T6 | T6 → T7 | ✅ Match |
| T8 | T7 | T7 → T8 | ✅ Match |
| T9 | T8 | T8 → T9 (T8 repeated at the head of the phase) | ✅ Match |
| T10 | T9 | T9 → T10 | ✅ Match |
| T11 | T10 | T10 → T11 | ✅ Match |
| T12 | T11 | T11 → T12 | ✅ Match |

## Test Co-location Validation

| Task | Code Layer Created/Modified | Matrix Requires | Task Says | Status |
|------|-----------------------------|-----------------|-----------|--------|
| T1 | create Model | unit | unit | ✅ OK |
| T2 | `ValidatePost` | unit | unit | ✅ OK |
| T3 | catalog | none | none (build gate) | ✅ OK |
| T4 | `ComposerVM` | unit | unit | ✅ OK |
| T5 | view | unit | unit | ✅ OK |
| T6 | ViewModel | unit | unit | ✅ OK |
| T7 | view | unit | unit | ✅ OK |
| T8 | view | unit | unit | ✅ OK |
| T9 | handler | integration | integration | ✅ OK |
| T10 | handler | integration | integration | ✅ OK |
| T11 | handler | integration | integration | ✅ OK |
| T12 | app wiring | integration | integration | ✅ OK |

## Requirement Coverage

| Requirement | Tasks |
|-------------|-------|
| POST-01 | T3, T5, T6, T7, T12 |
| POST-02 | T1, T9 |
| POST-03 | T8, T9 |
| POST-04 | T4, T7, T8 |
| POST-05 | T9 |
| POST-06 | T5 |
| POST-07 | T9, T12 |
| POST-08 | T2, T3, T10 |
| POST-09 | T2, T3, T10 |
| POST-10 | T2, T10 |
| POST-11 | T10 |
| POST-12 | T10 |
| POST-13 | T10 |
| POST-14 | T4, T5, T10 |
| POST-15 | T11 |
| POST-16 | T3, T11 |
| POST-17 | T11 |
| POST-18 | T11 |
| POST-19 | T9 |
| POST-20 | T12 |

**Coverage:** 20 total, 20 mapped to tasks, 0 unmapped.

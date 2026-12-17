# Web Likes Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

Project rules that apply on top: see the test fail first, tests live in `front-end/tests/` (never beside production code), Conventional Commits, one commit per task, never push without an explicit request.

Lessons applied (confirmed L-006, plus candidates from earlier features used as guidance): assert error page bodies and not only status (L-002); test every trigger of a rule (L-003); test exact boundary values, here the count floor at 0 and the 8-4-4-4-12 id shape (L-004); pin spec budgets in the production path (L-005, L-008); test every listed edge case (L-009); state and test the outcome for every value of a header (L-010); exact-match rules get near-miss negatives, here ids that almost look like UUIDs (L-012); keyboard and order criteria as checkable outcomes (L-006).

---

**Design**: `front-end/.specs/features/web-likes/design.md`
**Spec**: `front-end/.specs/features/web-likes/spec.md`
**Status**: T1-T10 done; T11 in progress (bug found in the browser check)

All commands run from `front-end/`. Execute on branch `feat/web-likes` (cut from `feat/web-posts`, which holds F4; `main` does not have F4 yet).

Notes every task shares:

- New module `src/modules/likes/`; tests in `tests/modules/likes/`, `tests/modules/feed/`, `tests/app/`, `tests/static/`.
- The two new routes are `POST /posts/{id}/like` and `POST /posts/{id}/unlike`, wrapped by `sessions.Protect` in `src/app/app.go`.
- `HX-Request` counts as htmx only when its value is exactly `true` (the rule `feed` already uses).
- Catalog text has no format arguments; Portuguese literals never appear in `.templ`, `.go` or `.js` sources. The script reads texts from `data-` attributes the server renders.
- The API `LikeState` body is never read (user decision: no reload). The Model passes `out == nil`.
- `likes` never imports `feed`; `feed` imports `likes`.
- `likes.js` is a plain script with a `module.exports` guard so `node --test` can load it. No `package.json`, no bundler, no DOM library.
- The browser click path is checked by hand at the end only if the user authorizes a browser run.

---

## Test Coverage Matrix

> Generated from codebase, project guidelines, and spec - confirm before Execute. Guidelines found: root `CLAUDE.md` (tests apart from production code, see red first); the F1 to F4 `tests/` tree as the style sample (`tests/testutil/` has `FakeAPI`, `RenderDoc`, `Find*`, `AuditStructure`); no coverage thresholds or CI config exist - strong defaults applied. `node --test` is new for this feature and is not wired anywhere yet (T10).

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
|------------|--------------------|----------------------|------------------|-------------|
| `modules/likes` Model, `ValidID`, `ButtonVM` | unit (ViewModel and validator without HTTP; Model against `httptest`) | All branches; 1:1 to spec ACs; id near-misses; every API error status | `tests/modules/likes/*_test.go` | `go tool templ generate && go test ./tests/modules/likes/...` |
| `modules/likes` view, `modules/feed` card changes (templ) | unit (render to HTML, parse, assert) | Every AC about markup, ARIA, htmx attributes, `data-` contract, ids, escaping | `tests/modules/likes/*_test.go`, `tests/modules/feed/*_test.go` | `go tool templ generate && go test ./tests/modules/...` |
| `modules/likes` handler, `app` wiring | integration (`httptest`, real mux, middleware and fake API) | Both routes: happy + every error path + no-session + bad id, with and without `HX-Request`; assert status, headers, body | `tests/modules/likes/*_test.go`, `tests/app/*_test.go` | `go tool templ generate && go test ./tests/modules/... ./tests/app/...` |
| `static/likes.js` | unit (`node --test`, fake elements) | Flip, count floor, restore, alert text and clearing, snapshot per request, event wiring through `init` | `tests/static/*.test.js` | `node --test tests/static/` |
| Layout script tag, catalog `pt-BR.json`, `Makefile` | none for the catalog and Makefile; unit for the layout tag | The tag test asserts the script is deferred, same origin, after htmx | `tests/shared/layout/*_test.go` | build gate |

## Gate Check Commands

> Generated from codebase - confirm before Execute. No linter config exists; `go vet` and `gofmt` are the lint step (see `make check`).

| Gate Level | When to Use | Command |
|------------|-------------|---------|
| Quick | After tasks with unit tests only | `go tool templ generate && go test ./tests/shared/... ./tests/modules/likes/... ./tests/modules/feed/...` |
| Full | After tasks with integration tests | `go tool templ generate && go test ./...` |
| Script | After tasks that change `static/likes.js` | `node --test tests/static/` |
| Build | After phase completion or catalog-only tasks | `make check` (templ generate, gofmt, go vet, go build, go test ./..., `ui/` untouched; plus `node --test` once T10 lands) |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Model, ViewModel, view and feed card

```
T1 → T2 → T3 → T4
```

### Phase 2: Handler and wiring

```
T4 → T5 → T6 → T7
```

### Phase 3: Browser script and gates

```
T7 → T8 → T9 → T10
```

### Phase 4: Fix found in the browser check

```
T10 → T11
```

---

## Task Breakdown

### T1: Add `Model.Like` and `Model.Unlike`

**What**: Call `PUT /posts/{id}/like` and `DELETE /posts/{id}/like` with the Bearer token; return nil on `2xx`, the API error otherwise. The response body is not decoded.
**Where**: `src/modules/likes/model.go`
**Depends on**: None
**Reuses**: `modules/feed/model.go` (shape of `Model`, `client.Do`)
**Requirement**: LIKE-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the model test fails because the package does not exist.
- [x] The fake API receives method `PUT` for `Like` and `DELETE` for `Unlike`, path `/posts/<id>/like`, header `Authorization: Bearer <token>`, and no request body.
- [x] A `200` returns nil even when the body is empty or not JSON.
- [x] `401`, `404`, `429` and `500` come back as the `*apiclient.APIError` the client built, with the status intact; a hanging server ends with a timeout error.
- [x] Quick gate passes
- [x] Test count: at least 4 new tests pass (no silent deletions)

**Tests**: unit (Model against `httptest`)
**Gate**: quick

**Commit**: `feat(web-likes): add model calls to like and unlike a post`

---

### T2: Add `ValidID` and `ButtonVM`

**What**: Check the UUID shape of a post id and build the display-ready button state from post id, liked flag and count.
**Where**: `src/modules/likes/viewmodel.go`
**Depends on**: T1
**Reuses**: `modules/feed/viewmodel.go` (ViewModel style)
**Requirement**: LIKE-02, LIKE-03, LIKE-23

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the ViewModel test fails because `ValidID` and `NewButtonVM` do not exist.
- [x] `ValidID` accepts a lower-case and an upper-case 8-4-4-4-12 hex id; rejects empty, 35 and 37 characters, a non-hex digit, missing dashes, a dash in the wrong place, a trailing newline and surrounding spaces (near-misses).
- [x] `NewButtonVM(id, false, n)` gives `ActionPath` `/posts/<id>/like` and `LabelKey` `like.add`; `NewButtonVM(id, true, n)` gives `/posts/<id>/unlike` and `like.remove`; `Count` and `Liked` are copied through.
- [x] Quick gate passes
- [x] Test count: at least 5 new tests pass (no silent deletions)

**Tests**: unit
**Gate**: quick

**Commit**: `feat(web-likes): add post id check and like button view model`

---

### T3: Add the `Button` view and its catalog keys

**What**: Render the like form of the design's markup contract from a `ButtonVM`, and add `like.add`, `like.remove` and `like.alert.failed` to the catalog.
**Where**: `src/modules/likes/button.templ`
**Depends on**: T2
**Reuses**: the SVG and classes of `postCard` in `modules/feed/post.templ`; `i18n.T`; `pt-BR.json` (three keys added in this task)
**Requirement**: LIKE-01, LIKE-02, LIKE-03, LIKE-08, LIKE-12, LIKE-18

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the view test fails because `Button` does not exist.
- [x] The form has `id="like-<id>"`, `method="post"`, `action` and `hx-post` equal to `ActionPath`, `hx-swap="none"`, `hx-disabled-elt="#like-btn-<id>"`, and the attributes `data-like`, `data-like-url`, `data-unlike-url`, `data-label-add`, `data-label-remove`, `data-failed` with the catalog texts.
- [x] The button has `id="like-btn-<id>"`, `type="submit"`, class `like`, `aria-pressed` `false` or `true` from `Liked`, the count in `.like__count`, and a label span with `like.add` or `like.remove` as text.
- [x] An empty alert slot with `role="alert"` and the attribute `data-like-alert` sits inside the form.
- [x] The accessible name of the button reads the action text and the count; the structure audit (`AuditStructure`) passes on a page holding the form.
- [x] Portuguese texts come from the catalog; none is hardcoded in the template.
- [x] Quick gate passes
- [x] Test count: at least 6 new tests pass (no silent deletions)

**Tests**: unit (render and parse)
**Gate**: quick

**Commit**: `feat(web-likes): render the like button form`

---

### T4: Put the button and the anchor in the post card

**What**: Add `ID` and `Like` to `PostVM`, fill them in `newPostVM`, render `likes.Button` in `postCard` in place of the read-only count, and put `id="post-<id>"` on the `<article>`.
**Where**: `src/modules/feed/post.templ` (the `PostVM` field pair and the `newPostVM` fill sit in the feed ViewModel file and ride in the same commit)
**Depends on**: T3
**Reuses**: `PostCard`, `postCard`, `Fragment`, `CreatedFragment`, `newPostVM`
**Requirement**: LIKE-01, LIKE-11, LIKE-12

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the card, fragment and created-fragment tests fail on the missing form and anchor.
- [x] Every card on the feed page, in the load-more fragment and in the created fragment carries `id="post-<id>"` and the like form with the right `ActionPath` for its `liked_by_me`.
- [x] A post created through `CreatedFragment` renders count `0`, `aria-pressed="false"` and the `/like` action, with the id from the `201` body.
- [x] The read-only `span.like` and its F3 assertions are replaced by assertions on the new markup; no F3 or F4 assertion is weakened or deleted (count of feed tests does not drop).
- [x] A post text or username holding HTML is still escaped; the post id is not interpreted as HTML.
- [x] Quick gate passes
- [x] Test count: feed test count equal or higher than before, with at least 5 new tests (no silent deletions)

**Tests**: unit (render and parse; ViewModel without HTTP)
**Gate**: quick

**Commit**: `feat(web-likes): show the like button in every post card`

---

### T5: Add `Handler` success path

**What**: Serve `POST /posts/{id}/like` and `POST /posts/{id}/unlike`: validate the id, call the Model, answer `204` for htmx or `303` to `/#post-<id>` otherwise, always with `Cache-Control: no-store`.
**Where**: `src/modules/likes/handler.go`
**Depends on**: T4
**Reuses**: `modules/feed/handler.go` (`NewHandler`, `Routes`), `apiclient.WithClientIP`, `session.TokenFrom`
**Requirement**: LIKE-04, LIKE-05, LIKE-06, LIKE-09, LIKE-10

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the handler tests fail because `Handler` does not exist.
- [x] `/like` makes the fake API see `PUT /posts/<id>/like` with the Bearer token; `/unlike` makes it see `DELETE`.
- [x] With `HX-Request: true` the answer is `204` with an empty body; the header value `True`, `1` and an empty one count as plain requests and get the `303` (near-misses).
- [x] Without htmx the answer is `303` with `Location: /#post-<id>`.
- [x] Every answer carries `Cache-Control: no-store`.
- [x] A successful htmx answer sets no `HX-Redirect`, `HX-Retarget` or `HX-Reswap` header and has no body, so nothing is swapped.
- [x] The browser `X-Forwarded-For` is not forwarded; the TCP peer is (AD-009).
- [x] Full gate passes
- [x] Test count: at least 6 new tests pass (no silent deletions)

**Tests**: integration (`httptest` and fake API)
**Gate**: full

**Commit**: `feat(web-likes): handle like and unlike requests`

---

### T6: Handle likes API failures and bad ids

**What**: Add the failure answers: `401` ends the session, any other API failure answers `503` (empty body for htmx, the FND-24 page otherwise), and a non-UUID id answers the `404` page without calling the API.
**Where**: `src/modules/likes/handler.go` (modify)
**Depends on**: T5
**Reuses**: `session.Manager.Unauthorized`, `errorpage.Write`, `feed.Handler.createFailed` structure
**Requirement**: LIKE-19, LIKE-20, LIKE-21, LIKE-22, LIKE-23

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the failure tests fail because the handler answers success or panics on errors.
- [x] API `401`: the `session` cookie is cleared; htmx gets `200` with `HX-Redirect: /login`, a plain request gets `303` to `/login`.
- [x] API `404`, `429`, `500` and a hanging API (timeout) with `HX-Request: true`: status `503`, empty body, `Cache-Control: no-store`, no `HX-Redirect`.
- [x] The same failures without htmx: the `503` page of FND-24, asserted on body and layout and not only the status (L-002), no API text in it.
- [x] The API error `message` never appears in any response body or header.
- [x] An id that is not a UUID (text, a UUID with a trailing character, empty path part is impossible in the mux so a 35-character id is used) answers the `404` page for `/like` and `/unlike`, and the fake API records zero calls.
- [x] No answer of this handler to an htmx request is a `3xx`, so `htmx:afterRequest` `successful` is true only for `204` and the login `200`.
- [x] Full gate passes
- [x] Test count: at least 8 new tests pass (no silent deletions)

**Tests**: integration
**Gate**: full

**Commit**: `feat(web-likes): handle API failures and invalid ids`

---

### T7: Wire the likes routes behind the session guard

**What**: Build the likes Model and Handler in `app.Run` and register both routes through `sessions.Protect`.
**Where**: `src/app/app.go`
**Depends on**: T6
**Reuses**: `NewFeedClient`, the `feedHandler` registration loop
**Requirement**: LIKE-24, LIKE-11, LIKE-12

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the wiring test fails with `404` on `POST /posts/<id>/like`.
- [x] A request without a session cookie, or with an empty one, to `/like` and `/unlike` answers `303` to `/login` (htmx: `200` with `HX-Redirect: /login`) and the fake API records zero calls.
- [x] A request with a session cookie reaches the API with the Bearer token and gets `204` with htmx.
- [x] End to end through the real router: `GET /` renders a card with the like form; `GET /?cursor=...` with `HX-Request: true` renders the form on every card of the fragment; `POST /posts` with htmx renders the new card with the form and count `0` (LIKE-11, LIKE-12).
- [x] `GET /posts/<id>/like` answers `405` or the `404` page, never reaching the API (method guard).
- [x] Full gate passes
- [x] Test count: at least 5 new tests pass (no silent deletions)

**Tests**: integration
**Gate**: full

**Commit**: `feat(web-likes): wire the like routes behind the session guard`

---

### T8: Add `likes.js` flip, undo and alert

**What**: Write the browser script: `nextState`, `read`, `apply`, `onBefore`, `onAfter`, `init`, exported when `module` exists, and listening to `htmx:beforeRequest` and `htmx:afterRequest` on `document`.
**Where**: `static/likes.js`
**Depends on**: T7
**Reuses**: nothing (new file); markup contract from T3
**Requirement**: LIKE-07, LIKE-13, LIKE-15, LIKE-16, LIKE-17, LIKE-10

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: `node --test` fails because `static/likes.js` does not exist.
- [x] `nextState`: unliked 4 gives liked 5; liked 5 gives unliked 4; liked 1 gives unliked 0; liked 0 gives unliked 0 (floor, never negative).
- [x] `onBefore` on a fake form: `aria-pressed` flips, the label text takes `data-label-remove` or `data-label-add`, the count text changes by 1, `action` and `hx-post` switch to the opposite URL, the alert slot is emptied, and the snapshot of the previous state is kept.
- [x] `onAfter` with `successful: true`: nothing changes (state stays optimistic, no alert text).
- [x] `onAfter` with `successful: false`: `aria-pressed`, label, count, `action` and `hx-post` return to the snapshot values and the alert slot holds the `data-failed` text.
- [x] A second failure after a first one leaves one alert text, not two; a new click empties it.
- [x] Events from elements without `data-like` are ignored.
- [x] `init` registers exactly the two listeners on the object it receives, so cards inserted later work by delegation (LIKE-13).
- [x] The script contains no `fetch`, no `XMLHttpRequest` and no Portuguese text (LIKE-10).
- [x] Script gate passes: `node --test tests/static/`
- [x] Test count: at least 10 new tests pass (no silent deletions)

**Tests**: unit (`node --test`, fake elements)
**Gate**: script

**Commit**: `feat(web-likes): add optimistic like script with undo`

---

### T9: Load `likes.js` in the layout

**What**: Add the deferred same-origin script tag after `htmx.min.js` in the document head.
**Where**: `src/shared/layout/layout.templ`
**Depends on**: T8
**Reuses**: the existing htmx script tag
**Requirement**: LIKE-14

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the layout test fails on the missing tag.
- [x] The head has `<script src="/static/likes.js" defer>` after the htmx tag and before nothing else that reorders it; no inline `<script>` and no `hx-on` attribute exists in any rendered feed page (asserted on a full page render).
- [x] `GET /static/likes.js` through the router answers `200` with the file body and a JavaScript content type, and the CSP header still reads `default-src 'self'; style-src 'self' 'unsafe-inline'`.
- [x] Quick gate passes
- [x] Test count: at least 3 new tests pass (no silent deletions)

**Tests**: unit (render) and integration (static route)
**Gate**: full

**Commit**: `feat(web-likes): load the like script in the layout`

---

### T10: Run the script tests in `make check`

**What**: Add the `node --test tests/static/` step to the `check` target, skipped with a printed notice when `node` is not installed.
**Where**: `Makefile`
**Depends on**: T9
**Reuses**: the existing `check` target
**Requirement**: LIKE-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] `make check` runs the Go checks and the script tests and exits 0 on the current tree.
- [x] With a failing script test (temporary local edit, reverted), `make check` exits non-zero.
- [x] Without `node` on the PATH the target prints the skip notice and still runs the Go checks.
- [x] Build gate passes: `make check` (script step uses the glob `node --test tests/static/*.test.js`, because Node 24 fails on a bare directory argument)

**Tests**: none (catalog and Makefile layer; build gate only)
**Gate**: build

**Commit**: `chore(web-likes): run script tests in the check target`

---

### T11: Send the request to the form's current path

**What**: htmx fixes the request path when it processes the element, so after the optimistic flip the next click still posts to the old path (found in the browser check: unlike posts to `/like`, the server stays liked). Add an `htmx:configRequest` handler that sets the request path to the form's current `action`.
**Where**: `static/likes.js`, `tests/static/likes.test.js`
**Depends on**: T10
**Reuses**: `likeForm` and `init` from T8
**Requirement**: LIKE-04, LIKE-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Red first: the new tests fail before the change (`likes.onConfig is not a function`, `init` registers 2 listeners instead of 3).
- [x] `onConfig` sets `detail.path` to the form's current `action` for elements with `data-like`, in both directions (like then unlike, unlike then like).
- [x] Elements without `data-like` keep their path untouched.
- [x] `init` registers `htmx:configRequest`, `htmx:beforeRequest` and `htmx:afterRequest`.
- [x] Browser check on the running app: like, unlike and like again on one card post to `/like`, `/unlike`, `/like`; a reload shows the state the card showed.
- [x] Gate passes: `make check`

**Tests**: unit (script, node)
**Gate**: quick (`node --test tests/static/*.test.js`), then build (`make check`)

**Commit**: `fix(web-likes): send the request to the form's current path`

---

## Phase Execution Map

```
Phase 1 → Phase 2 → Phase 3 → Phase 4

Phase 1:  T1 → T2 → T3 → T4
Phase 2:  T4 → T5 → T6 → T7
Phase 3:  T7 → T8 → T9 → T10
Phase 4:  T10 → T11
```

Execution is strictly sequential, one task at a time, one commit per task. Ten tasks in total; the user's standing instruction is to run the named task without sub-agent questions, so Execute runs inline.

After T10: the Verifier runs automatically and writes `validation.md`. A browser check of the click path (flip, quiet success, undo with alert on failure) is offered once, after the Verifier, and runs only if the user says yes.

---

## Task Granularity Check

| Task | Scope | Status |
|------|-------|--------|
| T1: Model Like and Unlike | 1 file, 2 calls of one shape | ✅ Granular |
| T2: ValidID and ButtonVM | 1 file, 1 validator and 1 ViewModel | ✅ Granular |
| T3: Button view and keys | 1 component | ✅ Granular |
| T4: Card integration | 1 component edited, 1 ViewModel field pair | ✅ Granular |
| T5: Handler success | 1 handler path | ✅ Granular |
| T6: Handler failures | 1 handler path | ✅ Granular |
| T7: Wiring | 1 registration | ✅ Granular |
| T8: likes.js | 1 file, 6 small functions | ⚠️ Cohesive, one file |
| T9: Layout tag | 1 line | ✅ Granular |
| T10: Makefile step | 1 line | ✅ Granular |

## Diagram-Definition Cross-Check

| Task | Depends On (task body) | Diagram Shows | Status |
|------|------------------------|---------------|--------|
| T1 | None | none | ✅ Match |
| T2 | T1 | T1 → T2 | ✅ Match |
| T3 | T2 | T2 → T3 | ✅ Match |
| T4 | T3 | T3 → T4 | ✅ Match |
| T5 | T4 | T4 → T5 | ✅ Match |
| T6 | T5 | T5 → T6 | ✅ Match |
| T7 | T6 | T6 → T7 | ✅ Match |
| T8 | T7 | T7 → T8 | ✅ Match |
| T9 | T8 | T8 → T9 | ✅ Match |
| T10 | T9 | T9 → T10 | ✅ Match |

## Test Co-location Validation

| Task | Code Layer Created/Modified | Matrix Requires | Task Says | Status |
|------|-----------------------------|-----------------|-----------|--------|
| T1: Model | `modules/likes` Model | unit | unit | ✅ OK |
| T2: ValidID, ButtonVM | `modules/likes` ViewModel | unit | unit | ✅ OK |
| T3: Button view | likes view (templ) and catalog | unit | unit | ✅ OK |
| T4: Card integration | feed view and ViewModel | unit | unit | ✅ OK |
| T5: Handler success | likes handler | integration | integration | ✅ OK |
| T6: Handler failures | likes handler | integration | integration | ✅ OK |
| T7: Wiring | `app` wiring | integration | integration | ✅ OK |
| T8: likes.js | `static/likes.js` | unit (`node --test`) | unit | ✅ OK |
| T9: Layout tag | layout view and static route | unit | unit and integration | ✅ OK |
| T10: Makefile | Makefile | none | none | ✅ OK |

---

## Requirement Coverage

| Requirement | Tasks |
|-------------|-------|
| LIKE-01 | T3, T4 |
| LIKE-02, LIKE-03 | T2, T3 |
| LIKE-04 | T1, T5, T11 |
| LIKE-05, LIKE-06, LIKE-09 | T5 |
| LIKE-07 | T8, T10, T11 |
| LIKE-08, LIKE-18 | T3 |
| LIKE-10 | T5, T8 |
| LIKE-11, LIKE-12 | T3, T4, T7 |
| LIKE-13, LIKE-15, LIKE-16, LIKE-17 | T8 |
| LIKE-14 | T9 |
| LIKE-19, LIKE-20, LIKE-21, LIKE-22, LIKE-23 | T6 (LIKE-23 also T2) |
| LIKE-24 | T7 |

**Coverage:** 24 total, 24 mapped to tasks, 0 unmapped

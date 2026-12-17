# Web Likes Design

**Spec**: `front-end/.specs/features/web-likes/spec.md`
**Status**: Approved (user said "segue para o design e tasks"; one approach, no open choice)

---

## Architecture Overview

New module `src/modules/likes/` (as the roadmap says) holds the like Model, the button ViewModel, the button view and the two handlers. `modules/feed` imports `likes` to draw the button inside each post card; `likes` never imports `feed`, so there is no cycle. The browser side is one static file, `static/likes.js`, that listens to htmx events: it flips the button before the request and undoes it when the request ends in failure. htmx stays the transport (`hx-post`, `hx-swap="none"`).

```mermaid
graph TD
    B[Browser click] --> J[likes.js: flip state, clear alert]
    J --> H[htmx POST /posts/id/like or /unlike]
    H --> S[session.Protect]
    S --> LH[likes.Handler]
    LH -->|ValidID| LM[likes.Model]
    LM -->|PUT or DELETE /posts/id/like| API[(Back-end API)]
    LH -->|200| R204[204 no body]
    LH -->|401| LOGIN[session.Unauthorized: HX-Redirect /login]
    LH -->|other failure| R503[503 no body]
    R503 --> J2[likes.js afterRequest: restore state, show alert]
    FP[feed.PostCard] --> BTN[likes.Button]
```

Flow without JavaScript: the form posts normally, the handler answers `303` to `/#post-{id}` or the `503` page.

---

## Code Reuse Analysis

### Existing Components to Leverage

| Component | Location | How to Use |
|-----------|----------|------------|
| `apiclient.Client.Do` | `src/shared/apiclient/client.go` | `PUT` and `DELETE` with `out == nil`; `>= 400` already returns `*APIError`, unreachable API returns `ErrUnavailable` |
| `session.Protect`, `session.TokenFrom`, `Manager.Unauthorized`, `session.Redirect` | `src/shared/session/` | Guard (LIKE-24), token, and the `401` end (LIKE-19, htmx gets `HX-Redirect`) |
| `errorpage.Write` | `src/shared/errorpage/` | `404` for a bad id (LIKE-23), `503` without htmx (LIKE-21) |
| Handler layout, `fail` pattern, `NewHandler(model, session)`, `Routes()` map | `src/modules/feed/handler.go`, `handler_create.go` | Same shape for `likes.Handler` |
| `NewFeedClient(cfg)` | `src/app/` | Same API client builder (timeout carry-forward of FND-23) for the likes Model |
| `newPostVM`, `PostVM`, `postCard`, `CreatedFragment`, `Fragment` | `src/modules/feed/` | Add the button to `postCard` once; load-more and created fragments inherit it (LIKE-11, LIKE-12) |
| `Post.ID`, `Post.LikedByMe`, `CreatePost` returning `ID` | `src/modules/feed/model*.go` | Already carry what the button needs; only `PostVM` drops them today |
| `testutil.FakeAPI`, `RenderDoc`, `Find*`, `Attr`, `AuditStructure` | `tests/testutil/` | All Go tests |
| `.like` rules in `ui/css/styles.css` | `ui/css/styles.css:141` | Already styles `button.like` and `[aria-pressed="true"]`; no CSS change needed except a disabled look in `static/a11y.css` if the audit asks |
| `layout.document` script tag | `src/shared/layout/layout.templ:44` | Add `likes.js` after `htmx.min.js` |
| Embedded `static/` | `assets.go` | `static/likes.js` is served at `/static/likes.js` with no code change |

### Integration Points

| System | Integration Method |
|--------|--------------------|
| Back-end API | `PUT /posts/{id}/like`, `DELETE /posts/{id}/like`; the `LikeState` body is ignored (user decision: no reload) |
| htmx events | `htmx:beforeRequest` and `htmx:afterRequest` bubble from the form to `document`; one delegated listener also covers cards inserted later (LIKE-13) |
| CSP `default-src 'self'` | Script is a same-origin file; no inline script, no `hx-on` |

---

## Components

### likes.Model

- **Purpose**: Call the like and unlike endpoints.
- **Location**: `src/modules/likes/model.go`
- **Interfaces**:
  - `NewModel(c *apiclient.Client) *Model`
  - `(m *Model) Like(ctx, token, id string) error` - `PUT /posts/{id}/like`
  - `(m *Model) Unlike(ctx, token, id string) error` - `DELETE /posts/{id}/like`
- **Dependencies**: `apiclient`
- **Reuses**: `feed.Model` shape

### likes.ValidID and ButtonVM

- **Purpose**: UUID-shape check (LIKE-23) and the display-ready button state.
- **Location**: `src/modules/likes/viewmodel.go`
- **Interfaces**:
  - `ValidID(id string) bool` - 8-4-4-4-12 hex, case-insensitive
  - `type ButtonVM struct { PostID string; Liked bool; Count int; ActionPath string; LabelKey string }`
  - `NewButtonVM(postID string, liked bool, count int) ButtonVM` - `liked` false gives `ActionPath /posts/{id}/like` and `LabelKey like.add`; true gives `/posts/{id}/unlike` and `like.remove`
- **Dependencies**: none
- **Reuses**: none

### likes.Button (view)

- **Purpose**: Render the like form.
- **Location**: `src/modules/likes/button.templ`
- **Markup contract** (the script and the tests depend on it):

```html
<form id="like-{id}" class="like-form" method="post" action="{ActionPath}"
      hx-post="{ActionPath}" hx-swap="none" hx-disabled-elt="#like-btn-{id}"
      data-like data-like-url="/posts/{id}/like" data-unlike-url="/posts/{id}/unlike"
      data-label-add="{T like.add}" data-label-remove="{T like.remove}"
      data-failed="{T like.alert.failed}">
  <button id="like-btn-{id}" class="like" type="submit" aria-pressed="{Liked}">
    <svg aria-hidden="true">…</svg>
    <span class="like__count">{Count}</span>
    <span class="sr-only" data-like-label>{label}</span>
  </button>
  <span class="alert" role="alert" data-like-alert></span>
</form>
```

- **Dependencies**: `i18n`
- **Reuses**: SVG and classes of the current `postCard`; `feed.likes_label` text moves into the label span (`like.add` / `like.remove`)

### likes.Handler

- **Purpose**: `POST /posts/{id}/like` and `POST /posts/{id}/unlike`.
- **Location**: `src/modules/likes/handler.go`
- **Interfaces**:
  - `NewHandler(m *Model, s *session.Manager) *Handler`
  - `Routes() map[string]http.Handler` - the two patterns; `app.go` wraps them with `Protect`
- **Behavior**: set `Cache-Control: no-store` first; `ValidID` else `404` page; call the Model with `apiclient.WithClientIP` and `session.TokenFrom`; success: htmx `204`, else `303 /#post-{id}`; `401`: `session.Unauthorized`; any other error: log, htmx `503` empty, else `503` page. Never writes the API message.
- **Dependencies**: `Model`, `session`, `errorpage`, `apiclient`
- **Reuses**: `feed.Handler.createFailed` structure

### feed integration

- **Purpose**: Put the button in every card and the anchor on the card.
- **Location**: `src/modules/feed/viewmodel.go`, `post.templ`
- **Interfaces**: `PostVM` gains `ID string` and `Like likes.ButtonVM`; `newPostVM` fills both from `Post`; `postCard` renders `likes.Button(vm.Like)` in place of the read-only `span.like` and sets `id="post-{ID}"` on the `<article>`.
- **Reuses**: `newPostVM`, which already serves feed, load-more and created paths.

### static/likes.js

- **Purpose**: Optimistic flip, undo, alert.
- **Location**: `static/likes.js`
- **Interfaces** (pure, exported through `module.exports` when `module` exists, so `node --test` can load it):
  - `nextState({liked, count}) -> {liked, count}` - flips; count +1 or -1, floor 0
  - `apply(form, state)` - writes `aria-pressed`, label text from `data-label-*`, `count` text, `form.action` and `hx-post` from `data-like-url`/`data-unlike-url`
  - `read(form)` - reads the current state from the DOM
  - `onBefore(evt)` - for forms with `[data-like]`: snapshot `read(form)` on the form, empty the alert slot, `apply(form, nextState(snapshot))`
  - `onAfter(evt)` - if `!evt.detail.successful`: `apply(form, snapshot)` and set the alert text from `data-failed`
  - `init(doc)` - `doc.addEventListener("htmx:beforeRequest", onBefore)` and `("htmx:afterRequest", onAfter)`; runs once on load when `document` exists
- **Dependencies**: htmx events only; no framework
- **Reuses**: none

---

## Data Models

```go
// likes.ButtonVM - one like button, display ready.
type ButtonVM struct {
    PostID     string
    Liked      bool
    Count      int
    ActionPath string // "/posts/{id}/like" or "/posts/{id}/unlike"
    LabelKey   string // "like.add" or "like.remove"
}
```

Script state: `{ liked: bool, count: int }`, read from and written to the DOM; the snapshot lives on the form element for the life of one request.

---

## Error Handling Strategy

| Error Scenario | Handling | User Impact |
|----------------|----------|-------------|
| API `200` | htmx `204`; no-JS `303 /#post-{id}` | Nothing appears; the optimistic state stays |
| API `401` | Clear cookie, `HX-Redirect: /login` (htmx) or `303` | Goes to login; script sees a successful `200` and does not undo |
| API `404`, `5xx`, `429`, other non-2xx, network error, timeout | htmx `503` empty; no-JS `503` page | Script restores state and shows `like.alert.failed` |
| `{id}` not a UUID | `404` page, no API call | Not found page |
| No session cookie | `Protect` redirects to `/login`, no API call | Login |
| Script fails to load | Plain form still works | `303` reload anchored on the post |

---

## Risks & Concerns

| Concern | Location (file:line) | Impact | Mitigation |
|---------|----------------------|--------|------------|
| Count shown may differ from the real count after other visitors like (no resync) | `static/likes.js` (new) | Slightly stale number until next load | User decision; recorded in spec Out of Scope |
| The script cannot be exercised by Go tests; a wrong event name would break the whole feature silently | `static/likes.js` (new) | Button flips never or never undoes | `node --test` with fake elements for the logic, an assertion that the markup carries every `data-` attribute the script reads, and a manual browser check at the end (offered to the user, not run on my own) |
| `htmx:afterRequest` `detail.successful` is true for `2xx` and `3xx`; a `HX-Redirect` `200` counts as success | `static/likes.js` (new) | Correct for LIKE-19; a mistaken `3xx` would hide a failure | Server never answers `3xx` to an htmx like request (only `204`, `200` + `HX-Redirect`, `503`); a handler test pins that |
| `postCard` is shared by the feed page, load-more and created fragments; changing it touches F3 and F4 tests | `src/modules/feed/post.templ:30` | Existing tests that expect the read-only `span.like` fail | Update those tests to the new markup in the same task, never weaken them |
| Rapid unlike then like while a request is in flight | `static/likes.js` | Out-of-order undo | The button is disabled in flight (`hx-disabled-elt`), so one request per post at a time |
| Page `GET /` keeps `Cache-Control: no-store` | `src/shared/httpx/render.go:23` | None | Already true; likes answers set it too |

---

## Tech Decisions (only non-obvious ones)

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Where the button lives | New `modules/likes`, imported by `feed` | Roadmap names the module; one-way import avoids the cycle that put F4's composer inside `feed` |
| Script format | Plain browser script with a `module.exports` guard, no bundler, no `package.json` | Keeps the no-build-step front end; Node 24 runs `node --test` on it as is |
| Undo trigger | `htmx:afterRequest` with `!detail.successful` | One event covers network error, timeout, `4xx` and `5xx`; htmx sets `successful` for `2xx` and `3xx` only |
| Failure status from the server | `503` with no body for htmx | Any non-2xx works for the script; `503` matches FND-24 and the no-JS page |
| Next-click path | Script rewrites `action` and `hx-post` after the flip | htmx reads `hx-post` per request, so the next click already sends the opposite action |
| Alert placement | A `span[role=alert]` inside the form, always present and empty | Screen readers announce text written into an existing live region |

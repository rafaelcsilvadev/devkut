# Web Feed Specification

## Problem Statement

A signed-in visitor lands on `/` and gets a 404: F2 sends login to `/` but no page lives there. The API already serves the feed (`GET /feed`, newest first, 20 posts per page, opaque `next_cursor`). This feature builds the feed page: it lists the posts, loads older pages on demand with htmx, shows an empty state, and places the logout button that F2 shipped unplaced.

## Goals

- [ ] A signed-in visitor sees the newest 20 posts at `/` and can load every older page, one click at a time, without a full reload.
- [ ] The page works without JavaScript: "load more" is a normal link that shows the next page.
- [ ] Every failure ends somewhere the visitor understands: login (expired session), the first page (bad cursor) or a Portuguese message (API down).
- [ ] The web never builds, parses or stores the cursor; it only hands back what the API gave.

## Out of Scope

| Feature | Reason |
|---------|--------|
| Post form, `POST /posts`, new post showing at the top | F4 |
| Like button, like toggle, `PUT/DELETE /posts/{id}/like` | F5. F3 shows `like_count` as read-only text |
| Highlighting `liked_by_me` | Needs the like control of F5 to mean anything |
| Delete post, edit post, post detail page | Not in the roadmap |
| Auto refresh, polling, "new posts" banner, infinite scroll on viewport | Out of the simple scope; "load more" is an explicit click |
| Live-updating relative times ("há 5 min" ticking) | Needs client JS; the time is correct at render |
| Search, filters, profiles, author pages | Not in the API |
| Dockerfile, compose service, README run steps | F6 |
| Editing `front-end/ui/` files | It stays the visual base |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
|-----------------------|----------------|-----------|------------|
| Requirement ID prefix | `FEED-NN` | Matches the roadmap | y |
| Likes in F3 | Show `like_count` as plain text with the heart icon and an `sr-only` word; no button | F5 owns the control; a disabled button is dead UI and bad for accessibility | n (agent default, user did not object) |
| Post time | Relative text computed on the server inside `<time datetime>`: `agora` (< 1 min), `há N min` (< 60 min), `há N h` (< 24 h), then `dd/mm/aaaa` | Matches the mock, needs no JS, testable with an injected clock | n (agent default, user did not object) |
| Time zone for `dd/mm/aaaa` | `America/Sao_Paulo` | Product is Portuguese-only (AD-007); a fixed zone keeps output deterministic | n |
| Future `created_at` (clock skew) | Shown as `agora` | Never print a negative age | n |
| Route | `GET /` renders the feed; `GET /?cursor=<c>` renders the page after the cursor | One route serves the no-JS link and the htmx request; no second URL to protect | y (follows AUTH assumption "login lands on `/`") |
| Fragment vs full page | `HX-Request: true` gets only the new posts plus the next "load more" control; any other request gets the full page | Progressive enhancement | y |
| Cursor in the URL | Passed through unchanged and URL-encoded; the web never decodes it | The API contract says treat it as opaque | y |
| Invalid cursor (`400 invalid_cursor`) | Redirect to `/` (`303`, or `HX-Redirect: /` for htmx) | A stale or tampered link restarts from the newest page; no error screen for a bookmark | n |
| Other `400` (`bad_request`) | Same as any other API failure (see below) | The web builds the query, so a `bad_request` is a web bug, not a user error | n |
| API failure on first page or non-htmx request | Portuguese `503` page of FND-24 | Reuses F1 | y |
| API failure on an htmx "load more" | `200` fragment: an alert plus the same "load more" control, so the visitor retries | htmx does not swap 4xx/5xx by default, and the posts already on screen must stay | n |
| Page size | Render every post the API returns; the web sends no `limit` | The API has no limit parameter and caps at 20 | y |
| Avatar | First character (rune) of `author.username`, upper-cased, `aria-hidden` | Same as the mock | y |
| htmx delivery | Vendored file under `static/`, served from `/static/`, loaded with `<script src defer>` in the base layout; no CDN, no inline script | The CSP is `default-src 'self'`; a CDN or inline script would be blocked | y |
| Cache | Feed responses carry `Cache-Control: no-store` | After logout, Back must not show posts from a cached page | y |
| Duplicates across pages | Not handled | The cursor is keyset-based; the API guarantees no overlap | n |

**Open questions:** none - all resolved or logged above. Rows marked `n` are agent defaults for the user to confirm at spec review.

---

## User Stories

### P1: See the feed ⭐ MVP

**User Story**: As a signed-in visitor, I want to see the newest posts when I open the site so that I know what people are saying.

**Why P1**: It is the home page and the target of every login.

**Acceptance Criteria**:

1. WHEN a visitor with a session asks for `GET /` THEN the web SHALL call `GET /feed` with the session token as Bearer and answer `200` with the full page in the signed-in layout, listing the returned posts in the same order. <!-- FEED-01 -->
2. The web SHALL render each post as an `<article>` with the avatar, the author username, the time, the post text and the like count. <!-- FEED-02 -->
3. The web SHALL escape the post text and the username and SHALL keep line breaks in the text visible. <!-- FEED-03 -->
4. The web SHALL render the post time as `<time datetime="<created_at>">` whose text follows the relative rule of the Assumptions table. <!-- FEED-04 -->
5. The web SHALL render `like_count` as read-only text with a visually hidden "curtidas" label and SHALL NOT render a like button or form. <!-- FEED-05 -->
6. The web SHALL answer feed pages with the header `Cache-Control: no-store`. <!-- FEED-06 -->
7. The web SHALL render the `LogoutAction` of F2 in the topbar of the feed page. <!-- FEED-07 -->

**Independent Test**: Log in, open `/`, see 20 posts newest first with author, time and count, and a "Sair" button.

---

### P1: Empty feed ⭐ MVP

**User Story**: As a new visitor on an empty site, I want a clear message instead of a blank page.

**Why P1**: The first real run of the product has zero posts.

**Acceptance Criteria**:

1. WHEN the API returns `posts: []` and `next_cursor: null` THEN the web SHALL render the Portuguese empty-state message in place of the post list and SHALL NOT render a "load more" control. <!-- FEED-08 -->

**Independent Test**: Start with an empty database, log in, see the message.

---

### P1: Load more ⭐ MVP

**User Story**: As a visitor, I want to load older posts so that I can read past the first page.

**Why P1**: Without it, only the newest 20 posts are reachable.

**Acceptance Criteria**:

1. WHEN the API returns a non-null `next_cursor` THEN the web SHALL render a "load more" control that is an `<a>` to `/?cursor=<next_cursor>` (URL-encoded) and carries the htmx attributes to fetch the same URL. <!-- FEED-09 -->
2. WHEN the API returns `next_cursor: null` THEN the web SHALL NOT render a "load more" control. <!-- FEED-10 -->
3. WHEN a request has `?cursor=<c>` THEN the web SHALL call `GET /feed?cursor=<c>` with the cursor unchanged. <!-- FEED-11 -->
4. WHEN a request has `?cursor=<c>` and `HX-Request: true` THEN the web SHALL answer `200` with only the new `<article>` elements and the next "load more" control, and no layout. <!-- FEED-12 -->
5. WHEN a request has `?cursor=<c>` without `HX-Request` THEN the web SHALL answer the full page showing the posts of that page only. <!-- FEED-13 -->
6. WHEN htmx swaps in a page THEN the web SHALL replace the old "load more" control with the fragment, so the posts of earlier pages stay on screen. <!-- FEED-14 -->
7. WHILE a "load more" request is in flight the "load more" control SHALL be disabled, so a double click sends one request. <!-- FEED-15 -->
8. WHEN a "load more" fragment loads THEN the first new `<article>` SHALL carry `tabindex="-1"` and `autofocus`, so keyboard focus moves to the first new post. <!-- FEED-16 -->
9. The web SHALL NOT build, decode or store a cursor; it SHALL only pass back the `next_cursor` the API returned. <!-- FEED-17 -->

**Independent Test**: With 45 posts, load page 1 (20), click "Carregar mais" twice, see 45 posts in order and no button; repeat with JavaScript off and follow the link.

---

### P1: Failures end in a known place ⭐ MVP

**User Story**: As a visitor, I want a clear next step when something goes wrong.

**Why P1**: An expired session and a dead API are normal on a 24 h token and two services.

**Acceptance Criteria**:

1. WHEN the API answers `401` to a feed call THEN the web SHALL call `session.Unauthorized` (clear cookie, `303` to `/login`, or `200` with `HX-Redirect: /login` for htmx). <!-- FEED-18 -->
2. WHEN the API answers `400` with `error.code` `invalid_cursor` THEN the web SHALL answer `303` to `/` (or `200` with `HX-Redirect: /` for htmx). <!-- FEED-19 -->
3. IF the API is unreachable, slow, answers another error status, or answers a body the web cannot decode, on a request without `HX-Request` THEN the web SHALL answer `503` with the Portuguese page of FND-24. <!-- FEED-20 -->
4. IF the same failure happens on an htmx "load more" THEN the web SHALL answer `200` with a Portuguese alert (`role="alert"`) and the same "load more" control, and SHALL NOT remove the posts already shown. <!-- FEED-21 -->
5. The web SHALL build the feed API client with `apiclient.DefaultTimeout` and SHALL set the browser IP on the request context as in AD-009. <!-- FEED-22 -->
6. WHEN a request reaches `GET /` without a session THEN the web SHALL answer as the F2 middleware does (`303` to `/login`, or `HX-Redirect`), because the route is wrapped in `session.Protect`. <!-- FEED-23 -->

**Independent Test**: Delete the cookie, open `/`, land on `/login`; stop the API, open `/`, see the 503 page; open `/?cursor=garbage`, land on `/`.

---

### P2: Accessibility and layout

**User Story**: As a keyboard or screen-reader user, I want the feed to be usable without a mouse.

**Why P2**: The base is usable without it, but the project promises a keyboard path.

**Acceptance Criteria**:

1. The feed page SHALL render the post list inside an element with `aria-label` "Feed" and put the "load more" control after the list in tab order. <!-- FEED-24 -->
2. The avatar SHALL carry `aria-hidden="true"` and the heart icon SHALL carry `aria-hidden="true"`. <!-- FEED-25 -->
3. The feed page SHALL set the page title to the catalog key `feed.title` plus the brand. <!-- FEED-26 -->
4. The web SHALL read every feed text (title, empty state, "load more", error alert, like label, relative time words) from `pt-BR.json` through `T(key)`. <!-- FEED-27 -->
5. The web SHALL serve htmx from `/static/` and SHALL NOT use inline scripts, `eval` or an external host. <!-- FEED-28 -->

**Independent Test**: Tab from the skip link: logout, then each post's content, then "Carregar mais"; Enter loads and focus lands on the first new post.

---

## Edge Cases

- WHEN `next_cursor` holds characters like `+`, `/`, `=` or `&` THEN the web SHALL URL-encode it in the link and the fragment URL, and pass it back decoded once to the API. <!-- covered by FEED-09, FEED-11 -->
- WHEN `created_at` is in the future THEN the web SHALL show `agora`. <!-- covered by FEED-04 -->
- WHEN a post text is 280 characters of one unbroken word THEN the web SHALL wrap it inside the card. <!-- CSS `overflow-wrap:anywhere` from the mock; covered by FEED-03 -->
- WHEN `?cursor=` is present but empty THEN the web SHALL treat it as the first page. <!-- covered by FEED-11 -->
- WHEN the visitor presses Back after logout THEN the browser SHALL NOT show a cached feed. <!-- covered by FEED-06 -->

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
|----------------|-------|-------|--------|
| FEED-01 | P1: See the feed | Specify | Pending |
| FEED-02 | P1: See the feed | Specify | Pending |
| FEED-03 | P1: See the feed | Specify | Pending |
| FEED-04 | P1: See the feed | Specify | Pending |
| FEED-05 | P1: See the feed | Specify | Pending |
| FEED-06 | P1: See the feed | Specify | Pending |
| FEED-07 | P1: See the feed | Specify | Pending |
| FEED-08 | P1: Empty feed | Specify | Pending |
| FEED-09 | P1: Load more | Specify | Pending |
| FEED-10 | P1: Load more | Specify | Pending |
| FEED-11 | P1: Load more | Specify | Pending |
| FEED-12 | P1: Load more | Specify | Pending |
| FEED-13 | P1: Load more | Specify | Pending |
| FEED-14 | P1: Load more | Specify | Pending |
| FEED-15 | P1: Load more | Specify | Pending |
| FEED-16 | P1: Load more | Specify | Pending |
| FEED-17 | P1: Load more | Specify | Pending |
| FEED-18 | P1: Failures | Specify | Pending |
| FEED-19 | P1: Failures | Specify | Pending |
| FEED-20 | P1: Failures | Specify | Pending |
| FEED-21 | P1: Failures | Specify | Pending |
| FEED-22 | P1: Failures | Specify | Pending |
| FEED-23 | P1: Failures | Specify | Pending |
| FEED-24 | P2: Accessibility | Specify | Pending |
| FEED-25 | P2: Accessibility | Specify | Pending |
| FEED-26 | P2: Accessibility | Specify | Pending |
| FEED-27 | P2: Accessibility | Specify | Pending |
| FEED-28 | P2: Accessibility | Specify | Pending |

**Coverage:** 28 total, 0 mapped to tasks, 28 unmapped ⚠️

---

## Success Criteria

- [ ] A visitor with 45 posts reads all of them in three requests, in newest-first order, with no duplicate and no gap.
- [ ] With JavaScript off, the same 45 posts are reachable through plain links.
- [ ] Every failure listed in "Failures end in a known place" has a test and ends on the page the spec names.
- [ ] No feed response is cacheable, and no script runs that is not served from `/static/`.

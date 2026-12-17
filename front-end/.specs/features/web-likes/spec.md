# Web Likes Specification

## Problem Statement

The feed shows each post's like count as read-only text. A signed-in visitor cannot like or unlike a post: the API serves `PUT` and `DELETE /posts/{id}/like`, and the mock `front-end/ui/index.html` already draws a `button.like` with `aria-pressed`, but no route sends the action. This feature turns the count into a toggle button on every post card. As in social networks, the screen changes first (optimistic update), the request goes second, and nothing more is shown when it succeeds. When it fails, the like is undone and the visitor sees a short alert.

## Goals

- [ ] A signed-in visitor clicks the like button and sees the pressed state and the count change at once, before the API answers.
- [ ] When the API accepts the change, the page shows no message and loads no data again.
- [ ] When the API refuses or does not answer, the button and count go back to the state before the click and an alert says why in Portuguese.
- [ ] Every post card carries the button, whether it comes from the first page, "load more" or a just-published post.
- [ ] Without JavaScript the same button still works as a plain form that ends in a redirect to the feed anchored on the post.

## Out of Scope

| Feature | Reason |
|---------|--------|
| Who liked a post, list of likers | Not in the API |
| Post detail page | Not in the roadmap or the API |
| Syncing the count with the API after success | User decision: no data reload; the count may differ from other visitors' likes until the next page load |
| Live update of other visitors' likes | No push channel |
| Queuing clicks made while a request is in flight | The button is disabled in flight; one request per post at a time |
| Rate limit handling beyond the generic alert | `429` is treated as any API failure |
| Keeping the "load more" pages after a no-JS like | Redirect returns to the first page |
| Dockerfile, compose service, README run steps | F6 |
| Editing `front-end/ui/` files | It stays the visual base |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
|-----------------------|----------------|-----------|------------|
| Requirement ID prefix | `LIKE-NN` | Matches the roadmap | y |
| Update model | Optimistic: the browser changes button and count first, then sends the request | User decision | y (user decided) |
| Where the optimistic code lives | One static file `/static/likes.js`, no inline script and no `hx-on` attribute | The CSP is `default-src 'self'`, which blocks inline script; htmx stays the transport | y |
| Routes | `POST /posts/{id}/like` calls API `PUT`; `POST /posts/{id}/unlike` calls API `DELETE`. Both behind the session guard of F2 | User chose A: no read before write, no race between tabs, POST-only mutation (AD-008) | y (user chose A) |
| Which action the button posts | The one opposite to the state it shows. After the optimistic flip the script also flips the form path, so the next click sends the opposite action | The page state decides; the API is idempotent | y |
| Success with htmx | `204` with no body. The page keeps the optimistic state; no message, no swap | User decision: no reload of data | y |
| Count after success | Stays what the browser computed (previous count plus or minus 1, never below 0); the API `like_count` is not read | User decision | y |
| Failure with htmx (network error, timeout, any non-`2xx` except `401`) | The script restores the previous `aria-pressed`, label, form path and count, then shows the alert in the post's alert slot. The server answers `503` with no body for API failures | Same visible result for every failure; htmx fires its error events on `4xx` and `5xx` | y |
| API `401` | Clear the cookie and send the visitor to `/login` (`303`, or `200` with `HX-Redirect: /login` for htmx); the script does not show the failure alert for it | Same as the F2 session guard | y |
| `404` from the API (post gone) | Generic failure: undo and alert | User chose A before; no card removal | y |
| Alert behavior | One alert slot per card (`role="alert"`). It is emptied when the next click on that post starts, so two failures never stack | One element owns the message | n |
| Success without htmx | `303` to `/#post-{id}` | Progressive enhancement; loses already loaded "load more" pages | y (user chose A) |
| Failure without htmx | The `503` page of FND-24 | No script to undo anything | y |
| Post id check | The web calls the API only when `{id}` has UUID shape; otherwise it answers the `404` page | The API id is a UUID | n |
| Accessible name | Button text from the catalog (`like.add` when unliked, `like.remove` when liked); both texts ride `data-` attributes so the script can swap them; `aria-pressed` carries the state; the count stays visible | The script must not hold Portuguese strings | n |
| Focus | The script never replaces the button element, so keyboard focus stays on it | Keyboard users must not lose their place | n |
| Double click | The button is disabled while the request is in flight (`hx-disabled-elt`) and enabled again on any end | Keeps one request per post and a clean undo | n |
| Request body | Ignored; the handler never reads it | Like carries no input | n |
| New post card (F4) | The `201` body gives `id`; the card renders unliked with count `0` | No second call to `GET /feed` | n |
| CSRF | `SameSite=Lax` cookie and `POST`-only mutation, no token | AD-008 | y |
| Cache | Every like/unlike answer carries `Cache-Control: no-store` | After logout, Back must not show a stale state | y |
| Testing the script | Server markup and answers are tested in Go; the script's pure logic (flip, undo, count floor) is tested with `node --test` and no DOM library, and the click path gets a manual browser check at the end | Go tests cannot run JS; a DOM test stack is too heavy for ~40 lines | n |

**Open questions:** none - all resolved or logged above. Rows marked `n` are agent defaults for the user to confirm at spec review.

---

## User Stories

### P1: Like and unlike with instant feedback ⭐ MVP

**User Story**: As a signed-in visitor, I want the like to show at once and stay quiet when it works so that liking feels as fast as on a social network.

**Why P1**: It is the only interaction on other people's posts and closes the product loop.

**Acceptance Criteria**:

1. WHEN a visitor with a session asks for `GET /` THEN the web SHALL render each post card with `id="post-{id}"` and a form `id="like-{id}"` holding a `button.like`, the like count from the API, and an empty alert slot with `role="alert"`. <!-- LIKE-01 -->
2. WHILE a post has `liked_by_me` false, the web SHALL render its button with `aria-pressed="false"`, the text `like.add`, and a form posting to `/posts/{id}/like`. <!-- LIKE-02 -->
3. WHILE a post has `liked_by_me` true, the web SHALL render its button with `aria-pressed="true"`, the text `like.remove`, and a form posting to `/posts/{id}/unlike`. <!-- LIKE-03 -->
4. WHEN a client sends `POST /posts/{id}/like` THEN the web SHALL call API `PUT /posts/{id}/like` with the session token as Bearer, and for `POST /posts/{id}/unlike` SHALL call API `DELETE /posts/{id}/like`. <!-- LIKE-04 -->
5. WHEN the API answers `200` and the request has `HX-Request: true` THEN the web SHALL answer `204` with no body. <!-- LIKE-05 -->
6. WHEN the API answers `200` and the request has no `HX-Request` header THEN the web SHALL answer `303` to `/#post-{id}`. <!-- LIKE-06 -->
7. WHEN the visitor clicks the like button with JavaScript on THEN the script SHALL, before the request ends, set `aria-pressed` to the opposite value, swap the button text and the form path to the opposite action, and change the count by +1 (liking) or -1 (unliking, never below 0). <!-- LIKE-07 -->
8. The like form SHALL carry `hx-post` with the same path as its `action`, `hx-swap="none"` and `hx-disabled-elt` on the button, and SHALL also work as a plain `<form method="post">`. <!-- LIKE-08 -->
9. The web SHALL answer every `POST /posts/{id}/like` and `POST /posts/{id}/unlike` with the header `Cache-Control: no-store`. <!-- LIKE-09 -->
10. WHEN the request succeeds with htmx THEN the page SHALL show no message and SHALL NOT replace any element or fetch any other URL. <!-- LIKE-10 -->

**Independent Test**: Against a fake API, post to `/like` and `/unlike` with and without `HX-Request`; check the fake got `PUT` and `DELETE` with the Bearer token and the answers are `204` and `303`. Run the script logic with `node --test` for the flip and the count floor.

---

### P1: Every card has the button ⭐ MVP

**User Story**: As a visitor, I want to like any post I can see so that the button never disappears after I load more or publish.

**Why P1**: A button on the first page only would make the feature look broken.

**Acceptance Criteria**:

1. WHEN htmx loads the next feed page THEN the web SHALL render the like form on every post card of the fragment. <!-- LIKE-11 -->
2. WHEN htmx publishes a post (F4) THEN the web SHALL render its card with the like form, count `0` and `aria-pressed="false"`, using the `id` from the `201` body. <!-- LIKE-12 -->
3. WHEN htmx inserts cards (load more or new post) THEN the script SHALL work on them without a page load. <!-- LIKE-13 -->
4. The layout SHALL load `/static/likes.js` with `defer` from the same origin and the web SHALL NOT use inline script. <!-- LIKE-14 -->

**Independent Test**: Render the first page, a load-more fragment and a created fragment; each card has the form, the right action path and both label texts in `data-` attributes; the layout has the script tag.

---

### P1: Undo when it fails ⭐ MVP

**User Story**: As a visitor, I want the like taken back and a clear message when it fails so that the screen never lies about what was saved.

**Why P1**: An optimistic update without an undo shows likes that do not exist.

**Acceptance Criteria**:

1. IF the request ends with a network error, a timeout, or any `4xx` or `5xx` status except the `401` redirect THEN the script SHALL restore the `aria-pressed` value, the button text, the form path and the count that the card had before the click. <!-- LIKE-15 -->
2. IF the request fails as in LIKE-15 THEN the script SHALL write the catalog text `like.alert.failed` (read from a `data-` attribute) into the alert slot of that post. <!-- LIKE-16 -->
3. WHEN the visitor clicks the like button of a post THEN the script SHALL empty that post's alert slot. <!-- LIKE-17 -->
4. WHILE a like request for a post is in flight, the button SHALL be disabled, and SHALL be enabled again when the request ends. <!-- LIKE-18 -->
5. IF the API answers `401` THEN the web SHALL clear the `session` cookie and answer `303` to `/login` (for htmx, `200` with `HX-Redirect: /login`), and the script SHALL NOT show the failure alert. <!-- LIKE-19 -->
6. IF the API answers any other non-`200` status or the call fails, and the request has `HX-Request: true` THEN the web SHALL answer `503` with no body. <!-- LIKE-20 -->
7. IF the same failure happens and the request has no `HX-Request` header THEN the web SHALL answer the `503` page of FND-24. <!-- LIKE-21 -->
8. IF the API fails THEN the web SHALL NOT show the API `message` to the visitor. <!-- LIKE-22 -->
9. IF `{id}` is not a UUID THEN the web SHALL answer the `404` page and SHALL NOT call the API. <!-- LIKE-23 -->
10. WHEN a request without a session cookie, or with an empty one, reaches `POST /posts/{id}/like` or `/unlike` THEN the web SHALL answer `303` to `/login` and SHALL NOT call the API. <!-- LIKE-24 -->

**Independent Test**: Make the fake API answer `401`, `404`, `500`, and hang; check cookie, status and headers for each, with and without `HX-Request`; post a junk id and see no API call. Run the script logic with `node --test` for restore and alert; check one real failure in a browser at the end.

---

## Edge Cases

- WHEN the visitor likes a post already liked in another tab THEN the web SHALL keep the optimistic state, since the API is idempotent and answers `200`. <!-- covered by LIKE-04, LIKE-05 -->
- WHEN a like fails after an earlier failure alert THEN the web SHALL show one alert, not two. <!-- covered by LIKE-17 -->
- WHEN the count is `0` and the post shows unliked THEN an unlike request SHALL NOT make it negative. <!-- covered by LIKE-07 -->
- IF the author's username or post text holds HTML THEN the web SHALL escape it as the feed already does. <!-- covered by LIKE-01 -->
- IF the visitor clicks twice quickly THEN the web SHALL send one request; the button is disabled in flight by LIKE-18.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
|----------------|-------|-------|--------|
| LIKE-01 | P1: Instant feedback | Design | Verified |
| LIKE-02 | P1: Instant feedback | Design | Verified |
| LIKE-03 | P1: Instant feedback | Design | Verified |
| LIKE-04 | P1: Instant feedback | Design | Verified |
| LIKE-05 | P1: Instant feedback | Design | Verified |
| LIKE-06 | P1: Instant feedback | Design | Verified |
| LIKE-07 | P1: Instant feedback | Design | Verified |
| LIKE-08 | P1: Instant feedback | Design | Verified |
| LIKE-09 | P1: Instant feedback | Design | Verified |
| LIKE-10 | P1: Instant feedback | Design | Verified |
| LIKE-11 | P1: Every card has the button | Design | Verified |
| LIKE-12 | P1: Every card has the button | Design | Verified |
| LIKE-13 | P1: Every card has the button | Design | Verified |
| LIKE-14 | P1: Every card has the button | Design | Verified |
| LIKE-15 | P1: Undo when it fails | Design | Verified |
| LIKE-16 | P1: Undo when it fails | Design | Verified |
| LIKE-17 | P1: Undo when it fails | Design | Verified |
| LIKE-18 | P1: Undo when it fails | Design | Verified (markup); runtime disable pending browser check |
| LIKE-19 | P1: Undo when it fails | Design | Verified |
| LIKE-20 | P1: Undo when it fails | Design | Verified |
| LIKE-21 | P1: Undo when it fails | Design | Verified |
| LIKE-22 | P1: Undo when it fails | Design | Verified |
| LIKE-23 | P1: Undo when it fails | Design | Verified |
| LIKE-24 | P1: Undo when it fails | Design | Verified |

**Coverage:** 24 total, 0 mapped to tasks, 24 unmapped ⚠️

---

## Success Criteria

- [ ] A visitor clicks like and sees the state and count change at once; on success nothing else appears and no request other than the like goes out.
- [ ] On a failing API the button and count return to the state before the click and the alert shows.
- [ ] Buttons work on first-page, load-more and just-published cards.
- [ ] With JavaScript off, the click ends on `/#post-{id}`.
- [ ] `templ generate && go test ./...` and the `node --test` of the script pass from `front-end/`, and `git diff --stat front-end/ui` is empty.

# Web Posts Specification

## Problem Statement

The feed page (F3) only reads. A signed-in visitor cannot publish: the API serves `POST /posts` and the mock `front-end/ui/index.html` already draws the composer, but no route sends the text. This feature adds the post form to the feed page, checks the text before calling the API, shows validation errors next to the field, and puts the new post at the top of the feed without a reload.

## Goals

- [ ] A signed-in visitor types up to 280 characters, clicks "Publicar", and sees the new post first in the feed without a full reload.
- [ ] The form works without JavaScript: the same submit ends in a redirect to `/` where the post is first.
- [ ] Bad text never reaches the API: the web answers with a Portuguese error next to the field and keeps what the visitor typed.
- [ ] Every failure ends somewhere the visitor understands: login (expired session), the form with an alert (API down or rule drift).

## Out of Scope

| Feature | Reason |
|---------|--------|
| Edit post, delete post, post detail page | Not in the roadmap or the API |
| Images, links preview, mentions, hashtags | Not in the API; `text` is the only field |
| Live character counter and enabling the button while typing | Needs client JS; the counter is rendered by the server |
| Draft saving, undo after publish | Not in the roadmap |
| Rate limit handling beyond the generic alert | `429` is treated as any API failure |
| Like button | F5 |
| Dockerfile, compose service, README run steps | F6 |
| Editing `front-end/ui/` files | It stays the visual base |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
|-----------------------|----------------|-----------|------------|
| Requirement ID prefix | `POST-NN` | Matches the roadmap | y |
| Route | `POST /posts` on the web, behind the session guard of F2; the composer lives on `GET /` | One new route; the feed page is where the visitor reads and writes | y |
| Where validation runs | The web validates first (trim, 1 to 280 code points) and calls the API only for valid text; an API `422` becomes a generic alert | Same pattern as `AUTH-03` to `AUTH-07`; Portuguese errors without mapping API messages | y (user chose A) |
| Text sent to the API | `strings.TrimSpace(text)`; inner text, line breaks and tabs untouched | The API trims too and counts code points after trimming | y |
| Length rule | `utf8.RuneCountInString` of the trimmed text, between 1 and 280 | The API counts Unicode code points | y |
| Control and bidi characters | The web does not check them; the API `422` shows the generic alert | The rule is the API's; copying it risks drift | n |
| Success with htmx (`HX-Request: true`) | `201` from the API gives a `200` fragment: the new post `<article>` (inserted at the top of `#feed` with `afterbegin`) plus out-of-band swaps that reset the composer and remove the empty-state message | User chose A: no reload | y (user chose A) |
| Success without htmx | `303` to `/` | Progressive enhancement; the new post is first on the reloaded feed | y |
| New post data | Rendered from the `201` body, with `like_count` 0 and the time `agora` by the F3 rule | No second call to `GET /feed` | n |
| Validation error with htmx | `200` fragment with the composer and its error; headers `HX-Retarget: #composer` and `HX-Reswap: outerHTML`; the typed text stays | htmx does not swap 4xx by default; same trick as the F3 load-more failure | y (user chose `200`) |
| Validation error without htmx | `422` with the full feed page (first page from `GET /feed`) and the composer showing the error and the typed text | Plain HTML needs a whole page; if the feed call fails here the visitor gets the `503` page | n |
| API failure on create (network, `5xx`, `429`, `413`, `415`, `400`, `422`) | htmx: `200` composer fragment with a generic Portuguese alert and the typed text. Without htmx: the `503` page of FND-24, typed text lost | Rare case; keeping text without JS would need a second feed call that is probably failing too | n |
| API `401` on create | Clear the cookie and send the visitor to `/login` (`303`, or `HX-Redirect: /login` for htmx) | Same as the F2 session guard | y |
| Form body cap | 64 KiB; above it the web answers the `413` page | Same as AUTH; the API text cap is far smaller | y |
| Non-form `Content-Type` | Treated as an empty text: `422` with the empty-text error | Same as AUTH | y |
| Double submit | The submit button carries `hx-disabled-elt="this"` while the request is in flight; no server-side dedup | The API has no idempotency key; the attribute stops the common double click | n |
| Counter | The server renders `280` minus the typed length, shown beside the button; no live update | Out of Scope: live counter | n |
| Submit button state | Always enabled (the mock's disabled-until-text needs JS) | Empty text is caught by the web validation | n |
| CSRF | `SameSite=Lax` cookie and a `POST`-only mutation, no token | Decision already taken in the AUTH spec | y |
| Cache | The `GET /` page keeps `Cache-Control: no-store` (FEED-06); POST answers carry it too | After logout, Back must not show posts | y |

**Open questions:** none - all resolved or logged above. Rows marked `n` are agent defaults for the user to confirm at spec review.

---

## User Stories

### P1: Publish a post ⭐ MVP

**User Story**: As a signed-in visitor, I want to write a post and see it at the top of the feed so that I know it was published.

**Why P1**: It is the only write action of the product and it feeds F5 with data to like.

**Acceptance Criteria**:

1. WHEN a visitor with a session asks for `GET /` THEN the web SHALL render, above the feed, the composer of `front-end/ui/index.html`: a form `id="composer"` with a labelled `textarea name="text"`, the counter and the "Publicar" button, with text from the catalog. <!-- POST-01 -->
2. WHEN a client sends `POST /posts` with valid text THEN the web SHALL call `POST /posts` with `{"text": <trimmed text>}` and the session token as Bearer. <!-- POST-02 -->
3. WHEN the API answers `201` and the request has `HX-Request: true` THEN the web SHALL answer `200` with a fragment whose first element is the new post rendered as in the feed (`<article>`, author, `agora`, text, like count `0`). <!-- POST-03 -->
4. WHEN the web answers a successful htmx publish THEN the fragment SHALL also carry out-of-band swaps that replace `#composer` with an empty composer (counter `280`) and remove `#feed-empty` when it exists. <!-- POST-04 -->
5. WHEN the API answers `201` and the request has no `HX-Request` header THEN the web SHALL answer `303` to `/`. <!-- POST-05 -->
6. The composer form SHALL carry `hx-post="/posts"`, `hx-target="#feed"`, `hx-swap="afterbegin"` and `hx-disabled-elt` on the submit button, and SHALL also work as a plain `<form method="post" action="/posts">`. <!-- POST-06 -->
7. The web SHALL answer every `POST /posts` response with the header `Cache-Control: no-store`. <!-- POST-07 -->

**Independent Test**: Against a fake API, post valid text with and without `HX-Request`; see the fragment with the article and the out-of-band swaps, and the `303`; check the fake received the trimmed text and the Bearer token.

---

### P1: Validate before sending ⭐ MVP

**User Story**: As a visitor, I want clear errors next to the text box so that I can fix the post and send it again.

**Why P1**: Without it, the API's English `422` message or a blank post reaches the visitor.

**Acceptance Criteria**:

1. IF the trimmed text is empty THEN the web SHALL NOT call the API and SHALL show the Portuguese error `post.error.empty` next to the field. <!-- POST-08 -->
2. IF the trimmed text has more than 280 code points THEN the web SHALL NOT call the API and SHALL show the Portuguese error `post.error.too_long` next to the field. <!-- POST-09 -->
3. WHEN the trimmed text has exactly 280 code points (counting each emoji or accented letter as one) THEN the web SHALL accept it and call the API. <!-- POST-10 -->
4. IF validation fails and the request has `HX-Request: true` THEN the web SHALL answer `200` with the composer fragment (error shown, typed text kept) and the headers `HX-Retarget: #composer` and `HX-Reswap: outerHTML`. <!-- POST-11 -->
5. IF validation fails and the request has no `HX-Request` header THEN the web SHALL answer `422` with the full feed page, the composer showing the error and the typed text. <!-- POST-12 -->
6. IF the request body is not a form, or has no `text` field, THEN the web SHALL treat the text as empty and apply POST-08. <!-- POST-13 -->
7. The web SHALL render the error text in the element `data-error-for="text"` of the mock, linked to the `textarea` by `aria-describedby`, and SHALL escape the typed text it puts back in the `textarea`. <!-- POST-14 -->

**Independent Test**: Post empty, whitespace-only, 281-character and 280-character texts (one made of emoji); see the error or the API call as each AC says, with no API call on the failures.

---

### P2: Fail without losing the visitor

**User Story**: As a visitor, I want a clear message when publishing fails so that I know whether to retry or sign in again.

**Why P2**: The happy path works without it, but a silent failure makes the visitor think the post went out.

**Acceptance Criteria**:

1. IF the API answers `401` THEN the web SHALL clear the `session` cookie and answer `303` to `/login` (for htmx, `200` with `HX-Redirect: /login`). <!-- POST-15 -->
2. IF the API answers `422`, any other non-`201` status, or the call fails (network error, timeout) and the request has `HX-Request: true` THEN the web SHALL answer `200` with the composer fragment, the typed text kept, a generic Portuguese alert, and the headers `HX-Retarget: #composer` and `HX-Reswap: outerHTML`. <!-- POST-16 -->
3. IF the same failure happens and the request has no `HX-Request` header THEN the web SHALL answer the `503` page of FND-24. <!-- POST-17 -->
4. IF the API answers `422` THEN the web SHALL NOT show the API `message` to the visitor. <!-- POST-18 -->
5. IF the body of `POST /posts` is larger than 64 KiB THEN the web SHALL answer the `413` page and SHALL NOT call the API. <!-- POST-19 -->
6. WHEN a request without a session cookie, or with an empty one, reaches `POST /posts` THEN the web SHALL answer `303` to `/login` and SHALL NOT call the API. <!-- POST-20 -->

**Independent Test**: Make the fake API answer `401`, `422`, `500`, and hang; check the cookie, status, headers and fragment for each, with and without `HX-Request`.

---

## Edge Cases

- WHEN the text has leading or trailing spaces and newlines THEN the web SHALL send it trimmed and keep inner line breaks. <!-- covered by POST-02 -->
- WHEN the first post is published on an empty feed THEN the empty-state message SHALL disappear. <!-- covered by POST-04 -->
- IF the visitor submits twice quickly THEN the web SHALL NOT dedupe; the button is disabled in flight by POST-06.
- IF the text holds `<script>` or other HTML THEN the web SHALL escape it in the new post and in the re-rendered `textarea`. <!-- covered by POST-03, POST-14 -->

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
|----------------|-------|-------|--------|
| POST-01 | P1: Publish a post | - | Pending |
| POST-02 | P1: Publish a post | - | Pending |
| POST-03 | P1: Publish a post | - | Pending |
| POST-04 | P1: Publish a post | - | Pending |
| POST-05 | P1: Publish a post | - | Pending |
| POST-06 | P1: Publish a post | - | Pending |
| POST-07 | P1: Publish a post | - | Pending |
| POST-08 | P1: Validate before sending | - | Pending |
| POST-09 | P1: Validate before sending | - | Pending |
| POST-10 | P1: Validate before sending | - | Pending |
| POST-11 | P1: Validate before sending | - | Pending |
| POST-12 | P1: Validate before sending | - | Pending |
| POST-13 | P1: Validate before sending | - | Pending |
| POST-14 | P1: Validate before sending | - | Pending |
| POST-15 | P2: Fail without losing the visitor | - | Pending |
| POST-16 | P2: Fail without losing the visitor | - | Pending |
| POST-17 | P2: Fail without losing the visitor | - | Pending |
| POST-18 | P2: Fail without losing the visitor | - | Pending |
| POST-19 | P2: Fail without losing the visitor | - | Pending |
| POST-20 | P2: Fail without losing the visitor | - | Pending |

**Coverage:** 20 total, 0 mapped to tasks, 20 unmapped ⚠️

---

## Success Criteria

- [ ] A visitor publishes a post and sees it first in the feed with no full reload, and with JavaScript off ends on `/` with the post first.
- [ ] A fake API receives no call for empty, whitespace-only or 281-character text.
- [ ] `401`, `422`, `5xx` and a hanging API each end in a defined page or fragment, never a blank screen.
- [ ] `templ generate && go test ./...` passes from `front-end/`, and `git diff --stat front-end/ui` is empty.

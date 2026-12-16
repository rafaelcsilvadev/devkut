# Web Auth Specification

## Problem Statement

The web has a layout, an error page and a typed API client (F1), but no way to sign in. Feed, posts and likes (F3-F5) all need to know who the visitor is. This feature adds register, login and logout pages, keeps the API token in an HttpOnly cookie, and gives later features one middleware that sends anonymous visitors to the login page.

## Goals

- [ ] A visitor can register, then log in, then log out, using only the keyboard and Portuguese text.
- [ ] The API token lives only in an HttpOnly cookie; no page, log line or response body shows it.
- [ ] Any later feature protects a route with one wrapper, and an expired or rejected token always ends at `/login`.
- [ ] The login rate limit of the API sees the real browser IP, not the web's IP.

## Out of Scope

| Feature | Reason |
|---------|--------|
| Feed page at `/` and any post or like UI | F3, F4, F5 |
| "Remember me", token refresh, silent re-login | The API has no refresh; the token lasts 24 h (`openapi.yaml`) |
| Password reset, e-mail confirmation, change password or username | The API has no such endpoints |
| `next` parameter that returns the user to the page they wanted | Open-redirect risk; login always goes to `/` |
| OAuth, social login, 2FA | Not in the API |
| CSRF tokens | `SameSite=Lax` plus POST-only mutations is enough for this scope (see Assumptions) |
| Decoding or validating the JWT in the web | The API is the only authority on the token |
| Dockerfile, `TRUST_FORWARDED_FOR` on the back-end compose service | `web-wrap-up` (F6) |
| Editing `front-end/ui/` files | It stays the visual base, as in F1 |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
|-----------------------|----------------|-----------|------------|
| Requirement ID prefix | `AUTH-NN` | Matches the roadmap and the one-hyphen rule of `validate_spec.py` | y |
| Cookie name and attributes | `session`, `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=86400` (24 h, the token life) | Browser drops the cookie when the token dies, so the usual expiry needs no web logic | y |
| `Secure` flag | Set only when `COOKIE_SECURE=true`; default `false` | Local dev runs on plain `http://localhost`, where a `Secure` cookie would be dropped | y |
| CSRF protection | `SameSite=Lax` cookie; every state change is a `POST`; no token in forms | `Lax` blocks cross-site POSTs; adding tokens is a bigger design call for a portfolio | y |
| Where login lands | `303` to `/` | `/` is the feed, built in F3; until then `/` answers `404`. F2 tests use a stub protected route | y |
| Redirect status after a successful POST | `303 See Other` | Browsers turn the next request into `GET`; avoids form resubmission | y |
| Where register lands | `303` to `/login?registered=1`; the login page shows a success message in the toast | The roadmap says register does not log in | y |
| Client-side checks | The web repeats the API field rules (username, e-mail, password) before calling the API | Gives Portuguese per-field errors; the API `message` is English and not for end users | y |
| API `422 validation_failed` after the web passed its own checks | Form-level Portuguese alert, API `message` never shown | Rules drifted or an edge case slipped; show a safe message | y |
| Client IP source | Host part of the TCP peer address of the browser request; any `X-Forwarded-For` sent by the browser is ignored | Trusting the browser header lets anyone dodge the login limit by lying | y |
| Reverse proxy in front of the web | Not supported in F2: behind a proxy the peer is the proxy | Needs a trusted-proxy setting; deferred | y |
| Form body cap | 64 KiB, `413` page above it | Forms carry three short fields; the Go default for POST forms is far larger | y |
| Cookie token check | The web only checks that the cookie exists and is not empty | Only the API can say if a token is valid; a `401` later clears the cookie | y |
| Wrong email vs wrong password | Same Portuguese message and same `401` status | The API hides the difference on purpose | y |
| Logout button placement | F2 ships the `LogoutAction` component; F3 places it in its page | No authenticated page exists in F2 | y |

**Open questions:** none - all resolved or logged above. The four former unconfirmed rows were confirmed by the user.

---

## User Stories

### P1: Register an account ⭐ MVP

**User Story**: As a visitor, I want to create an account so that I can log in.

**Why P1**: Nothing else works without an account.

**Acceptance Criteria**:

1. WHEN a client requests `GET /register` THEN the web SHALL answer `200` with the form of `front-end/ui/register.html` (fields `username`, `email`, `password`, same labels, hints and attributes) rendered in the base layout with text from the catalog. <!-- AUTH-01 -->
2. WHEN a client sends `POST /register` with valid fields and the API answers `201` THEN the web SHALL answer `303` to `/login?registered=1` and SHALL NOT set a cookie. The web SHALL send `username` and `email` trimmed and `password` byte for byte to the API. <!-- AUTH-02 -->
3. IF the trimmed `username` does not match `^[a-zA-Z0-9_]{3,30}$` THEN the web SHALL answer `422`, re-render the form with a Portuguese error next to the username field, and SHALL NOT call the API. <!-- AUTH-03 -->
4. IF the trimmed `email` is empty, longer than 254 characters, or has no `@` followed by a domain with a dot THEN the web SHALL answer `422`, re-render the form with a Portuguese error next to the email field, and SHALL NOT call the API. <!-- AUTH-04 -->
5. IF the `password` is shorter than 8 characters or longer than 72 bytes (UTF-8) THEN the web SHALL answer `422`, re-render the form with a Portuguese error next to the password field, and SHALL NOT call the API. <!-- AUTH-05 -->
6. IF the API answers `409` with code `already_exists` THEN the web SHALL answer `409` and re-render the form with a Portuguese form-level alert (`role="alert"`) saying the username or e-mail is taken. <!-- AUTH-06 -->
7. IF the API answers `422` with code `validation_failed` THEN the web SHALL answer `422` and re-render the form with a generic Portuguese form-level alert, and SHALL NOT show the API `message`. <!-- AUTH-07 -->
8. WHEN the register or login form re-renders after any error THEN the web SHALL keep the submitted `username` and `email` values and SHALL NOT put the `password` in the response. <!-- AUTH-08 -->

**Independent Test**: Against a fake API, post a valid form and see `303` to `/login?registered=1`; post each bad field and see `422` with no API call; make the fake answer `409` and see the alert.

---

### P1: Log in and keep the session ⭐ MVP

**User Story**: As a registered visitor, I want to log in so that the site knows who I am for the next 24 hours.

**Why P1**: Every feed, post and like call needs the token.

**Acceptance Criteria**:

1. WHEN a client requests `GET /login` THEN the web SHALL answer `200` with the form of `front-end/ui/login.html` (fields `email`, `password`, same labels and attributes) rendered in the base layout with text from the catalog. <!-- AUTH-09 -->
2. WHEN a client sends `POST /login` with a non-empty `email` and `password` and the API answers `200` with a token THEN the web SHALL answer `303` to `/`. The web SHALL send `email` trimmed and `password` byte for byte (a whitespace-only password is not empty) to the API. <!-- AUTH-10 -->
3. WHEN the web answers a successful login THEN it SHALL set the cookie `session` to the token with `HttpOnly`, `SameSite=Lax`, `Path=/` and `Max-Age=86400`. <!-- AUTH-11 -->
4. WHERE `COOKIE_SECURE=true` the web SHALL add the `Secure` attribute to the `session` cookie. <!-- AUTH-12 -->
5. IF `email` or `password` is empty after trimming the email THEN the web SHALL answer `422`, re-render the form with a Portuguese error next to each empty field, and SHALL NOT call the API. <!-- AUTH-13 -->
6. IF the API answers `401` with code `invalid_credentials` THEN the web SHALL answer `401`, re-render the form with one Portuguese form-level alert that does not say which field was wrong, and SHALL NOT set a cookie. <!-- AUTH-14 -->
7. WHEN a client requests `GET /login?registered=1` THEN the web SHALL show the Portuguese message "account created" inside the `role="status"` toast element, and SHALL show no toast for any other value of `registered` or when it is absent. <!-- AUTH-15 -->
8. IF the API answers `429` on login or register THEN the web SHALL answer `429` and re-render the form with a Portuguese form-level alert that states the `Retry-After` seconds. <!-- AUTH-16 -->

**Independent Test**: Against a fake API, log in and read `Set-Cookie`; repeat with `COOKIE_SECURE=true`; make the fake answer `401` and `429 Retry-After: 30` and read the alerts.

---

### P1: Log out ⭐ MVP

**User Story**: As a logged-in visitor, I want to log out so that nobody else on this browser acts as me.

**Why P1**: The API has no logout; clearing the cookie is the only way.

**Acceptance Criteria**:

1. WHEN a client sends `POST /logout` THEN the web SHALL answer `303` to `/login` with a `session` cookie of `Max-Age=0`, `Path=/`, `HttpOnly`, whether or not the request had a cookie, and SHALL NOT call the API. <!-- AUTH-17 -->
2. WHEN a client requests `GET /logout` THEN the web SHALL answer `405` and SHALL keep the cookie. <!-- AUTH-18 -->
3. The web SHALL provide a `LogoutAction` component that renders a `POST /logout` form with one `<button type="submit">` (native Enter/Space activation) and a Portuguese accessible name from the catalog. <!-- AUTH-19 -->

**Independent Test**: `curl -X POST /logout` shows the expiring cookie and `303`; `curl /logout` shows `405`; render `LogoutAction` and check the form.

---

### P1: Protect pages ⭐ MVP

**User Story**: As a module author, I want one wrapper that guards a route so that anonymous visitors and dead tokens always end at the login page.

**Why P1**: F3, F4 and F5 depend on it.

**Acceptance Criteria**:

1. WHEN a request reaches a protected route without a `session` cookie, or with an empty one, THEN the web SHALL answer `303` to `/login` and SHALL NOT run the handler. <!-- AUTH-20 -->
2. WHEN such a request carries the header `HX-Request: true` THEN the web SHALL answer `200` with the header `HX-Redirect: /login` instead of `303`. <!-- AUTH-21 -->
3. WHEN a request reaches a protected route with a `session` cookie THEN the web SHALL pass the token to the handler through the request context and SHALL NOT call the API. <!-- AUTH-22 -->
4. WHEN a handler gets an `APIError` with status `401` THEN the web SHALL clear the `session` cookie and redirect to `/login` (`303`, or `200` with `HX-Redirect: /login` for `HX-Request: true`). <!-- AUTH-23 -->
5. WHEN a request with a `session` cookie asks for `GET /login` or `GET /register` THEN the web SHALL answer `303` to `/`. <!-- AUTH-24 -->

**Independent Test**: Mount a stub handler behind the wrapper; hit it with no cookie, an empty cookie, a cookie, and with a stub that returns `401`; check status, headers and cookie.

---

### P1: Real client IP and API timeout ⭐ MVP

**User Story**: As an operator, I want the API to see each visitor's IP and never hang a page so that rate limits are fair and the site stays responsive.

**Why P1**: Without the IP, one visitor locking the login limit locks everyone; the roadmap carries the timeout from FND-23.

**Acceptance Criteria**:

1. WHEN the web calls `POST /auth/login` or `POST /auth/register` THEN it SHALL send `X-Forwarded-For` equal to the host part of the TCP peer address of the browser request. <!-- AUTH-25 -->
2. WHEN the browser request carries its own `X-Forwarded-For` THEN the web SHALL NOT forward that value to the API. <!-- AUTH-26 -->
3. IF the API does not answer a login or register call within 5 seconds THEN the web SHALL answer `503` with the Portuguese page of FND-24; the auth API client SHALL be built with `apiclient.DefaultTimeout`. <!-- AUTH-27 -->

**Independent Test**: A fake API records headers (peer IP present, spoofed header absent) and a fake that sleeps past 5 s makes login answer `503` from the production wiring.

---

### P2: Hardening and accessibility

**User Story**: As a visitor and an operator, I want forms that announce their errors, bounded input and logs free of secrets so that the pages are safe and usable.

**Why P2**: Not needed to log in, but cheap now and expensive after F3-F5 copy the pattern.

**Acceptance Criteria**:

1. IF a `POST` form body is larger than 64 KiB THEN the web SHALL answer `413` with a Portuguese page in the base layout and SHALL NOT call the API. <!-- AUTH-28 -->
2. The web SHALL NOT write the password or the token to logs, error pages or any response body; the token appears only in `Set-Cookie`. <!-- AUTH-29 -->
3. WHEN a form re-renders with a field error THEN the web SHALL set `aria-invalid="true"` on that input and link it to its error text through `aria-describedby`; WHEN it renders a form-level alert THEN the web SHALL use `role="alert"`. <!-- AUTH-30 -->
4. IF `COOKIE_SECURE` is set to a value other than `true` or `false` THEN the web SHALL print the reason and exit with code 1 before listening. <!-- AUTH-31 -->

**Independent Test**: Post a 70 KiB body and see `413`; capture logs during a login and grep for the password and token; render an error form and check the ARIA attributes; start with `COOKIE_SECURE=maybe` and see exit code 1.

---

## Edge Cases

- WHEN `POST /login` or `POST /register` arrives with `Content-Type` other than a form THEN the web SHALL re-render the form with `422` and the field errors of empty fields. <!-- covered by AUTH-13, AUTH-03, AUTH-04, AUTH-05 -->
- WHEN the API is unreachable on any auth call THEN the web SHALL answer `503` (FND-24, unchanged). <!-- covered by FND-24 -->
- WHEN the cookie holds a token the API already rejects THEN the first protected call answers `401` and AUTH-23 clears it. <!-- covered by AUTH-23 -->
- WHEN two login attempts arrive at once THEN each runs on its own and the last cookie set wins. <!-- no shared state in the web; no requirement -->

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
|----------------|-------|-------|--------|
| AUTH-01 | P1: Register | Specify | Verified |
| AUTH-02 | P1: Register | Specify | Verified |
| AUTH-03 | P1: Register | Specify | Verified |
| AUTH-04 | P1: Register | Specify | Verified |
| AUTH-05 | P1: Register | Specify | Verified |
| AUTH-06 | P1: Register | Specify | Verified |
| AUTH-07 | P1: Register | Specify | Verified |
| AUTH-08 | P1: Register | Specify | Verified |
| AUTH-09 | P1: Log in | Specify | Verified |
| AUTH-10 | P1: Log in | Specify | Verified |
| AUTH-11 | P1: Log in | Specify | Verified |
| AUTH-12 | P1: Log in | Specify | Verified |
| AUTH-13 | P1: Log in | Specify | Verified |
| AUTH-14 | P1: Log in | Specify | Verified |
| AUTH-15 | P1: Log in | Specify | Verified |
| AUTH-16 | P1: Log in | Specify | Verified |
| AUTH-17 | P1: Log out | Specify | Verified |
| AUTH-18 | P1: Log out | Specify | Verified |
| AUTH-19 | P1: Log out | Specify | Verified |
| AUTH-20 | P1: Protect pages | Specify | Verified |
| AUTH-21 | P1: Protect pages | Specify | Verified |
| AUTH-22 | P1: Protect pages | Specify | Verified |
| AUTH-23 | P1: Protect pages | Specify | Verified |
| AUTH-24 | P1: Protect pages | Specify | Verified |
| AUTH-25 | P1: Client IP and timeout | Specify | Verified |
| AUTH-26 | P1: Client IP and timeout | Specify | Verified |
| AUTH-27 | P1: Client IP and timeout | Specify | Verified |
| AUTH-28 | P2: Hardening | Specify | Verified |
| AUTH-29 | P2: Hardening | Specify | Verified |
| AUTH-30 | P2: Hardening | Specify | Verified |
| AUTH-31 | P2: Hardening | Specify | Verified |

**Coverage:** 31 total, 31 mapped to tasks, 31 verified (see validation.md).

---

## Success Criteria

- [ ] A visitor can register, log in, and log out against a fake API using only the keyboard.
- [ ] `Set-Cookie` of a login carries `HttpOnly`, `SameSite=Lax`, `Path=/`, `Max-Age=86400`; the token appears nowhere else.
- [ ] A stub route behind the protect wrapper redirects anonymous requests to `/login`, for plain and htmx requests.
- [ ] A fake API sees the browser IP in `X-Forwarded-For` and never a spoofed one.
- [ ] `templ generate && go test ./...` passes from `front-end/`, and `git diff --stat front-end/ui` is empty.

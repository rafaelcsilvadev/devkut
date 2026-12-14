# QA Hardening Specification

Lives in `back-end/`.

## Problem Statement

A black-box QA sweep (about 200 requests across every endpoint, 2026-12-14, against the compose dev stack) found no crash, no authentication bypass and no data leak, but five gaps that earlier hardening specs left open: login guessing is throttled only per email and IP pair, so one IP can spray a single password over many emails; JSON endpoints accept any `Content-Type`; posts made only of invisible or replacement characters are accepted; request headers have no practical size cap; and a malformed query string is silently ignored. Each is cheap to exploit or to confuse a client with, and each is cheap to close.

## Goals

- [ ] One client IP cannot attempt more than 30 logins per minute, whatever the emails.
- [ ] A cross-site "simple" request (form post, `text/plain`) can no longer reach a JSON endpoint.
- [ ] Every stored post shows at least one visible character and never contains a replacement character produced by bad encoding.
- [ ] An oversized header block is rejected before routing.
- [ ] A malformed query string on `/feed` is rejected instead of being half-applied.

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Login and email-case/space tolerance (`E@X.COM`, `" e@x.com "` log in) | Intended: registration already treats email case-insensitively; no risk |
| Duplicate JSON keys, case-insensitive field names, string-typed `exp` accepted by the JWT library | Behavior of `encoding/json` and `golang-jwt`; not exploitable without the signing secret |
| 405 vs 401 for wrong methods on public routes | Deny-by-default 401 is intentional; it does not reveal which routes exist |
| Slowloris and lying `Content-Length` | Already bounded by `http-hardening` timeouts (5 s header, 10 s body); verified in the sweep |
| Unknown query parameters such as `?limit=` | Ignored on purpose; the feed has a fixed page size |
| A global per-email cap against guessing spread over many IPs | Already declined in `http-hardening` |
| Account lockout, CAPTCHA, distributed limiter | Same reasons as `http-hardening` |
| Blocking the Unicode "format" characters (zero-width joiner and similar) inside a post | Needed by emoji sequences and several scripts; only an all-invisible post is rejected |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Per-IP login limit | 30 `POST /auth/login` requests per fixed 60 s window per client IP, counting every request, in a second limiter next to the existing email+IP one | 3x the per-pair allowance so a shared NAT with a few users is not hurt; stops spraying at 30 emails per minute per IP | n |
| Per-IP limit behind the front-end | The 30/min key is the client IP resolved by the existing `ClientIP` rule. Without `TRUST_FORWARDED_FOR=true` and a front-end that forwards the real IP, every user shares the front-end's IP and the cap becomes global for the whole site | Same dependency `http-hardening` recorded for the email+IP key; the deployment note must say so | n |
| Order of the two login limiters | Per-IP check first, then the email+IP check; a request rejected by either costs no hash and no database query | Cheapest rejection first | n |
| Content-Type rule | A request whose media type (parameters such as `charset` ignored, case-insensitive) is not `application/json` gets 415, code `unsupported_media_type` | Browsers cannot send `application/json` cross-site without a CORS preflight, which `http-hardening` restricts to localhost | n |
| Content-Type scope | Checked on the three routes that read a JSON body: `POST /auth/register`, `POST /auth/login`, `POST /posts`. The check runs before the body is decoded and before any hash or database work. `PUT` and `DELETE` like routes have no body and are not checked | Only body-reading routes can be tricked | n |
| Content-Type vs oversized body | A wrong Content-Type with a body over 1 MiB answers 413 (the size limit sits in the outer middleware and wins) | Existing ordering from `http-hardening` | n |
| Replacement character | Any post text containing U+FFFD is rejected with 422 `validation_failed`, message `text contains invalid characters`. The JSON decoder turns invalid UTF-8 bytes and lone surrogate escapes into U+FFFD, so this is the only place the bad encoding is visible. A user who types a literal U+FFFD is rejected too | Rare in real text; blocks all bad-encoding cases with one rule | n |
| Visible character rule | After the existing trim, the text must contain at least one rune that is neither whitespace nor in Unicode category Cf (format, such as U+200B, U+FEFF) nor in category Cc. Otherwise 422 `validation_failed`, message `text must contain a visible character` | Rejects invisible-only posts without banning zero-width joiners inside emoji sequences | n |
| Header size cap | `MaxHeaderBytes` = 16,384 (16 KiB) on the HTTP server. Go adds 4,096 bytes of read slop (`net/http/server.go`, `initialReadLimitSize`), so the effective cutoff for request line plus headers is 20,480 bytes; above it Go answers 431 `Request Header Fields Too Large` | Largest legitimate header block is a bearer token of about 250 bytes plus browser headers, well under 16 KiB | n |
| Malformed query string | `GET /feed` parses the raw query with strict parsing; a parse error (such as `%zz`) answers 400, code `bad_request`, message `malformed request`. Valid but unknown parameters are still ignored | Matches how a bad body is treated | n |
| Placement of the query check | Done in the feed controller, not as global middleware | Only `/feed` reads query parameters | n |

**Open questions:** none - every decision above is logged with a default. All rows are unconfirmed until the maintainer approves the spec.

---

## User Stories

### P1: Per-IP login cap ⭐ MVP

**User Story**: As the maintainer, I want login attempts capped per client IP so that one source cannot spray a password across many accounts.

**Why P1**: The only finding with a direct account-takeover path (40 distinct emails from one IP returned 401 with no 429).

**Acceptance Criteria**:

1. IF more than 30 `POST /auth/login` requests arrive from the same client IP in one fixed 60 s window, whatever the emails, THEN the system SHALL respond 429 with error code `rate_limited` and a `Retry-After` header to the 31st and later requests of that window.
2. WHEN a request is rejected by the per-IP login limit THEN the system SHALL NOT compute or compare any password hash and SHALL NOT query the database for it.
3. WHEN a new fixed window starts THEN the system SHALL accept login requests from that IP again.
4. The system SHALL keep the existing 10-per-minute email+IP login limit, so the per-IP limit never raises the allowance of one pair.
5. WHEN a request is rejected by the per-IP login limit THEN the system SHALL log one warn-level line named `rate_limited` with `request_id`, route and client IP, and without email, password or token.
6. The system SHALL evict per-IP limiter entries whose window has expired.

**Independent Test**: Send 31 logins from one IP, each with a different email, and see the 31st return 429 with `Retry-After`; wait for the window and see a login processed again.

---

### P2: JSON-only request bodies

**User Story**: As the maintainer, I want JSON routes to refuse other content types so that a cross-site form or `text/plain` request cannot trigger them.

**Why P2**: Closes the CSRF-style simple request on `register` and `login`; posts are already protected by the bearer header.

**Acceptance Criteria**:

1. IF a request to `POST /auth/register`, `POST /auth/login` or `POST /posts` has a media type other than `application/json` THEN the system SHALL respond 415 with error code `unsupported_media_type` and SHALL NOT decode the body.
2. IF those requests have no `Content-Type` header THEN the system SHALL respond 415 with error code `unsupported_media_type`.
3. WHEN the media type is `application/json` in any letter case, with or without parameters such as `; charset=utf-8`, THEN the system SHALL process the request as before.
4. WHEN a request is rejected with 415 THEN the system SHALL NOT compute any password hash and SHALL NOT query the database for it.
5. IF a request carries a malformed `Content-Type` value THEN the system SHALL respond 415 with error code `unsupported_media_type`.

**Independent Test**: `curl -X POST /auth/login -H 'Content-Type: text/plain' -d '{...}'` returns 415; the same with `application/json; charset=utf-8` is processed.

---

### P2: Posts with visible, valid text

**User Story**: As a reader, I want every post to show something readable so that the feed is not filled with blank or garbled entries.

**Why P2**: Closes empty-looking posts and bad-encoding storage; no security impact beyond spam.

**Acceptance Criteria**:

1. IF the post text contains U+FFFD THEN the system SHALL respond 422 with error code `validation_failed`, message `text contains invalid characters`, and SHALL NOT store a post.
2. IF the post text, after trimming, has no rune that is outside whitespace, Unicode category Cf and category Cc THEN the system SHALL respond 422 with error code `validation_failed`, message `text must contain a visible character`, and SHALL NOT store a post.
3. WHEN the text mixes a visible character with format characters (for example an emoji joined by U+200D, or `a` followed by U+200B) THEN the system SHALL accept it as before.
4. WHEN the text is 280 characters long and every character is visible THEN the system SHALL accept it, and SHALL reject 281 with the existing length message.
5. The system SHALL keep the existing rules for empty, whitespace-only and control-character text.

**Independent Test**: POST `{"text":"​​"}` and `{"text":"\ud800"}` and get 422 each; POST `{"text":"👨‍👩‍👧"}` and get 201.

---

### P3: Header size cap

**User Story**: As the maintainer, I want a small cap on request headers so that header floods cost little memory.

**Why P3**: Go's default is 1 MiB per request; the cap is cheap defense in depth.

**Acceptance Criteria**:

1. IF the request line and headers together exceed 20,480 bytes (`MaxHeaderBytes` 16,384 plus Go's 4,096-byte read slop) THEN the system SHALL respond 431 and SHALL NOT route the request.
2. WHEN the request line and headers total 16,384 bytes or fewer THEN the system SHALL process the request as before.
3. The system SHALL set `MaxHeaderBytes` to 16,384 on the HTTP server.
4. The system SHALL apply the cap to every route, including `/healthz`.

**Independent Test**: Send `GET /healthz` with a 24 KiB header and get 431; send a normal request and get 200.

---

### P3: Strict query parsing on the feed

**User Story**: As a client developer, I want a malformed query string rejected so that a typo does not silently return an unfiltered feed.

**Why P3**: Prevents silent surprises; the cursor itself is already validated.

**Acceptance Criteria**:

1. IF the `GET /feed` query string cannot be parsed (for example `?cursor=%zz`) THEN the system SHALL respond 400 with error code `bad_request` and SHALL NOT query the database.
2. WHEN the query string parses and contains unknown parameters THEN the system SHALL ignore them and process the request as before.
3. WHEN the query string is absent or the `cursor` value is empty THEN the system SHALL return the first page as before.
4. The system SHALL keep responding 400 `invalid_cursor` for a parseable but invalid cursor.

**Independent Test**: `GET /feed?cursor=%zz` returns 400 `bad_request`; `GET /feed?x=1` returns 200.

---

## Edge Cases

- IF the per-IP limit and the email+IP limit would both reject a login THEN the system SHALL answer one 429, and SHALL NOT consult the email+IP limiter once the per-IP limiter has rejected.
- IF `X-Forwarded-For` is untrusted (`TRUST_FORWARDED_FOR` unset) THEN the system SHALL key the per-IP limit on the `RemoteAddr` host, so spoofed headers cannot change the key.
- IF a login request has a wrong Content-Type and the IP is already over the per-IP limit THEN the system SHALL answer 415 first, because the content-type check runs before throttling and costs no limiter slot.
- IF a post text is exactly one visible character followed by 279 zero-width characters THEN the system SHALL accept it (280 characters, one visible).
- IF the header cap is exceeded on a connection THEN the system SHALL close that connection after the 431.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| QAH-01 | P1: Per-IP login cap (AC 1-4, 6) | T4, T5, T9 | In progress |
| QAH-02 | P1: Per-IP login cap (AC 5) | T4 | Pending |
| QAH-03 | P2: JSON-only bodies (AC 1-2, 5) | T1, T3, T9 | Pending |
| QAH-04 | P2: JSON-only bodies (AC 3-4) | T2, T3 | Pending |
| QAH-05 | P2: Visible text (AC 1, 5) | T6 | Pending |
| QAH-06 | P2: Visible text (AC 2-4) | T6 | Pending |
| QAH-07 | P3: Header size cap (AC 1-4) | T8, T9 | Pending |
| QAH-08 | P3: Strict query parsing | T7 | Pending |

**Coverage:** 8 total, 8 mapped to tasks, 0 unmapped ✅

---

## Success Criteria

- [ ] 31 logins from one IP with 31 different emails produce 30 responses of 401 and a 429 on the 31st, proven by a test with a fake hasher and repository that fail if called after the cap.
- [ ] `text/plain` and missing `Content-Type` return 415 on all three JSON routes, with a test per route.
- [ ] `​`-only text, `\ud800` and raw `\xff` bytes return 422 and a valid emoji ZWJ sequence returns 201.
- [ ] A 24 KiB header returns 431 and a normal request is unaffected.
- [ ] `?cursor=%zz` returns 400 `bad_request`.
- [ ] The existing suite passes unchanged except for tests that sent JSON without a `Content-Type`.

# Input Hardening Specification

Lives in `back-end/`.

## Problem Statement

Some client input passes the Go-side validation but breaks later, or is accepted when it should not be. A post containing a NUL byte is rejected by PostgreSQL (`text` cannot hold `\x00`) and is suspected to surface as a 500. A feed cursor with year `0000` parses in Go but PostgreSQL has no year 0, so it is suspected to surface as a 500. Post text accepts control and bidirectional override characters that enable visual spoofing. Emails are unbounded and accept domains without a dot. A client-controlled 5xx or a spoofed display is a bug and an abuse lever.

The two suspected 500s are unverified. Each must first fail as a red test before any fix (see Assumptions).

## Goals

- [ ] Malformed client input on these routes always yields a 4xx with the standard error body, never a 5xx.
- [ ] Post text cannot contain characters that spoof or corrupt display.
- [ ] Email and cursor inputs have explicit bounds.

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Output escaping (HTML, XSS) | The back-end returns JSON; escaping is the front-end template's job |
| `DisallowUnknownFields` on JSON bodies | Structs are narrow, so extra fields are ignored harmlessly; avoids coupling to front-end payloads |
| Email ownership verification | Already out of scope in `auth` |
| Common-password and breach lists | Time budget; length rules already enforced |
| Username rules | Already restricted to ASCII `[a-zA-Z0-9_]`, so no homoglyph or bidi risk |
| Unicode normalization (NFC) of post text | Display concern, not a safety one |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Suspected 500s | Treat the NUL and year-0000 cases as hypotheses: write the failing test first and record the observed status before fixing | Project rule "see red first"; the spec ACs hold either way | y |
| Allowed control characters in post text | `\t`, `\n`, `\r` only; every other Unicode category `Cc` character is rejected | Browsers submit textarea newlines as CRLF, so `\r` must pass | y |
| Bidi characters rejected in post text | U+202A-U+202E and U+2066-U+2069 | These reorder or override display direction; the rest of category `Cf` is left alone | y |
| Zero-width joiner and variation selectors | Allowed (U+200D, U+FE0F) | Required for emoji sequences; blocking all of `Cf` would break emoji | y |
| Validation error shape | 422, code `validation_failed`, as in `auth` and `posts` | One predictable shape | y |
| Email length limit | 254 characters, counted as bytes of the normalized address | RFC 5321 path limit | y |
| Email domain rule | The part after `@` must contain at least one `.` | Rejects `a@b` and `user@localhost`; pragmatic, not full RFC | y |
| Cursor size limit | 256 characters of the encoded string | A valid cursor is about 60 characters; bound stops large inputs reaching base64 decode | y |
| Cursor year | Year must be between 0001 and 9999 | Go parses `0000`; PostgreSQL rejects year 0 | y |
| Login with password over 72 bytes | 401 `invalid_credentials`, same body as a wrong password | Login must not reveal the length limit nor differ from other failures | y |

**Open questions:** none - all resolved or logged above. All rows confirmed by the maintainer on 2026-12-13.

---

## User Stories

### P1: Safe post text ⭐ MVP

**User Story**: As a user, I want the post endpoint to reject text that cannot be stored or that spoofs display, so that the API never answers 5xx for bad text and the feed cannot be visually forged.

**Why P1**: The NUL case is a probable client-triggerable 500; the bidi case is a spoofing vector in a public feed.

**Acceptance Criteria**:

1. IF the post text contains a NUL character (U+0000) THEN the system SHALL respond 422 with error code `validation_failed` and store nothing.
2. IF the post text contains a control character other than `\t`, `\n` or `\r` THEN the system SHALL respond 422 with error code `validation_failed` and store nothing.
3. IF the post text contains any of U+202A-U+202E or U+2066-U+2069 THEN the system SHALL respond 422 with error code `validation_failed` and store nothing.
4. WHEN the post text contains U+200D or U+FE0F inside an emoji sequence THEN the system SHALL accept it and store it unchanged.
5. WHEN the post text contains `\n` or `\r\n` between characters THEN the system SHALL accept it and store it unchanged.

**Independent Test**: POST `{"text":"a\u0000b"}` and get 422; POST a family emoji with joiners and get 201 with identical text.

---

### P1: Bounded cursor ⭐ MVP

**User Story**: As a client, I want a bad feed cursor to always give a clean 400, so that a forged cursor can never cause a 5xx.

**Why P1**: The cursor is opaque but forgeable by anyone; year 0000 is a suspected 500.

**Acceptance Criteria**:

1. IF the cursor timestamp has year 0000 THEN the system SHALL respond 400 with error code `invalid_cursor`.
2. IF the cursor string is longer than 256 characters THEN the system SHALL respond 400 with error code `invalid_cursor` without decoding it.
3. WHEN the cursor is one the service issued THEN the system SHALL accept it and return the next page as before.

**Independent Test**: Build a base64url cursor `0000-01-01T00:00:00Z|<uuid>` and call GET `/feed?cursor=...`; expect 400 `invalid_cursor`.

---

### P2: Bounded email

**User Story**: As the maintainer, I want email length and shape bounded, so that storage and lookups are bounded and obviously invalid addresses are refused.

**Why P2**: Low severity; closes unbounded input and a weak validator.

**Acceptance Criteria**:

1. IF the normalized email is longer than 254 bytes THEN the system SHALL respond 422 with error code `validation_failed` on register.
2. IF the domain part of the email contains no `.` THEN the system SHALL respond 422 with error code `validation_failed` on register.
3. WHEN the email is within bounds and has a dotted domain THEN the system SHALL accept it as before.

**Independent Test**: Register `a@b` and a 300-character email and expect 422 for both.

---

### P3: Uniform login failure for long passwords

**User Story**: As the maintainer, I want login to treat an over-long password like any wrong password, so that the failure is indistinguishable.

**Why P3**: Closes a small oracle on the 72-byte bcrypt limit; behavior may already be correct.

**Acceptance Criteria**:

1. WHEN a login password is longer than 72 bytes THEN the system SHALL respond 401 with error code `invalid_credentials` and the same body as a wrong password.
2. WHEN a login password is longer than 72 bytes THEN the system SHALL NOT respond 5xx.

**Independent Test**: Log in with a 100-byte password for a known and an unknown email; both return identical 401 bodies.

---

## Edge Cases

- IF the post text is only whitespace plus a NUL THEN the system SHALL respond 422, not a different error per check order.
- IF the cursor contains a valid timestamp of year 9999 THEN the system SHALL accept it and return an empty or valid page without a 5xx.
- IF the email has uppercase letters THEN the system SHALL lowercase it first, then apply the length and domain rules to the normalized value.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| INP-01 | P1: Safe post text (AC 1-2) | - | Implemented |
| INP-02 | P1: Safe post text (AC 3-4) | - | Implemented |
| INP-03 | P1: Safe post text (AC 5) | - | Implemented |
| INP-04 | P1: Bounded cursor (AC 1, 3) | - | Implemented |
| INP-05 | P1: Bounded cursor (AC 2) | - | Implemented |
| INP-06 | P2: Bounded email (AC 1-3) | - | Implemented |
| INP-07 | P3: Long login password | - | Implemented |

**Coverage:** 7 total, 0 mapped to tasks, 7 unmapped ⚠️

---

## Success Criteria

- [ ] Each suspected 500 has a red test that records the observed status before the fix.
- [ ] No route in scope returns 5xx for any input in this spec.
- [ ] Emoji and CRLF posts still round-trip unchanged.

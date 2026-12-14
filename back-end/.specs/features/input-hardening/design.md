# Input Hardening Design

**Spec**: `.specs/features/input-hardening/spec.md`
**Status**: Approved (spec approved 2026-12-13; design inline, no architectural fork)

---

## Architecture Overview

No new layer or package. Each rule lands in the existing service that already owns the validation, so controllers keep mapping `apperr` to HTTP unchanged. Every rejection reuses `apperr.Validation` (422 `validation_failed`) or `apperr.ErrInvalidCursor` (400 `invalid_cursor`).

```mermaid
graph TD
    P[POST /posts] --> PC[PostController.Create] --> PS[PostService.Create]
    PS --> VT[validatePostText: length, NUL, controls, bidi]
    F[GET /feed?cursor=] --> PC2[PostController.Feed] --> PS2[PostService.Feed] --> DC[DecodeCursor: length, base64, year]
    R[POST /auth/register] --> AS[AuthService.Register] --> VE[validEmail: length, dotted domain]
    L[POST /auth/login] --> AL[AuthService.Login] --> H[bcryptHasher.Compare: >72 bytes never matches]
```

## Code Reuse Analysis

### Existing Components to Leverage

| Component | Location | How to Use |
| --------- | -------- | ---------- |
| `apperr.Validation`, `apperr.ErrInvalidCursor` | `src/shared/apperr/apperr.go:25-42` | Return for every new rejection; no new error kinds |
| `PostService.Create` text check | `src/modules/posts/service/post.go:38-42` | Extend the check after `TrimSpace` and rune count |
| `DecodeCursor` | `src/modules/posts/service/cursor.go:26` | Add length and year guards around the existing parse |
| `validEmail` | `src/modules/auth/service/auth.go:121` | Add length and domain rules; the caller already lowercases first |
| `bcryptHasher.Compare` | `src/modules/auth/security/hasher.go:32` | Early `false` for passwords over 72 bytes |
| `testdb.URL` | `tests/testdb/testdb.go` | Real PostgreSQL for the red tests through the full app |

### Integration Points

| System | Integration Method |
| ------ | ------------------ |
| PostgreSQL `posts.text` | Rejects `\x00`; the service must stop it first (INP-01) |
| PostgreSQL `timestamptz` | Has no year 0; the cursor guard stops it first (INP-04) |

---

## Components

### validatePostText (`src/modules/posts/service/post.go`)

- **Purpose**: Reject text the database cannot store or that spoofs display.
- **Interfaces**: `validatePostText(text string) error` - returns `apperr.Validation("text contains invalid characters")` or nil. Unexported; called from `Create` after the length check.
- **Rules**: reject any rune `r` where `unicode.IsControl(r)` and `r` is not `\t`, `\n`, `\r` (covers NUL and C1 controls); reject runes in `U+202A-U+202E` and `U+2066-U+2069`. U+200D and U+FE0F are never inspected, so emoji sequences pass.
- **Reuses**: existing `Create` flow; message mirrors the existing validation style.

### Cursor guards (`src/modules/posts/service/cursor.go`)

- **Interfaces**: `DecodeCursor(s string)` unchanged signature. New first check `len(s) > maxCursorLength (256)`; new check after parse `createdAt.Year() < 1`.
- **Why Year()**: `time.Parse(RFC3339Nano)` accepts `0000`; its `Year()` is 0. Years above 9999 cannot be written in RFC 3339, so only the lower bound needs a guard.

### Email rules (`src/modules/auth/service/auth.go`)

- **Interfaces**: `validEmail(email string) bool` gains `len(email) <= 254` and `strings.Contains(domain, ".")` where `domain` is the part after the last `@` of the parsed address.

### Long-password guard (`src/modules/auth/security/hasher.go`)

- **Interfaces**: `Compare(hash, password string) bool` returns `false` immediately when `len(password) > 72`. Applies to the real hash and to the dummy hash alike, so known and unknown emails take the same fast path.
- **Conditional**: `x/crypto` behavior on over-long compare input is unverified. The task writes the characterization test first; the guard is added only if that test is red.

## Data Models

None. No migration. The database `CHECK (char_length(text) BETWEEN 1 AND 280)` stays as the second line of defense.

## Error Handling Strategy

| Error Scenario | Handling | User Impact |
| -------------- | -------- | ----------- |
| NUL, control or bidi char in post text | `apperr.Validation` | 422 `validation_failed`, nothing stored |
| Cursor over 256 chars or year 0000 | `apperr.ErrInvalidCursor` | 400 `invalid_cursor` |
| Email over 254 bytes or no dot in domain | `apperr.Validation("email is not valid")` | 422 `validation_failed` |
| Login password over 72 bytes | `Compare` false, then `ErrInvalidCredentials` | 401 `invalid_credentials`, same body |

## Risks & Concerns

| Concern | Location (file:line) | Impact | Mitigation |
| ------- | -------------------- | ------ | ---------- |
| NUL in post text probably reaches PostgreSQL and returns 500 | `src/modules/posts/service/post.go:38` | Client-triggered 5xx | T1 writes the failing test against real PostgreSQL first and records the observed status |
| Year 0000 cursor probably returns 500 | `src/modules/posts/service/cursor.go:36` | Client-triggered 5xx | T2 red test first |
| Rune loop runs on up to 280 runes after the length check | `post.go:38` | None | Length is checked before the content loop, so work is bounded |
| Body size is not limited yet | `src/shared/httpx/response.go:36` | Large text reaches `RuneCountInString` | Closed by `http-hardening` HTTP-01; this feature does not depend on it |
| `bcrypt.CompareHashAndPassword` behavior above 72 bytes unverified | `src/modules/auth/security/hasher.go:32` | Possible 5xx or timing difference | Characterization test first; guard only if red |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Where rules live | Services and the hasher, not controllers | Rules are business validation; controllers stay thin (AD-002) |
| Control-char test | `unicode.IsControl` minus `\t\n\r` | Stdlib, covers NUL and C1; no custom tables |
| Bidi set | Explicit ranges, not all of category `Cf` | `Cf` contains U+200D and U+FE0F, which emoji need |
| Error message for text | One generic message | Do not teach an attacker which character class tripped |

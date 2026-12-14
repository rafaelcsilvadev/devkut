# Input Hardening Validation

**Date**: 2026-12-14
**Spec**: `.specs/features/input-hardening/spec.md`
**Diff range**: 3887415..HEAD (534577d), limited to `back-end/src` and `back-end/tests`; feature commits 5e4db77, b402dc0, a8a2cd5, 534577d
**Verifier**: independent sub-agent (author != verifier)

## Validation: PASS

**Result**: PASS. The 4 gaps from the first pass are closed (see Gap Closure); only test-code and spec-bookkeeping changes were made after the first pass.

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | Done | post text guard; commit 5e4db77 |
| T2 | Done | cursor bounds; commit b402dc0 |
| T3 | Done | email bounds; commit a8a2cd5 |
| T4 | Done | long-password guard; commit 534577d |

## Gate

`go build ./... && go vet ./... && gofmt -l . && go test -count=1 ./...`: exit 0, all packages ok (tests/app against real PostgreSQL via Docker included), 0 failed.

---

## Spec-Anchored Acceptance Criteria

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| INP-01 post AC1: NUL | 422 `validation_failed`, nothing stored | `tests/app/input_hardening_test.go:35` `code != 422`; `:43` `e.Error.Code != "validation_failed"`; `tests/modules/posts/service/post_create_test.go:138` NUL case, `:152-158` `assertValidationFailed` + `assertNothingCreated` | PASS |
| INP-01 post AC2: other controls | 422, nothing stored | `post_create_test.go:139-141` U+0001, U+007F, U+0085; `:142` whitespace plus NUL (edge case) | PASS |
| INP-02 post AC3: bidi U+202A-202E, U+2066-2069 | 422, nothing stored | `post_create_test.go:143-151` all 9 code points, asserted at `:155-156` | PASS |
| INP-02 post AC4: ZWJ/VS16 accepted unchanged | 201 and text unchanged | `post_create_test.go:181-192` `view.Text != text` (literal U+200D and U+FE0F present in the string); real PostgreSQL round trip `tests/app/wiring_roundtrip_test.go:37` `page.Posts[0].Text != text` | PASS |
| INP-03 post AC5: `\n`, `\r\n` accepted unchanged | accepted, unchanged | `post_create_test.go:166-177` `view.Text != text` with tab, LF, CRLF; real PostgreSQL round trip `tests/app/wiring_roundtrip_test.go:37` (text contains `\r\n`) | PASS |
| INP-04 cursor AC1: year 0000 | 400 `invalid_cursor` | `tests/app/input_hardening_test.go:60` `code != 400`; `:68` code `invalid_cursor`; unit `tests/modules/posts/service/cursor_test.go:87-92` `errors.Is(err, ErrInvalidCursor)` | PASS |
| INP-04 cursor AC3: issued cursor accepted | next page as before | `cursor_test.go:19` round trip (pre-existing); `:94-103` year 9999 accepted; `tests/app/input_hardening_test.go:79` `code != 200` | PASS |
| INP-05 cursor AC2: over 256 chars | 400 `invalid_cursor`, no decode | `cursor_test.go:115-135` 256 accepted; 258, 259, 260 (valid base64) each rejected with `ErrInvalidCursor` (`:131`); HTTP `tests/modules/posts/controller/post_test.go:243` `rec.Code != 400` and `:246` code `invalid_cursor` for a 257-character cursor | PASS |
| INP-06 email AC1: over 254 bytes | 422 `validation_failed` | `tests/modules/auth/service/register_test.go:260-261` 254 ok, 255 rejected; `assertValidation` at `:290`; HTTP `tests/modules/auth/controller/auth_test.go:105` 255-byte email, `:111` `rec.Code != 422` | PASS |
| INP-06 email AC2: dotless domain | 422 | `register_test.go:262-263` `a@b`, `user@localhost`; HTTP `auth_test.go:104` `user@localhost`, `:111` `rec.Code != 422` | PASS |
| INP-06 email AC3: in-bounds accepted; edge: lowercase first | accepted, lowercased | `register_test.go:264-265` `user.Email != tt.want` (`USER@Example.COM` becomes `user@example.com`) | PASS |
| INP-07 login AC1: 401 same body | 401 `invalid_credentials`, identical body | `tests/modules/auth/controller/long_password_test.go:35,38,42`; hasher `tests/modules/auth/security/hasher_test.go:64` `h.Compare(hash, prefix+"b")` must be false; controller `long_password_test.go:41` 73-byte login against a registered 72-byte password must be 401 | PASS |
| INP-07 login AC2: never 5xx | not 5xx | `long_password_test.go:35` status exactly 401 | PASS |

**Status**: all 7 requirements covered with file:line evidence; no uncovered AC. Spec-precision gaps: none flagged (all outcomes are precise).

## Discrimination Sensor

Isolated `git worktree` in scratchpad, discarded; real-tree `git status --porcelain` identical to baseline (clean) before and after.

| # | File | Mutation | Result |
| - | ---- | -------- | ------ |
| M1 | `src/modules/auth/security/hasher.go` | remove `>72` guard | Killed by `TestCompareRejectsPasswordOverBcryptLimit` |
| M1b | same | same, run only controller tests | SURVIVED in the first pass; killed after the Gap 2 fix by `TestLoginWithPasswordOneByteOverLimitIs401` (`status = 200, want 401`) |
| M2 | `src/modules/posts/service/post.go` | drop U+2066-2069 range | Killed (`TestCreateRejectsUnsafeCharacters/U+2066..`) |
| M2b | same | drop U+202A-202E range | Killed |
| M3 | `src/modules/posts/service/cursor.go` | drop year<1 check | Killed (unit `TestDecodeCursorRejectsYearZero`, app `TestFeedWithYearZeroCursorIsRejectedAs400`) |
| M4 | `src/modules/auth/service/auth.go` | drop dot-domain check | Killed |
| M5 / M5b | same | limit 254 to 255 / 253 | Killed both |
| M6b | `cursor.go` | limit 256 to 255 | Killed |
| M6c | `cursor.go` | remove length guard | Killed |
| M6 | `cursor.go` | limit 256 to 258 | SURVIVED in the first pass; the 258-character rejection case added for Gap 1 now fails this mutant |
| M7/M7b | `post.go` | remove `IsControl` check | Killed (M7 by compile error; M7b by build failure of unused import, treat as weak); M7c (NUL exempted) killed by NUL cases |
| M8 / M9 | `post.go` | reject `\r` / reject `\t` | Killed (`TestCreateAcceptsTabAndNewlines`) |
| M10 / M10b | `post.go` | skip `validatePostText` | Killed (unit and app NUL test) |

17 mutations injected; first pass 15 killed, 2 survived. M1b was re-run by hand after the gap fixes and killed; M6 follows from the new 258 case (not re-run).

## Gap Closure

All four first-pass gaps are closed. Gate after the fixes: `go vet ./... && go test -count=1 ./...` exit 0, all packages ok.

1. Cursor bound pinned: `tests/modules/posts/service/cursor_test.go:126-135` rejects valid cursors of 258, 259 and 260 characters. (257 cannot be valid base64url.)
2. 72-byte guard now discriminated at controller level: `tests/modules/auth/controller/long_password_test.go:34-49`. With the guard removed it fails with `status = 200, want 401`.
3. HTTP-level coverage added: cursor over 256 characters returns 400 (`post_test.go:238`); email without a dotted domain and a 255-byte email return 422 (`auth_test.go:104-105`); emoji joiners and CRLF round trip through real PostgreSQL (`tests/app/wiring_roundtrip_test.go:12`). The round-trip file sorts after `posts_wiring_test.go` on purpose, because the shared database makes that test count every post.
4. Traceability: test comment labels now match spec.md (INP-01/02 unsafe characters, INP-02 emoji, INP-03 newlines); spec.md coverage reads 7 of 7 mapped; tasks.md status is Implemented.

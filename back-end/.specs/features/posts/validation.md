# Validation: Posts - PASS

**Date**: 2026-12-11 (iteration 1 of 3)
**Spec**: `.specs/features/posts/spec.md`
**Diff range**: `164dae0^..0d1269f` (T1-T9, 9 commits)
**Verifier**: independent sub-agent (author != verifier)

**Verdict**: PASS - all 7 ACs and both edge cases have spec-anchored evidence; 9/9 mutants killed; build gate green (176 passed, 0 failed).

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | Done | migration up/down/up checked in `tests/modules/auth/repository/user_test.go:175-186` (reverts 0002 before 0001, reapplies both) |
| T2 | Done | JSON tags `like_count`, `liked_by_me`, `created_at`, `next_cursor` in `src/modules/posts/model/post.go:24-43` |
| T3 | Done | fake orders by `(created_at, id)` desc and honors the cursor (`tests/modules/posts/fakes/post_repository.go:107-120`) |
| T4 | Done | - |
| T5 | Done | real PostgreSQL via testcontainers |
| T6 | Done | - |
| T7 | Done | - |
| T8 | Done | `ErrInvalidCursor` kind changed Validation -> BadRequest (`src/shared/apperr/apperr.go:41`), matching design Error Handling table; sentinel test updated accordingly (`tests/shared/apperr/apperr_test.go:54`) |
| T9 | Done | "Where" says `router.go (modify)`; router needed no change because `Deps.Routes` already existed (auth feature). Wiring lives in `src/app/app.go:50-58`. Non-blocking |

---

## Spec-Anchored Acceptance Criteria

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| POST-01 create 1..280 chars after trim | 201 with `id`, `text`, `author` (`id`, `username`), `created_at`, `like_count` 0, `liked_by_me` false | HTTP: `tests/modules/posts/controller/post_test.go:111` `rec.Code != http.StatusCreated`; `:115` `body["text"] != "hello world"` (trimmed); `:118` `uuid.Parse(body["id"])`; `:122` `author["id"] != h.userID.String() \|\| author["username"] != "alice"`; `:125` `body["like_count"] != float64(0) \|\| body["liked_by_me"] != false`; `:128` `time.Parse(time.RFC3339Nano, body["created_at"])`. Bounds: `tests/modules/posts/service/post_create_test.go:77-91` (1, 280, 280 emoji, 280 accents accepted); `:112` 280 + padding accepted; `:54` UUIDv7. Real HTTP + DB: `tests/app/posts_wiring_test.go:36` `code != http.StatusCreated` | PASS |
| POST-02 missing/empty/whitespace/>280 | 422 `validation_failed`, nothing created | HTTP: `tests/modules/posts/controller/post_test.go:146` `rec.Code != http.StatusUnprocessableEntity`; `:149` `got != "validation_failed"` (missing, empty, whitespace, 281); `:155` feed empty after rejections. Service: `tests/modules/posts/service/post_create_test.go:30` `appErr.Code != "validation_failed"`; `:129` `assertNothingCreated` (empty, whitespace, 281, 281 emoji) | PASS |
| POST-03 GET /feed | 200, up to 20 posts from all users, newest first, `like_count` + `liked_by_me` for caller | HTTP: `tests/modules/posts/controller/post_test.go:181` `rec.Code != http.StatusOK`; `:190` like fields present. Order: `tests/modules/posts/repository/post_test.go:126` `p.Text != want` (24..0 desc); `:165` ties by id desc. Up to 20: `tests/modules/posts/service/post_feed_test.go:79` `len(page.Posts) != 20`; `:82` `spy.limit != 21`. All users + caller like data: `tests/modules/posts/repository/post_test.go:187,190` (bob sees alice's posts; count 2, `LikedByMe` true) and `:198` (author: count 2, false). Real HTTP: `tests/app/posts_wiring_test.go:55,90` | PASS |
| POST-04 next_cursor, no repeat/skip | `next_cursor` set; next page continues without repeats or gaps | `tests/modules/posts/service/post_feed_test.go:90` `*page.NextCursor != want` (cursor of 20th); `:122` repeated id fails; `:130` `len(seen) != 25`; `:143` decoded cursor passed to repo. Keyset: `tests/modules/posts/repository/post_test.go:120` `len(page2) != 5`; `:161` 5 distinct across pages with equal `created_at`. HTTP: `tests/modules/posts/controller/post_test.go:206,215`. Real HTTP + DB (spec Independent Test, 25 posts): `tests/app/posts_wiring_test.go:67` page sizes 20/5; `:85` `len(got) != total`; `:90` `id != created[total-1-i]` | PASS |
| POST-05 no more posts | `next_cursor` null | `tests/modules/posts/service/post_feed_test.go:66` exactly 20 -> `page.NextCursor != nil` fails; `:116` page 2 nil. Wire null: `tests/modules/posts/controller/post_test.go:193` `!present \|\| next != nil`; `:218` `page2["next_cursor"] != nil` | PASS |
| POST-06 malformed cursor | 400 `invalid_cursor` | HTTP: `tests/modules/posts/controller/post_test.go:229` `rec.Code != http.StatusBadRequest`; `:232` `got != "invalid_cursor"`. Codec: `tests/modules/posts/service/cursor_test.go:79` `errors.Is(err, apperr.ErrInvalidCursor)` (empty, non-base64, no separator, bad time, bad uuid). Service: `tests/modules/posts/service/post_feed_test.go:165` + `:168` repo not called | PASS |
| POST-07 no posts at all | 200, empty `posts` list | HTTP: `tests/modules/posts/controller/post_test.go:243` `rec.Code != http.StatusOK`; `:246` body contains `"posts":[]`. Service: `tests/modules/posts/service/post_feed_test.go:181` `page.Posts == nil \|\| len != 0`. Repo: `tests/modules/posts/repository/post_test.go:209` `got == nil \|\| len(got) != 0` | PASS |

**Status**: 7/7 ACs matched spec outcome. No blocking spec-precision gap.

### Spec-precision notes (non-blocking)

- Error body assumption is still `Confirmed? n` in the spec. Tests follow the chosen default (`error.code`). Confirm with the user.
- POST-03 "from all users" is proven at repository level (`tests/modules/posts/repository/post_test.go:187-191`, viewer bob sees alice's posts). HTTP-level tests use a single user. Acceptable: the feed query has no author filter and the controller passes through.
- POST-03 `liked_by_me` true is proven at repository/service level only (likes write path belongs to the `likes` feature). HTTP covers `false`/`0`.
- POST-01 `created_at` is asserted as a valid RFC3339 timestamp, not an exact value at HTTP level; service test pins the exact value (`tests/modules/posts/service/post_create_test.go:63` `!view.CreatedAt.Equal(postNow)`). Spec does not define a precise value, so this is sufficient.
- `LIKE-06` is listed on T1 but belongs to the `likes` spec; out of scope here (schema only, PK `(user_id, post_id)` in `src/shared/migrations/0002_posts_likes.up.sql:14`).

---

## Edge Cases

- [x] Emoji/multibyte counted as code points: `tests/modules/posts/service/post_create_test.go:80-81` (280 emoji / 280 `é` accepted), `:123` (281 emoji rejected). Mutant M3 (byte length) killed.
- [x] Invalid JSON -> 400 `bad_request`: `tests/modules/posts/controller/post_test.go:166` `rec.Code != http.StatusBadRequest`; `:169` `got != "bad_request"`.
- [x] Extra (auth rule applied to new routes): `tests/modules/posts/controller/post_test.go:260` POST /posts and GET /feed without token -> 401.

---

## Discrimination Sensor

Scratch: temporary `git worktree add --detach <scratchpad>/wt 0d1269f`; each mutant applied to one file, `go test -count=1 ./tests/modules/posts/... ./tests/app/... ./tests/shared/...` run (real PostgreSQL via testcontainers), file restored with `git checkout` inside the worktree, worktree removed with `git worktree remove --force` after. Real tree `git status --porcelain` empty before and after (identical).

| # | File:line | Mutation | Killed? |
| - | --------- | -------- | ------- |
| M1 | `src/modules/posts/service/post.go:75` | `len(posts) > feedPageSize` -> `>=` (cursor on exactly 20) | Killed (`TestFeedExactlyOnePageHasNoNextCursor`) |
| M2 | `src/modules/posts/service/post.go:77` | cursor built from the 21st row instead of the 20th | Killed (`TestFeedWithExtraRowReturns20AndCursorOfThe20th`, `TestFeedSecondPageFollowsWithoutRepeatsOrGaps`, `TestFeedPagesThroughNextCursor`, `TestRunServesPostsAndFeedPagination`) |
| M3 | `src/modules/posts/service/post.go:39` | upper bound counts bytes (`len(text)`) instead of runes | Killed (`TestCreateAcceptsBoundaryLengths`) |
| M4 | `src/modules/posts/service/post.go:38` | `strings.TrimSpace` removed | Killed (5 tests incl. `TestCreateRejectsInvalidTextWith422`, `TestCreateTrimsSurroundingWhitespace`) |
| M5 | `src/modules/posts/repository/postgres/post.go:65` | keyset `<` -> `<=` (repeats cursor row) | Killed (`TestFeedPagesWithoutDuplicatesOrGaps`, `TestRunServesPostsAndFeedPagination`) |
| M6 | `src/modules/posts/repository/postgres/post.go:23` | `liked_by_me` uses `l.user_id <> $1` | Killed (`TestFeedLikeDataForViewer`, `TestGetViewReturnsStoredPostWithLikeData`) |
| M7 | `src/modules/posts/repository/postgres/post.go:60` | tie-break `p.id DESC` -> `p.id ASC` | Killed (`TestFeedOrdersIdenticalCreatedAtByIDDescending`) |
| M8 | `src/modules/posts/service/cursor.go:38` | bad uuid in cursor ignored (`uuid.Nil`) | Killed (`TestDecodeCursorRejectsMalformedInput/bad_uuid`) |
| M9 | `src/modules/posts/service/post.go:70` | repo asked for 20 rows instead of 21 (no next page detected) | Killed (4 tests incl. `TestRunServesPostsAndFeedPagination`) |

**Sensor depth**: lightweight+ (P1 MVP, 9 manual behavior-level mutations on the riskiest new code; no Go mutation tool installed).
**Result**: 9/9 killed - PASS

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | OK |
| Surgical changes | OK (`apperr.ErrInvalidCursor` kind fix aligns with design; auth migration test extended, not weakened: it now also asserts `posts` and `likes` reappear) |
| No scope creep | OK (`likes` table is in the design for `like_count`/`liked_by_me`) |
| Matches patterns | OK (apperr + httpx, `Deps.Routes`, fakes under `tests/`) |
| Spec-anchored outcome check | OK |
| Per-layer Coverage Expectation met | OK (service 1:1 to ACs with fake repo; controller happy + edge + error through real router; repo on real PostgreSQL; app over real HTTP) |
| Every test maps to a spec requirement | OK (tests carry POST-xx / edge-case comments; repo and cursor tests map to T4/T5 Done-when) |
| Documented guidelines followed: `CLAUDE.md` (tests apart from production code) | OK - all tests under `back-end/tests/` |

Notes (non-blocking):
- `src/modules/posts/controller/post.go:49-51` nil guard is redundant today (repository contract and both implementations return a non-nil slice). Harmless defense for the wire shape.
- The auth validation asked to replace the `/protected-probe` assertion once a real protected route exists. `GET /feed` now exists; that swap in `tests/app/auth_wiring_test.go` is still pending (auth scope, not posts).

---

## Gate Check

- **Gate command**: `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` (run with `-count=1 -json`; Docker available)
- **Build, vet, gofmt**: clean
- **Result**: 176 passed (incl. subtests), 0 failed, 0 skipped
- **Test count before feature** (top-level `func Test`, `164dae0^`): 71
- **Test count after feature** (`0d1269f`): 103
- **Delta**: +32 top-level tests; no test deleted or skipped; one sentinel expectation changed to match design (`tests/shared/apperr/apperr_test.go:54`)
- **Failures**: none

---

## Fix Plans

None.

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| POST-01 | Pending | Verified |
| POST-02 | Pending | Verified |
| POST-03 | Pending | Verified |
| POST-04 | Pending | Verified |
| POST-05 | Pending | Verified |
| POST-06 | Pending | Verified |
| POST-07 | Pending | Verified |

---

## Summary

**Overall**: Ready.

**Spec-anchored check**: 7/7 ACs matched spec outcome; 0 blocking spec-precision gaps.
**Sensor**: 9/9 mutations killed.
**Gate**: 176 passed, 0 failed.

**What works**: post creation with trim and 1..280 code points, 422 with nothing stored, invalid JSON 400, global feed newest first with id tie-break, keyset pagination with opaque cursor (20 + 1 fetch), null `next_cursor` on the last page, 400 `invalid_cursor`, `"posts": []` on empty feed, per-viewer like data, 401 without token, full flow over real HTTP and PostgreSQL.

**Issues found**: none blocking.

**Next steps**: confirm the error-body assumption (`Confirmed? n`); swap the auth `/protected-probe` assertion for `GET /feed` in the auth wiring test.

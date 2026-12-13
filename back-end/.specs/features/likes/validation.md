# Validation: Likes - PASS

**Date**: 2026-12-13 (iteration 1 of 3)
**Spec**: `.specs/features/likes/spec.md`
**Diff range**: `a322e8c^..18613ed` (T1-T6, 6 commits)
**Verifier**: independent sub-agent (author != verifier)

**Verdict**: PASS - all 6 ACs and the invalid-UUID edge case have spec-anchored evidence; 9/9 non-equivalent mutants killed (2 equivalent mutants documented); build gate green (206 passed, 0 failed, 0 skipped).

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | Done | `a322e8c`; interface `src/modules/likes/repository/like.go:19-23`; fake `tests/modules/likes/fakes/like_repository.go:39-47` (idempotent map set, `ErrPostNotFound` for unknown post) |
| T2 | Done | `9813abb`; `src/modules/likes/repository/postgres/like.go:32-67`; real PostgreSQL via testcontainers |
| T3 | Done | `e647775`; `src/modules/likes/service/like.go:25-34`. "Liking own post works" is proven at repo (`tests/modules/likes/repository/like_test.go:172`, alice likes her own post) and app level (`tests/app/wiring_likes_test.go:65`, author alice likes -> `{1 true}`); the service has no author notion |
| T4 | Done | `53045cd`; `src/modules/likes/service/like.go:39-51` |
| T5 | Done | `29eebba`; `src/modules/likes/controller/like.go:35-63` |
| T6 | Done | `18613ed`. "Where" says `router.go (modify)`; router needed no change (`Deps.Routes` exists). Wiring lives in `src/app/app.go:54,63-64`. Same doc drift as posts T9. Non-blocking |

All Done-when boxes are checked in `tasks.md`, and each maps to a commit in the range.

---

## Spec-Anchored Acceptance Criteria

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| LIKE-01 PUT like on existing post | one like recorded; 200 with `like_count` and `liked_by_me` true | HTTP: `tests/modules/likes/controller/like_test.go:117` `assertState(t, rec, 1, true)` -> `:99` `rec.Code != http.StatusOK`, `:103` `body["like_count"] != count`, `:106` `body["liked_by_me"] != liked`. Service: `tests/modules/likes/service/like_test.go:31` `got != {LikeCount: 1, LikedByMe: true}`; `:62` two users -> `{2 true}`. Repo: `tests/modules/likes/repository/like_test.go:182` `st.LikeCount != 2 \|\| !st.LikedByMe`. Real HTTP + DB: `tests/app/wiring_likes_test.go:65` `got != (likeState{1, true})`, `:68` `{2 true}` | PASS |
| LIKE-02 repeated PUT | `like_count` unchanged, 200 | HTTP: `tests/modules/likes/controller/like_test.go:128` `assertState(t, rec, 1, true)` after two PUTs. Service: `tests/modules/likes/service/like_test.go:47` `{1 true}`. Repo: `tests/modules/likes/repository/like_test.go:110` `got != 1` (rows after two Adds). Real HTTP + DB: `tests/app/wiring_likes_test.go:74` `got != (likeState{1, true})` | PASS |
| LIKE-03 DELETE like | like removed; 200 with updated `like_count`, `liked_by_me` false; also when no like existed | HTTP: `tests/modules/likes/controller/like_test.go:139` `assertState(t, rec, 0, false)`; `:148` no prior like -> `assertState(t, rec, 0, false)`. Service: `tests/modules/likes/service/like_test.go:94` `{1 false}` (other user's like kept); `:109` unlike without like -> `{1 false}`. Repo: `tests/modules/likes/repository/like_test.go:128` `got != 0`; `:131` remove missing `err != nil`; `:193` `st.LikeCount != 1 \|\| st.LikedByMe`. Real HTTP + DB: `tests/app/wiring_likes_test.go:71` `got != (likeState{1, false})` | PASS |
| LIKE-04 post does not exist | 404 `post_not_found` for PUT and DELETE | HTTP (both methods): `tests/modules/likes/controller/like_test.go:159` `rec.Code != http.StatusNotFound`; `:162` `got != "post_not_found"`. Service: `tests/modules/likes/service/like_test.go:72` and `:119` `!errors.Is(err, apperr.ErrPostNotFound)`. Repo: `tests/modules/likes/repository/like_test.go:142` (Add, FK 23503 path), `:152` (State) `!errors.Is(err, apperr.ErrPostNotFound)` | PASS |
| LIKE-05 concurrent likes | end `like_count` = number of distinct users | `tests/modules/likes/repository/like_test.go:231` `st.LikeCount != n` (50 distinct users in parallel); `:265` `st.LikeCount != 1` (same user 20x in parallel); `:222,:256` no Add error | PASS |
| LIKE-06 DB uniqueness | uniqueness enforced by a DB constraint | `tests/modules/likes/repository/like_test.go:283` `!errors.As(err, &pgErr) \|\| pgErr.Code != "23505" \|\| pgErr.ConstraintName != "likes_pkey"` (raw duplicate insert bypassing the repository); schema `src/shared/migrations/0002_posts_likes.up.sql:14` `PRIMARY KEY (user_id, post_id)` | PASS |

**Status**: 6/6 ACs matched spec outcome. No blocking spec-precision gap.

### Spec-precision notes (non-blocking)

- LIKE-05 says "the system" but concurrency is proven at repository level against real PostgreSQL, not over HTTP. Acceptable: the guarantee lives in `ON CONFLICT DO NOTHING` + the PK, and the service adds no shared state.
- LIKE-02 only fixes `like_count` and the status; tests also pin `liked_by_me` true. Stricter than the spec, consistent with LIKE-01.
- Assumptions "Liking own post" and "Error body" are still `Confirmed? n` in this spec. Posts confirmed the error body; tests follow the chosen defaults. Confirm with the user.

---

## Edge Cases

- [x] Invalid UUID -> 404 `post_not_found`: `tests/modules/likes/controller/like_test.go:177` `rec.Code != http.StatusNotFound`; `:180` `got != "post_not_found"` for `PUT` and `DELETE` on `/posts/not-a-uuid/like`. Mutants M4/M5 (400 instead) killed.
- [x] Extra (Done-when T5): no token -> 401 on both methods, `tests/modules/likes/controller/like_test.go:195` `rec.Code != http.StatusUnauthorized`.

---

## Discrimination Sensor

Scratch: `git worktree add --detach <scratchpad>/wt 18613ed`; each mutant applied to one file, then `go build ./... && go test -count=1 ./tests/modules/likes/... ./tests/app/...` (real PostgreSQL via testcontainers), file restored with `git checkout` inside the worktree; worktree removed with `git worktree remove --force` and pruned. Real tree `git status --porcelain` empty before and after (identical). No `git stash` used.

| # | File:line | Mutation | Killed? |
| - | --------- | -------- | ------- |
| M1 | `src/modules/likes/service/like.go:26-28` | `Like`: `Add` call removed | Killed (8 tests incl. `TestLikeFirstLikeReturnsCountOneAndLikedByMe`, `TestPutLikesPostAndReturnsState`, `TestRunServesLikesAndFeedReflectsThem`) |
| M2 | `src/modules/likes/service/like.go:40-42` | `Unlike`: 404-before-remove `State` check removed | Survived - **equivalent** (see below) |
| M3 | `src/modules/likes/service/like.go:43-45` | `Unlike`: `Remove` call removed | Killed (`TestUnlikeDropsCountAndClearsLikedByMe`, `TestDeleteRemovesLike`, `TestRunServesLikesAndFeedReflectsThem`) |
| M4 | `src/modules/likes/controller/like.go:38` | `Like`: invalid UUID -> `ErrBadRequest` (400) | Killed (`TestInvalidUUIDReturns404PostNotFound/PUT`) |
| M5 | `src/modules/likes/controller/like.go:54` | `Unlike`: invalid UUID -> `ErrBadRequest` (400) | Killed (`TestInvalidUUIDReturns404PostNotFound/DELETE`) |
| M6 | `src/modules/likes/controller/like.go:36-40` | `Like`: parse error ignored, `uuid.Nil` falls through | Survived - **equivalent** (see below) |
| M7 | `src/modules/likes/repository/postgres/like.go:34` | `ON CONFLICT (user_id, post_id) DO NOTHING` removed | Killed (`TestAddTwiceLeavesOneRow`, `TestConcurrentLikesFromSameUser`, `TestRunServesLikesAndFeedReflectsThem`) |
| M8 | `src/modules/likes/repository/postgres/like.go:37` | FK mapping `23503` -> `23505` (FK violation no longer `post_not_found`) | Killed (`TestAddUnknownPostReturnsPostNotFound`) |
| M9 | `src/modules/likes/repository/postgres/like.go:48` | `Remove`: `WHERE user_id = $1 AND post_id = $2` -> `OR` (deletes other users' likes) | Killed (`TestStateCountsAndViewer`, `TestRunServesLikesAndFeedReflectsThem`) |
| M10 | `src/modules/likes/repository/postgres/like.go:58` | `State`: `liked_by_me` uses `l.user_id <> $1` | Killed (`TestStateCountsAndViewer`, `TestRunServesLikesAndFeedReflectsThem`) |
| M11 | `src/modules/likes/controller/like.go:57` | `Unlike` handler calls `svc.Like` | Killed (`TestDeleteRemovesLike`, `TestDeleteWithoutLikeReturns200`, `TestRunServesLikesAndFeedReflectsThem`) |

**Equivalent mutants (no observable difference, so no black-box test can kill them):**

- M2: without the pre-check, `Remove` on an unknown post deletes zero rows (the FK makes such rows impossible) and the trailing `State` still returns `ErrPostNotFound` -> 404 `post_not_found`. `TestUnlikeUnknownPostReturnsPostNotFound` and `TestUnknownPostReturns404PostNotFound/DELETE` still pass under the mutant, which confirms equivalence. The pre-check follows design.md (`State` first) and only saves a no-op `DELETE`. No fix task.
- M6: `uuid.Nil` never matches a post (ids are UUIDv7), so `Add` hits the FK (23503) and returns `post_not_found` -> 404, the spec outcome. The explicit parse guard is still the clearer code. No fix task.

**Sensor depth**: P0-full by manual fault injection (data integrity: LIKE-05/06); 11 behavior-level mutations over service `Like`/`Unlike`, controller UUID handling, postgres `Add` (ON CONFLICT, FK mapping), `Remove` and `State`. No Go mutation tool installed.
**Result**: 9/9 non-equivalent mutants killed; 2 equivalent survivors documented - PASS

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | OK (service 51 lines, controller 63, repo 67) |
| Surgical changes | OK (only `src/app/app.go` touched outside the module: 3 imports, 1 constructor line, 2 routes) |
| No scope creep | OK (no like lists or notifications) |
| Matches patterns | OK (apperr + httpx, `Deps.Routes`, fakes under `tests/`, `var _ repository.X = (*X)(nil)` checks, testcontainers fresh DB per test like posts) |
| Module isolation (AD-007) | OK (`likes` imports no `posts` package in `src/`; the app test reads `posts/model` only to decode the feed) |
| Spec-anchored outcome check | OK |
| Per-layer Coverage Expectation met | OK (service: all branches 1:1 to LIKE-01..04 with fake repo; controller: PUT, repeated PUT, DELETE, DELETE without like, 404 unknown and malformed id on both methods, 401 through the real router; repo: real PostgreSQL incl. concurrency and PK; app: real HTTP + DB) |
| Every test maps to a spec requirement | OK (controller and repo tests carry LIKE-xx / edge-case comments; `TestStateUnknownPostReturnsPostNotFound` maps to LIKE-04; `TestWithoutTokenReturns401` to T5 Done-when; service tests map 1:1 to T3/T4 Done-when) |
| Documented guidelines followed: `CLAUDE.md` (tests apart from production code, see red first) | OK - all tests under `back-end/tests/` |

Notes (non-blocking):
- `tests/app/wiring_likes_test.go` breaks the `<module>_wiring_test.go` naming used by `auth_wiring_test.go` and `posts_wiring_test.go`. Cosmetic.
- `tasks.md` T6 "Where" points to `src/app/router.go`; the change is in `src/app/app.go` (posts fixed the same drift in its validation commit).

---

## Gate Check

- **Gate command**: `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` (tests run with `-count=1 -json`; Docker 29.10.1 available)
- **Build, vet, gofmt**: clean
- **Result**: 206 passed (incl. subtests), 0 failed, 0 skipped
- **Test count before feature** (top-level `func Test` under `tests/`, `a322e8c^`): 104
- **Test count after feature** (`18613ed`): 127
- **Delta**: +23 top-level tests (7 service, 7 controller, 8 repository, 1 app); no test deleted, skipped or weakened (the range touches no pre-existing test file)
- **Failures**: none

---

## Fix Plans

None.

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| LIKE-01 | Pending | Verified |
| LIKE-02 | Pending | Verified |
| LIKE-03 | Pending | Verified |
| LIKE-04 | Pending | Verified |
| LIKE-05 | Pending | Verified |
| LIKE-06 | Pending | Verified |

---

## Summary

**Overall**: Ready.

**Spec-anchored check**: 6/6 ACs matched spec outcome; 0 blocking spec-precision gaps.
**Sensor**: 9/9 non-equivalent mutations killed (11 injected, 2 equivalent).
**Gate**: 206 passed, 0 failed.

**What works**: idempotent PUT like with `{like_count, liked_by_me}`, DELETE with and without a prior like, 404 `post_not_found` for unknown and malformed ids on both methods, 401 without token, race-free concurrent likes (50 distinct users -> 50, same user 20x -> 1), PK `likes_pkey` rejects duplicates, feed reflects counts and per-viewer `liked_by_me` over real HTTP and PostgreSQL.

**Issues found**: none blocking.

**Next steps**: confirm the "Liking own post" and "Error body" assumptions (`Confirmed? n`); optionally fix the T6 "Where" path in `tasks.md` and rename `tests/app/wiring_likes_test.go` to `likes_wiring_test.go`.

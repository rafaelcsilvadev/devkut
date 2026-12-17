# Web Likes Validation

**Date**: 2026-12-17
**Spec**: `front-end/.specs/features/web-likes/spec.md`
**Diff range**: `9157235..cf8408c` (feature commits `f6794e2`..`cf8408c`, T1-T10 on branch `feat/web-likes`; `9157235` is the spec/design/tasks docs commit)
**Verifier**: independent sub-agent (author != verifier)

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 Model Like/Unlike | ✅ Done | `f6794e2` |
| T2 ValidID, ButtonVM | ✅ Done | `014994c` |
| T3 Button view + catalog keys | ✅ Done | `df0eee5` |
| T4 Card integration | ✅ Done | `9b22ac6` |
| T5 Handler success | ✅ Done | `3f34110` |
| T6 Handler failures | ✅ Done | `a77ccc5` |
| T7 Wiring behind session guard | ✅ Done | `b108cb3` |
| T8 likes.js | ✅ Done | `d7e555c` |
| T9 Layout tag | ✅ Done | `1497daa` |
| T10 Makefile node step | ✅ Done | `cf8408c` |

Housekeeping (not a code gap): `tasks.md` still says `Status: Draft (waiting for approval)` and `spec.md` traceability still says `Pending` for LIKE-01..24.

---

## Spec-Anchored Acceptance Criteria

Paths are relative to `front-end/`. Tests: `tests/modules/likes/` (L), `tests/modules/feed/` (F), `tests/app/likes_wiring_test.go` (W), `tests/shared/layout/layout_test.go` (Y), `tests/static/likes.test.js` (J).

| AC | Spec-defined outcome | `file:line` + assertion | Result |
| -- | -------------------- | ----------------------- | ------ |
| LIKE-01 | card `id=post-{id}`, form `id=like-{id}`, `button.like`, count, empty `role=alert` slot | `F/post_view_test.go:121` article id; `:130-160` form id `like-…`, `.like` class, `like__count == "7"`, alert slot empty; `L/button_view_test.go:49,80,101,138` | ✅ PASS |
| LIKE-02 | unliked: `aria-pressed=false`, `like.add`, action `/like` | `L/button_view_test.go:80` `aria-pressed` "false"; `:49` action `/posts/{id}/like`; `:114` label == sentinel(`like.add`) | ✅ PASS |
| LIKE-03 | liked: `aria-pressed=true`, `like.remove`, action `/unlike` | `L/button_view_test.go:60` action+hx-post `/unlike`; `:80` "true"; `:114` `like.remove`; `F/post_view_test.go:163` | ✅ PASS |
| LIKE-04 | like -> API `PUT`, unlike -> `DELETE`, Bearer | `L/handler_test.go:75-81` `Method == PUT/DELETE`, `Path == /posts/{id}/like`, `Authorization == "Bearer tok-9"`; `W:126`; `L/model_test.go:35` | ✅ PASS |
| LIKE-05 | API 200 + `HX-Request: true` -> `204`, no body | `L/handler_test.go:90,93` `Code == 204`, `Body.Len() == 0`; near-misses `:120` (`True`, `1`, empty -> 303) | ✅ PASS |
| LIKE-06 | API 200, no `HX-Request` -> `303` to `/#post-{id}` | `L/handler_test.go:110,113` `Code == 303`, `Location == "/#post-"+postID` | ✅ PASS |
| LIKE-07 | before request: flip `aria-pressed`, label, path, count +/-1, floor 0 | `J:90-108` aria-pressed, label, count "5"/"4", `action` and `hx-post` flipped; `J:81` `{liked:true,count:0}` -> `{liked:false,count:0}` | ✅ PASS |
| LIKE-08 | form has `hx-post` == `action`, `hx-swap=none`, `hx-disabled-elt`, plain `method=post` | `L/button_view_test.go:52-57` method, action, hx-post, hx-swap "none", hx-disabled-elt `#like-btn-{id}` | ✅ PASS |
| LIKE-09 | every answer `Cache-Control: no-store` | `L/handler_test.go:139` `== "no-store"`; also `L/handler_failure_test.go:91,117` | ✅ PASS |
| LIKE-10 | success: no message, no swap, no other fetch | `L/handler_test.go:93,96-99` empty body, no `HX-Retarget/Reswap/Redirect`; `L/button_view_test.go:56` `hx-swap=none`; `J:117` no alert after success; `J:175` no `fetch`/XHR in script | ✅ PASS |
| LIKE-11 | load-more fragment: every card has the form | `F/fragment_view_test.go:141` form action per card (`/like`, `/unlike`); `W:151-161` `likeFormFor` for both ids through the router | ✅ PASS |
| LIKE-12 | created card: form, count 0, `aria-pressed=false`, id from 201 body | `F/created_view_test.go:70-81` like count "0", form action `/posts/created-1/like`, `aria-pressed == "false"`; `W:164-172` | ✅ PASS |
| LIKE-13 | script works on inserted cards without page load | `J:161` `init` registers `htmx:beforeRequest` / `htmx:afterRequest` on the document object (delegation); `likes.js:142-148` resolves the form from the event | ✅ PASS (indirect: document-level delegation, no DOM insertion test) |
| LIKE-14 | layout loads `/static/likes.js` with `defer`, same origin, no inline script | `Y:338` second script src `/static/likes.js`, `defer` present, in `<head>`; `W:207-216` likes after htmx, 2 `<script>` tags, no `hx-on`; `W:234` served body == file | ✅ PASS |
| LIKE-15 | on failure restore pressed, label, path, count | `J:126-133` `deepEqual(snapshotOf(f), original)`; `J:135` unlike restore | ✅ PASS |
| LIKE-16 | alert slot gets `like.alert.failed` from `data-` attr | `J:132` `alert.textContent == "FAILED TEXT"` (from `data-failed`); `L/button_view_test.go:77` `data-failed == sentinel(like.alert.failed)` | ✅ PASS |
| LIKE-17 | click empties that post's alert slot | `J:110-114` `alert.textContent == ""`; `J:143-150` one alert after two failures | ✅ PASS |
| LIKE-18 | button disabled in flight, enabled again at end | `L/button_view_test.go:57` `hx-disabled-elt == #like-btn-{id}` (the target id equals the button id, `:91`) | ⚠️ PASS on markup only; the runtime disable/enable is htmx behavior, covered only by the manual browser check (see Gaps) |
| LIKE-19 | API 401 -> clear cookie, 303 `/login` (htmx: 200 + `HX-Redirect`) | `L/handler_failure_test.go:66,73` `303`/`/login`, `200`/`HX-Redirect == /login`, `:69,76` cookie expired | ✅ PASS |
| LIKE-20 | other failure + htmx -> `503`, no body | `L/handler_failure_test.go:85,88` `503`, `Body.Len()==0` for 404/429/500/timeout; `:177` no 3xx for htmx | ✅ PASS |
| LIKE-21 | other failure, no htmx -> 503 page (FND-24) | `L/handler_failure_test.go:105,110-116` `503`, `error.503.title/message` in body, `<html` | ✅ PASS |
| LIKE-22 | API `message` never shown | `L/handler_failure_test.go:129` `!Contains(body, apiMessage)` and headers, htmx and plain | ✅ PASS |
| LIKE-23 | non-UUID id -> 404 page, no API call | `L/handler_failure_test.go:156,160-169` `404`, `error.404.*` in body, `len(api.Calls()) == 0`; `L/viewmodel_test.go:24` near-misses | ✅ PASS |
| LIKE-24 | no/empty cookie -> 303 `/login`, no API call | `W:96` `303` + `/login`, `W:100` htmx `200` + `HX-Redirect`, `W:103` `len(api.Calls()) == 0` for both cookie variants and both routes | ✅ PASS |

**Edge cases** (spec.md): already liked in another tab (optimistic state kept) - LIKE-04/05; one alert not two - `J:143`; count never negative - `J:81`; HTML escaping - `F/post_view_test.go:194,209`; double click - LIKE-18 (markup only). All handled.

**Status**: ✅ 24/24 ACs have `file:line` evidence matching the spec outcome. ⚠️ Spec-precision notes (not blocking): LIKE-18 and LIKE-13 describe runtime htmx/DOM behavior the unit tests cannot observe; the spec itself plans a manual browser check for the click path, which has not run. LIKE-10 "SHALL NOT fetch any other URL" is covered by `hx-swap=none` plus a source scan, not by a network trace.

---

## Discrimination Sensor

Scratch: temporary `git worktree` at HEAD under the session scratchpad, removed after the run. Real-tree `git status --porcelain` before and after: identical (empty).

| # | File | Mutation | Killed? |
| - | ---- | -------- | ------- |
| 1 | `static/likes.js` nextState | like adds `+2` instead of `+1` | ✅ Killed (node) |
| 2 | `static/likes.js` nextState | removed the `Math.max(0, …)` floor | ✅ Killed |
| 3 | `static/likes.js` onAfter | removed the restore call | ✅ Killed |
| 4 | `static/likes.js` onBefore | removed the alert-slot clear | ✅ Killed |
| 5 | `static/likes.js` onAfter | alert text read from `data-label-add` | ✅ Killed |
| 6 | `static/likes.js` apply | stopped flipping `hx-post` | ✅ Killed |
| 7 | `modules/likes/model.go` | Unlike uses `PUT` | ✅ Killed |
| 8 | `modules/likes/handler.go` | htmx check never true (always 303) | ✅ Killed |
| 9 | `modules/likes/handler.go` | removed `Cache-Control: no-store` | ✅ Killed |
| 10 | `modules/likes/handler.go` | `ValidID` guard disabled | ✅ Killed |
| 11 | `modules/likes/handler.go` | 401 no longer handled as session end | ✅ Killed (`TestHandler_API401EndsTheSession`) |
| 12 | `modules/likes/handler.go` | redirect to `/` without anchor | ✅ Killed |
| 13 | `modules/likes/viewmodel.go` | liked post still points at `/like` | ✅ Killed |
| 14 | `modules/likes/button.templ` | `aria-pressed` hard-coded `false` | ✅ Killed |
| 15 | `modules/likes/button.templ` | removed `hx-swap="none"` | ✅ Killed |
| 16 | `modules/likes/button.templ` | removed `hx-disabled-elt` | ✅ Killed |
| 17 | `shared/layout/layout.templ` | removed the likes.js tag | ✅ Killed |
| 18 | `app/app.go` | like routes registered without `sessions.Protect` | ✅ Killed (`TestLikeWithoutSessionRedirectsAndSkipsAPI`) |
| 19 | `modules/likes/handler.go` | 503 body leaks `err.Error()` | ✅ Killed (`TestHandler_APIMessageIsNeverShown`) |

Mutants 11, 16, 18, 19 were re-run with output captured to confirm they fail on a test assertion, not on a build error.

**Sensor depth**: lightweight, widened to 19 mutations (auth-adjacent session guard and 401 path).
**Result**: 19/19 killed - PASS ✅

---

## Interactive UAT Results

Not performed. Browser use needs explicit user authorization; the manual click-path check planned by the spec is still open.

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code (`likes.js` 67 lines, no DOM lib, no bundler) | ✅ |
| Surgical changes (`ui/` untouched; `git diff --quiet HEAD -- ui` in `make check`) | ✅ |
| No scope creep | ✅ |
| Matches patterns (Model/Handler/ViewModel per module, `Routes()` map, `errorpage.Write`, `session.Unauthorized`) | ✅ |
| Spec-anchored outcome check (asserted values match spec) | ✅ |
| Per-layer Coverage Expectation (model, VM, view, handler, wiring, script all covered; both routes: happy, errors, no-session, bad id, with and without `HX-Request`) | ✅ |
| Every test maps to a spec requirement - no unclaimed tests (`TestLikeRoutesRejectGET` and `TestHandler_RoutesAreTheTwoPostPatterns` back the POST-only decision, AD-008) | ✅ |
| Documented guidelines followed: root `CLAUDE.md` (tests apart from production code), tasks.md Test Coverage Matrix | ✅ |

---

## Gate Check

- **Gate command**: `make check` from `front-end/` (templ generate, gofmt, go vet, go build, `go test ./...`, `node --test tests/static/*.test.js`, `git diff --quiet HEAD -- ui`)
- **Result**: exit 0. Go: 15 packages `ok`, 0 failed (691 passing test and subtest lines in verbose run). Node: 15 pass, 0 fail, 0 skipped.
- **Test count before feature** (`9157235`): 315 Go `Test` functions. **After**: 360 Go `Test` functions plus 15 node tests.
- **Delta**: +45 Go test functions (the change also rewrote existing feed tests, not deleted any) and +15 node tests.
- **Skipped tests**: none.
- **Failures**: none.

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| LIKE-01..LIKE-17, LIKE-19..LIKE-24 | Pending | ✅ Verified |
| LIKE-18 | Pending | ✅ Verified (markup); runtime disable pending manual browser check |

(Spec traceability table not edited by the Verifier; the orchestrator updates it.)

---

## Summary

**Overall**: ✅ Ready

**Spec-anchored check**: 24/24 ACs matched spec outcome; 0 blocking spec-precision gaps (2 non-blocking notes: LIKE-18 and LIKE-13 runtime behavior)
**Sensor**: 19/19 mutations killed
**Gate**: `make check` passed (Go 15 packages ok, node 15 passed)

**What works**: server markup and answers for both routes, 401 and failure paths, UUID guard, session guard, no-store, script logic (flip, floor, restore, alert), layout tag, `make check` runs the script tests.

**Issues found**: none blocking.

**Next steps**: (1) optional manual browser check of the click path (disabled-in-flight, failure undo + alert, load-more and new-card buttons), only if the user authorizes it; (2) orchestrator flips `tasks.md` Status and the `spec.md` traceability rows to Verified.

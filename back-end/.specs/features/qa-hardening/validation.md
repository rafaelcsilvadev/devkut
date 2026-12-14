# qa-hardening Validation

## Validation: qa-hardening - PASS

**Date**: 2026-12-14
**Spec**: `back-end/.specs/features/qa-hardening/spec.md`
**Diff range**: `0281bd7..544a3b4` (T1 through T9, 9 commits, branch `feat/qa-hardening`) plus working tree (uncommitted: new tests in `tests/app/server_test.go`, `tests/app/qa_hardening_test.go`, `tests/modules/auth/controller/rate_limit_test.go`, `tests/modules/posts/controller/post_test.go`, and one edge-case line removed from `spec.md`)
**Verifier**: independent sub-agent (author != verifier); second verification pass, everything re-derived from spec and code
**Verdict**: PASS. No blocking gap. Two minor notes at the end.

Paths below are relative to `back-end/`. `P` = post_test.go in `tests/modules/posts/controller/`, `L` = `tests/modules/auth/controller/login_ip_limit_test.go`, `R` = `tests/modules/auth/controller/rate_limit_test.go`, `S` = `tests/modules/posts/service/post_create_test.go`, `H` = `tests/shared/httpx/response_test.go`.

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | Done | 415 kind and sentinel in `src/shared/apperr/apperr.go` |
| T2 | Done | existing JSON tests send Content-Type |
| T3 | Done | `isJSONContentType` in `src/shared/httpx/response.go:73` |
| T4 | Done | `LoginIP` limiter in `src/modules/auth/controller/auth.go:130` |
| T5 | Done | wired in `src/app/app.go:66` (`loginIPLimit = 30`) |
| T6 | Done | `validatePostText` in `src/modules/posts/service/post.go` |
| T7 | Done | `url.ParseQuery` in `src/modules/posts/controller/post.go` |
| T8 | Done | `MaxHeaderBytes = 16 << 10` in `src/app/server.go` |
| T9 | Done | README note |

`tasks.md` header still says `Status: Draft` (cosmetic, see notes).

---

## Spec-Anchored Acceptance Criteria

### P1: Per-IP login cap (QAH-01, QAH-02)

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1 31st login from one IP, 31 emails | 401 x30, then 429 `rate_limited`, `Retry-After` | `L:27` `rec.Code != 401` x30; `L:35` `rec.Code != 429`; `L:38` `errorCode == "rate_limited"`; `L:41` `Retry-After == "60"`. App wiring: `tests/app/qa_hardening_test.go:19` (401 x29) and `:24` (`== 429`), `:27` `Retry-After` integer >= 1 | PASS |
| AC2 rejected request costs no hash, no DB | zero service calls | `L:44` `after != before` fails (counting hasher+repo) | PASS |
| AC3 new window accepts again | 401 after `clock + 1 min`; other IP unaffected | `L:56` other IP `== 401`; `L:61` after window `== 401` | PASS |
| AC4 pair limit 10/min kept | 11th same pair gives 429 | `L:70` 401 x10; `L:75` `== 429` | PASS |
| AC5 one warn line `rate_limited` | level WARN, `request_id`, route, client IP, no email/password | `L:159` `len(lines) != 1`; `L:161` `level == "WARN"`; `L:164` `request_id == X-Request-Id`; `L:167` route `/auth/login`; `L:170` `client_ip == 10.0.0.1`; `L:173` no email/password in logs | PASS |
| AC6 evict expired per-IP entries | expired entries removed | `tests/shared/ratelimit/limiter_test.go:99,104` `Len() == 2` then `Len() == 1` after `Advance(1m)` + `Allow`. The per-IP limiter is the same `ratelimit.Limiter` type built by `ratelimit.New` (`src/app/app.go:66`); eviction lives in `Limiter.sweep`, so it applies to the per-IP instance | PASS (unit-level; see note 1) |

### P2: JSON-only bodies (QAH-03, QAH-04)

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1 media type other than JSON on register, login, posts | 415 `unsupported_media_type`, body not decoded | `R:255` test (text/plain, per route): status 415 and code; `P:203` `rec.Code != 415`, `P:206` code `unsupported_media_type`; `H:237` `errors.Is(err, ErrUnsupportedMediaType)` and `H:240` target left untouched; full chain `tests/app/qa_hardening_test.go:70` `== 415`, `:73` code | PASS |
| AC2 no Content-Type header | 415 `unsupported_media_type` | NEW `R:288` `rec.Code != 415`, `R:291` code check, `R:294` service calls `!= 0` (register and login); NEW `P:224` `!= 415`, `P:227` code, `P:231` feed has 0 posts; `H:223` `"missing header"` case | PASS |
| AC3 JSON in any case, with parameters | processed as before | `H:247-249` `Application/JSON`, `; charset=utf-8`, exact: `err == nil` and `p.Name == "ana"` (`H:260`) | PASS |
| AC4 415 costs no hash and no DB | zero service calls | `R:271` and `R:294` (service `calls != 0` per route in both 415 tests); `P:209-212` nothing stored; `L:132,135-139` 415 uses no limiter slot | PASS |
| AC5 malformed Content-Type | 415 | `H:224` `application/json; charset`, `H:225` `///` both `ErrUnsupportedMediaType` | PASS |

### P2: Visible, valid text (QAH-05, QAH-06)

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1 U+FFFD | 422 `validation_failed`, message `text contains invalid characters`, nothing stored | `S:219` `assertValidationMessage(..., "text contains invalid characters")`, `S:220` `assertNothingCreated`; over HTTP `P:157-158` raw `\xff` and `\ud800` give 422 `validation_failed` | PASS |
| AC2 no visible rune | 422, message `text must contain a visible character`, nothing stored | `S:239` exact message for ZWSP, BOM, ZWJ, mixed; `S:240` nothing created; HTTP `P:159` `zero width only` 422 | PASS |
| AC3 visible plus format chars accepted | accepted | `S:248` emoji ZWJ sequence, `a`+ZWSP, `S:250` `a`+279 ZWSP: `err == nil`, `view.Text == text` (`S:258,261`) | PASS |
| AC4 280 accepted, 281 existing message | accepted; `text must have 1 to 280 characters` | `S:79-81` 280 chars, emoji, accents accepted; `S:274` message for 281 | PASS |
| AC5 old rules kept | old messages | `S:282` whitespace-only message `text must have 1 to 280 characters`; `S:285` NUL message `text contains invalid characters` | PASS |

### P3: Header cap (QAH-07)

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1 above 20,480 bytes | 431, not routed | NEW `tests/app/server_test.go:140` `status(20481) == 431`; `server_test.go:95` 24 KiB gives 431; `:98` `routed.Load() != before` fails if routed | PASS |
| AC2 at or below limit | processed | NEW `server_test.go:137` `status(20480) == 200` (exact cutoff, stricter than the 16,384 in the spec); `:91` 15 KiB gives 200; `:88` normal gives 200 | PASS |
| AC3 `MaxHeaderBytes` 16,384 | field value | `server_test.go:50` `srv.MaxHeaderBytes != 16384` | PASS |
| AC4 every route including `/healthz` | 431 on `/healthz` and `/posts` | `server_test.go:87` loop over both paths with `:95` `== 431` | PASS |

### P3: Strict feed query (QAH-08)

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1 unparsable query | 400 `bad_request`, no DB | `P:321` `rec.Code != 400`; `P:324` code `bad_request`; `P:328` message `malformed request`; `P:331` `h.spy.feedCalls != 0` fails | PASS |
| AC2 unknown params ignored | 200 | `P:347` `rec.Code != 200` for `?x=1`; `P:350` 1 post | PASS |
| AC3 absent query or empty cursor | first page | `P:340` queries `""` and `?cursor=`, same assertions | PASS |
| AC4 invalid cursor keeps 400 `invalid_cursor` | existing behavior | `P:286` `TestFeedInvalidCursorIs400` (pre-existing, unchanged, still passes) | PASS |

**Spec-anchored result**: 27 of 27 criteria matched the spec-defined outcome. 0 spec-precision gaps.

---

## Edge Cases

| Edge case | Evidence | Result |
| --------- | -------- | ------ |
| Per-IP rejection means the pair limiter is not consulted | `L:108` three rejected calls give 429, `L:114` after the IP window resets the third pair slot still gives 401 (pair slots untouched, pair window 1 h) | handled |
| Untrusted `X-Forwarded-For`: key is the `RemoteAddr` host | NEW `tests/app/qa_hardening_test.go:87` 29 logins with rotating spoofed XFF give 401, then `:92` a fresh spoofed IP gives 429. Trusted counterpart: `qa_hardening_test.go:43,46` | handled |
| Wrong Content-Type while over the IP cap: 415 first, no slot used | `L:132` `== 415`, `L:137` all 30 requests in the next window give 401 | handled |
| One visible character plus 279 zero-width characters accepted | `S:250` `err == nil` | handled |

The edge case "close the connection after 431" was removed from `spec.md` in the working tree. It describes `net/http` behavior, not application behavior. Removal is sound; the 431 outcome itself is asserted above.

---

## Discrimination Sensor

Sensor depth: full manual fault injection (>= 5), because the feature touches an auth throttle. Run in an isolated temporary git worktree created at `HEAD` with the working-tree test changes applied (`git diff HEAD -- back-end/tests back-end/.specs | git apply`). No `git stash`. Worktree removed after the run.

| # | File | Mutation | Killed? | Killing test(s) |
| - | ---- | -------- | ------- | --------------- |
| M1 | `src/app/server.go` | `MaxHeaderBytes` 16384 to 16385 (cutoff 20481) | Killed | NEW `TestServerHeaderCutoffIs20480Bytes`, `TestNewServerFields` |
| M2 | `src/app/app.go:69` | `ClientIP(r, cfg.TrustForwardedFor)` to `ClientIP(r, true)` (always trust XFF) | Killed | NEW `TestRunIgnoresSpoofedForwardedIPWhenUntrusted` (only killer; unique value of the new test) |
| M3 | `src/shared/httpx/response.go:73` | empty Content-Type accepted | Killed | `TestDecodeJSONContentType/rejects_missing_header`; NEW `TestAuthRoutesRejectMissingContentTypeWithoutReachingService` (register); NEW `TestCreateMissingContentTypeIs415AndStoresNothing` (verified alone with `-run`) |
| M4 | `src/app/app.go:37` | `loginIPLimit` 30 to 31 | Killed | `TestRunCapsLoginsPerClientIP`, `TestRunKeysLoginCapOnRightMostForwardedIP`, spoof test |
| M5 | `src/app/app.go:66` | `LoginIP` limiter not wired | Killed | same three app tests |
| M6 | `src/shared/httpx/response.go:73` | media type loosened to also accept `text/plain` | Killed | `TestDecodeJSONContentType/rejects_text/plain`, `TestWrongContentTypeOverIPCapAnswers415AndUsesNoSlot`, `TestAuthRoutesRejectNonJSONContentTypeWithoutReachingService` |
| M7 | `src/modules/posts/service/post.go` | U+FFFD check disabled | Killed | `TestCreateRejectsReplacementCharacter`, `TestCreateRejectsInvalidTextWith422/{raw_invalid_byte,lone_surrogate}` |
| M8 | `src/modules/posts/service/post.go` | visible-rune check disabled (first attempt was a build failure from an unused variable and was discarded as invalid; redone with `!visible && false`) | Killed | `TestCreateRejectsTextWithoutVisibleCharacter`, `TestCreateRejectsInvalidTextWith422/zero_width_only` |
| M9 | `src/modules/posts/controller/post.go` | `ParseQuery` error ignored | Killed | `TestFeedMalformedQueryIs400BadRequestAndSkipsRepository` (both `?cursor=%zz` and `?a=1;b=2`) |

**Result**: 9/9 valid mutants killed, 0 survived. Isolation: `git status --porcelain` of the real tree is identical to the baseline taken before the sensor (diffed, no output), and `git worktree list` shows only the main tree.

Judgement of the new uncommitted tests: all four are spec-anchored (each names its QAH id and the spec outcome) and discriminate. The spoof test and the 20480/20481 test each have a mutant that only they kill (M2) or that they kill with sharper precision than the old tests (M1; the older tests only check 15 KiB and 24 KiB, so an off-by-one would have survived them). The missing-Content-Type tests are redundant with `H:223` at the unit level for M3, but they add per-route and per-layer evidence that the check sits before service and storage, as AC2 and AC4 require.

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | OK. Small, focused diff: 12 source lines in `auth.go`, helper `isJSONContentType`, `MaxHeaderBytes` const |
| Surgical changes | OK. Only touched files the tasks name; existing tests only gained Content-Type |
| No scope creep | OK |
| Matches patterns | OK. Reuses `ratelimit.Limiter`, `throttle`, `apperr` kind/sentinel pattern |
| Spec-anchored outcome check | OK, 27/27 |
| Per-layer coverage (shared 1:1 to ACs, controller happy+edge+error, app wiring) | OK |
| Every test maps to a spec requirement | OK. The four new tests carry QAH ids |
| Documented guidelines followed | `CLAUDE.md` Development workflow (tests apart from code under `tests/`, one concern per commit); no other guideline file |

---

## Gate Check

- **Gate command**: `go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test -count=1 ./...` (run in `back-end/`, real tree, with the working-tree changes, Docker available)
- **Result**: build, vet and gofmt clean; exit 0. 18 test packages `ok`, 0 failed. 241 top-level tests and 413 tests including subtests passed; 0 failed, 0 skipped.
- **Skipped tests**: none.
- **Failures**: none.

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| QAH-01 to QAH-08 | Done | Verified |

---

## Summary

**Overall**: Ready (PASS).

**Spec-anchored check**: 27/27 criteria and 4/4 edge cases matched the spec outcome; 0 spec-precision gaps.
**Sensor**: 9/9 mutations killed.
**Gate**: 18 packages ok, 241 tests (413 with subtests), 0 failed, 0 skipped.

**Notes (non-blocking, ranked)**:
1. AC6 (eviction of expired per-IP entries) is proven only at the `Limiter` unit level (`tests/shared/ratelimit/limiter_test.go:93-107`). The acceptance is sound: the per-IP limiter is a plain `ratelimit.New(...)` instance with no eviction code of its own, so the unit test covers the same code path. A controller-level test would add nothing a mutation could expose. Accepted.
2. `tasks.md` line 12 still reads `Status: Draft` although T1 to T9 are done. Cosmetic; update when committing the validation.
3. The README and `tasks.md` T2 edits were not re-run as sensor targets (docs and test-only prerequisites; no behavior to mutate).

**Next steps**: commit the working-tree tests and the spec edit (suggest two commits: `test(back-end): pin header cutoff and untrusted XFF key`, `test(back-end): cover missing Content-Type on JSON routes`; spec edit as `docs(specs): drop net/http-owned 431 close edge case`), then this report.

# HTTP Hardening Validation

**Date**: 2026-12-14
**Spec**: `.specs/features/http-hardening/spec.md`
**Diff range**: 77712df..HEAD (a1ab90d). Feature commits are 32a481b..9348de7 (14 tasks plus spec fix 0ca63ad). Fix commits are 19d3867 and a1ab90d.
**Verifier**: independent sub-agent (author != verifier)
**Iteration**: re-verify 1 of 3

## Validation: PASS

**Result**: PASS. The first pass failed on 2 surviving mutants (M7, M13) and 1 spec-precision gap (`Retry-After` value). Both fix commits change test code only, and the gaps are closed (see Gap Closure). Paths are in `back-end/`.

---

## Gap Closure

| Gap (first pass) | Fix | Evidence | Status |
| ---------------- | --- | -------- | ------ |
| M7: `app.Run` not proven to use `DefaultTimeouts` | 19d3867 | `tests/app/http_hardening_test.go:229-251` `TestRunClosesConnectionOfClientThatStallsTheBody`. It shortens `app.DefaultTimeouts.Read` to 200 ms (`:231`), stalls a body on the real app, and fails at `:248` if the client read deadline hits (`ne.Timeout()`). M7 re-injected: killed. | Closed |
| M13 + spec-precision gap: `Retry-After` value unasserted | a1ab90d | `tests/modules/auth/controller/rate_limit_test.go:133` `got != "60"` (login); `:225` `got != "60"` (register); `:142-156` 39.5 s left -> `got != "40"` (ceil). M13 re-injected: killed. Extra mutant ceil -> floor: killed. | Closed |
| Stale "spec expects 422" comment | a1ab90d | `rate_limit_test.go:189-190` now matches the spec (401 `invalid_credentials`) | Closed |

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | Done | 32a481b |
| T2 | Done | e902d81 |
| T3 | Done | 56fb4e2 |
| T4 | Done | 9d26cd0 |
| T5 | Done | cb4d9aa |
| T6 | Done | cd2d983 |
| T7 | Done | 043bd93 |
| T8 | Done | 0479eab |
| T9 | Done | 836563b |
| T10 | Done | 09fa660; Retry-After precision fixed in a1ab90d |
| T11 | Done | b777391 |
| T12 | Done | 6958ed1 |
| T13 | Done | 4755c7e |
| T14 | Done | 9348de7; app-level timeout proof added in 19d3867 |

---

## Spec-Anchored Acceptance Criteria

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| HTTP-01 Bounded AC1: body > 1,048,576 bytes | 413 `payload_too_large`, no business logic | `tests/app/http_hardening_test.go:58` `resp.StatusCode != 413`; `:61` `errorCode == "payload_too_large"`; unit `tests/shared/httpx/response_test.go:177` `errors.Is(err, ErrPayloadTooLarge)`; `tests/shared/httpx/maxbody_test.go:46-50` `*http.MaxBytesError`, `Limit == 1048576` | PASS. "No business logic" holds because `DecodeJSON` returns before the service call (`src/modules/auth/controller/auth.go:122`) |
| HTTP-01 Bounded AC2: body <= 1 MiB processed | decodes as before | `tests/shared/httpx/maxbody_test.go:34-40` exactly 1048576 read, `err == nil`; `tests/shared/httpx/response_test.go:196-204` body of exactly `MaxBodyBytes` decodes | PASS |
| HTTP-02 Bounded AC3: timeouts 10/15/60 s + header 5 s | exact values, applied by the app | `tests/app/server_test.go:21` `DefaultTimeouts != want{5s,10s,15s,60s}`; `:35-46` each `NewServer` field; app applies them: `tests/app/http_hardening_test.go:248` | PASS |
| HTTP-02 Bounded AC4: slow body closed, no business logic | connection closed by server | `tests/app/http_hardening_test.go:246-249` real app closes a stalled `/auth/login` body; `tests/app/server_test.go:82` closed, `:85` handler did not complete | PASS |
| HTTP-03 Throttle AC1: 11th login same email+IP | 429 `rate_limited` + `Retry-After` whole seconds left | `tests/modules/auth/controller/rate_limit_test.go:126` 429; `:129` `rate_limited`; `:133` `Retry-After == "60"`; `:154` `"40"` with 39.5 s left; app `tests/app/http_hardening_test.go:91` 429, `:94` Retry-After `>= 1` | PASS |
| HTTP-04 Throttle AC2: 6th register same IP | 429 `rate_limited` + `Retry-After` | `rate_limit_test.go:219` 429; `:222` `rate_limited`; `:225` `Retry-After == "60"`; app `http_hardening_test.go:134`, `:207-208` | PASS |
| HTTP-05 Throttle AC3: 429 never hashes or queries the DB | hasher + repo call count unchanged | `rate_limit_test.go:136` and `:228` `after != before` on combined hasher+repository counter | PASS |
| HTTP-03 Throttle AC4: new window accepts again | allowed after window | `tests/shared/ratelimit/limiter_test.go:60-62` `ok` after `Advance(time.Minute)`; `rate_limit_test.go:236-238` register 201 after window | PASS |
| HTTP-03 Throttle AC5: pair independence | other IP / other email not consumed | `rate_limit_test.go:169` same email other IP 401; `:172` other email same IP 401; `:184` normalized variants share a counter; app `http_hardening_test.go:222` | PASS |
| HTTP-06 Throttle AC6: IP from RemoteAddr host | host part | `tests/shared/httpx/clientip_test.go:26-28`; `:48` trust off ignores XFF | PASS |
| HTTP-06 Throttle AC7: trusted right-most XFF | right-most entry | `clientip_test.go:49` `a, b, c` -> `c`; `:50` trimmed; app `http_hardening_test.go:207-211` | PASS |
| HTTP-07 Throttle AC8: evict expired entries | `Len()` drops | `limiter_test.go:104` `Len() != 1` after window + sweep | PASS |
| HTTP-08 Headers AC1: nosniff on every response | `nosniff` on 200/401/404/413/429/500 | `tests/shared/httpx/headers_test.go:30` across 6 statuses, `:44` when nothing is written; app `http_hardening_test.go:141` on 200/401/404/413/429 | PASS |
| HTTP-08 Headers AC2: `Cache-Control: no-store` | `no-store` | `headers_test.go:33`, `:47`; app `http_hardening_test.go:144` | PASS |
| HTTP-09 Request id AC1: 32 lowercase hex, fresh | `^[0-9a-f]{32}$`, distinct | `tests/shared/httpx/requestid_test.go:32`; `:41`; app `http_hardening_test.go:148` | PASS |
| HTTP-09 Request id AC2: `request_id` in request log | log field equals header | `tests/shared/httpx/logging_test.go` `TestLoggingIncludesRequestIDMatchingResponseHeader` `line["request_id"] != header`; app `http_hardening_test.go:151` | PASS |
| HTTP-09 Request id AC3: inbound header ignored | own id generated | `requestid_test.go:50`, `:53` | PASS |
| HTTP-10 Audit AC4: `login_failed` warn, request_id + client IP, no secrets | exactly 1 WARN line | `tests/modules/auth/controller/audit_log_test.go:57` 1 line; `:60` WARN; `:63` request_id == header; `:66` client_ip `10.0.0.1`; `:139-141` secrets absent; app `http_hardening_test.go:99-105` | PASS |
| HTTP-10 Audit AC5: `rate_limited` warn with request_id, route, client IP | exactly 1 WARN line | `audit_log_test.go:86`, `:89`, `:92`, `:95` route `/auth/login`, `:98`; `:121` register route | PASS |
| HTTP-11 CORS AC1: allowed origin echoed + `Vary: Origin` | exact origin, `Vary: Origin` | `tests/shared/httpx/cors_test.go:54`, `:57` | PASS |
| HTTP-11 CORS AC2: allowed preflight | 204, methods, headers, max-age 600, no auth | `cors_test.go:96`; `:99-110`; `:111` inner not called; app `http_hardening_test.go:169-176` | PASS |
| HTTP-11 CORS AC3: absent/null/other host -> no Allow-* | none | `cors_test.go:67-83` | PASS |
| HTTP-11 CORS AC4: disallowed preflight | 204, no Allow-*, no auth | `cors_test.go:122`, `:125`, `:128`; app `http_hardening_test.go:180-186` | PASS |
| HTTP-11 CORS AC5: never Allow-Credentials | absent | `cors_test.go:156` | PASS |
| HTTP-11 CORS AC6: non-OPTIONS keeps 401/404/429 + CORS headers | status kept, Allow-Origin added | `cors_test.go:174`, `:177`; `:139-143` OPTIONS without request method reaches inner; app `http_hardening_test.go:190` | PASS |

**Edge cases**

- [x] Invalid JSON > 1 MiB -> 413: `tests/shared/httpx/response_test.go:182-186`; small invalid JSON is still 400 at `:189-193`.
- [x] XFF absent with trust on -> RemoteAddr: `clientip_test.go:51-52`.
- [x] Empty login email throttled per IP, 401 for the first 10: `rate_limit_test.go:194` 401 x10; `:199` 11th 429; `:202` other IP 401.
- [x] Concurrent same key never loses an increment: `limiter_test.go:125` `allowed == 50` of 200; passes under `-race`.

**Status**: All 25 ACs and 4 edge cases are covered with spec-matching assertions. No open spec-precision gaps.

---

## Discrimination Sensor

Scratch: `git worktree add --detach <scratchpad>/wt HEAD`. Tests run: `go test -count=1 ./tests/app/... ./tests/shared/... ./tests/modules/auth/...`. The real-tree `git status --porcelain` baseline (validation.md untracked, LESSONS.md and lessons.json modified) matched after `git worktree remove --force` on both passes.

| Mutation | File:line | Description | Pass 1 | Re-verify |
| -------- | --------- | ----------- | ------ | --------- |
| M1 | `src/app/app.go:64` | `WithRateLimits` replaced by a no-op option | Killed | - |
| M2 | `src/app/app.go:86` | `SecurityHeaders` removed from chain | Killed | - |
| M3 | `src/app/app.go:84-85` | Logging moved outside RequestID | Killed | Killed |
| M4 | `src/app/app.go:67` | `TrustForwardedFor` ignored | Killed | - |
| M5 | `src/app/app.go:36` | `loginLimit` 10 -> 11 | Killed | - |
| M6 | `src/app/app.go:37` | `registerLimit` 5 -> 6 | Killed | - |
| M7 | `src/app/app.go:90` | `NewServer(..., Timeouts{})` instead of `DefaultTimeouts` | Survived | Killed (`TestRunClosesConnectionOfClientThatStallsTheBody`) |
| M8 | `src/app/app.go:87` | `CORS` removed from chain | Killed | - |
| M9 | `src/app/app.go:88` | `MaxBody` removed from chain | Killed | Killed |
| M10 | `src/shared/httpx/clientip.go:17` | XFF right-most -> left-most | Killed | - |
| M11 | `src/shared/httpx/cors.go:50` | host exact match -> `localhost` prefix match | Killed | - |
| M12 | `src/shared/httpx/maxbody.go:13` | limit -> limit+1 | Killed | - |
| M13 | `src/modules/auth/controller/auth.go:70` | `Retry-After` always 1 | Survived | Killed (3 controller tests) |
| M14 | `src/modules/auth/controller/auth.go:127` | login key not lowercased | Killed | - |
| M15 | `src/shared/ratelimit/limiter.go:48` | `count >= limit` -> `count > limit` | Killed | Killed |
| M16 | `src/shared/ratelimit/limiter.go:68` | sweep never deletes | Killed | - |
| M17 | `src/modules/auth/controller/auth.go:70` | `math.Ceil` -> `math.Floor` | - | Killed (`TestRetryAfterRoundsUpTheTimeLeftInTheWindow`) |

**Sensor depth**: P0-full (auth/throttle critical path), 17 distinct manual fault injections
**Result**: All 17 distinct mutants are now killed: the 14 killed on the first pass plus M7, M13 and M17 killed on re-verify. PASS

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | PASS |
| Surgical changes | PASS. The fix commits touch only test files |
| No scope creep | PASS |
| Matches patterns | PASS. `apperr` sentinels, `httpx` middleware, `getenv` config, tests in `back-end/tests/` |
| Spec-anchored outcome check | PASS. `Retry-After` is now asserted on the exact value |
| Per-layer Coverage Expectation | PASS. Every wired behavior, including timeouts, is observable from the app tests |
| Every test maps to a spec requirement | PASS |
| Documented guidelines followed: `CLAUDE.md` (Development workflow) | PASS |

Note: `TestRunClosesConnectionOfClientThatStallsTheBody` mutates the package var `app.DefaultTimeouts` and restores it in `t.Cleanup`. This is safe because `tests/app` does not use `t.Parallel`. It would need revisiting if parallel tests are added.

---

## Gate Check

- **Gate command**: `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...`, plus `go test -race ./tests/shared/ratelimit/...`
- **Result**: exit 0. 205 top-level tests (328 runs with subtests) passed, 0 failed, 0 skipped. All 18 packages ok, including testcontainers PostgreSQL. The `-race` run was ok.
- **Test count before feature** (77712df): 153
- **Test count after feature**: 205
- **Delta**: +52 new tests. None deleted. Assertions were strengthened (Retry-After `>= 1` -> exact).
- **Skipped tests**: none
- **Failures**: none

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| HTTP-01 .. HTTP-09, HTTP-11 | Pending | Verified |
| HTTP-10 | Done | Verified |

---

## Summary

**Overall**: Ready

**Spec-anchored check**: 25/25 ACs + 4/4 edge cases matched the spec outcome; 0 open spec-precision gaps
**Sensor**: 17/17 distinct mutants killed. Pass 1 killed 14 of 16; the re-verify killed M7, M13 and the new M17.
**Gate**: 205 passed, 0 failed

**What works**: 1 MiB body limit and 413 mapping, server timeouts applied by the app, login/register throttle with exact `Retry-After`, XFF trust, limiter boundary, sweep and concurrency, security headers, request id and log correlation, audit lines without secrets, localhost-only CORS.

**Issues found**: none open.

**Next steps**: feature done; open the PR when the user asks.

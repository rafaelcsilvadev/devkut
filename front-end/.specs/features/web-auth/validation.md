# Web Auth Validation

**Date**: 2026-12-15
**Spec**: `.specs/features/web-auth/spec.md` (committed; AUTH-02, AUTH-10, AUTH-15, AUTH-19 amended)
**Diff range**: `923c7b0..HEAD` (HEAD = `badbe0a`) scoped to `front-end/`. Working tree clean.
**Iteration**: 3 of 3
**Verifier**: independent pass (author ≠ verifier; this session did not write the code or the tests)

**Verdict**: PASS

F3 and F4 work. All 31 ACs have evidence and the build gate is green. The five survivors of iteration 2 (M30, M32-M35) are now killed, and two new trim mutants (M38, M39) die too. No mutant survives.

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1-T18 | ✅ Done | Unchanged since iteration 1 |
| F1 (non-form Content-Type test) | ✅ Done, committed | `212eb9f`; `tests/modules/auth/handler_login_test.go` |
| F2 (AUTH-15 other values) | ✅ Done, committed | `212eb9f` |
| F3 (value sent to the API for padded input) | ✅ Done, committed | `57e1829`; AUTH-02 and AUTH-10 amended |
| F4 (`registered=10`, `registered=1x`) | ✅ Done, committed | `212eb9f`; `handler_login_test.go:251` |

---

## Spec-Anchored Acceptance Criteria

Paths are relative to `front-end/`. The only test file that changed is `tests/modules/auth/handler_login_test.go`, and its citations below were recomputed. I spot-checked the other citations against the current files (`logout_view_test.go`, `login_view_test.go`, `handler_register_test.go:79-80`, `viewmodel_test.go`).

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AUTH-01 GET /register | 200, form of the mock, catalog text | `tests/modules/auth/handler_register_test.go:265,268` - `w.Code != 200`, `id="register-form"`; `tests/modules/auth/register_view_test.go:69-114` mock parity; `:147` sentinel | ✅ PASS |
| AUTH-02 valid POST /register | 303 to `/login?registered=1`, no cookie | `tests/modules/auth/handler_register_test.go:63,66,69` - 303, `Location`, no `Set-Cookie`; `:79-80` - `calls[0].Body != {"username":"rafa_01","email":"rafa@devkurt.io","password":"supersecret"}` | ✅ PASS |
| AUTH-03 username rule | 422, error by username, no API call | `tests/modules/auth/viewmodel_test.go:23-32` - 2/3/30/31, space, dash, accent, `"  abc  "` trimmed; `tests/modules/auth/handler_register_test.go:92,104,107,110` | ✅ PASS |
| AUTH-04 email rule | 422, error by email, no API call | `tests/modules/auth/viewmodel_test.go:44-68`; `tests/modules/auth/handler_register_test.go:93,104,107,110` | ✅ PASS |
| AUTH-05 password rule | 422 for <8 chars or >72 bytes | `tests/modules/auth/viewmodel_test.go:77-83`; `tests/modules/auth/handler_register_test.go:94,104,107,110`; M37 killed | ✅ PASS |
| AUTH-06 API 409 | 409, `role="alert"`, taken message | `tests/modules/auth/handler_register_test.go:121,124` | ✅ PASS |
| AUTH-07 API 422 | 422, generic alert, API message hidden | `tests/modules/auth/handler_register_test.go:133,137,140`; `tests/modules/auth/alerts_test.go:18-52` | ✅ PASS |
| AUTH-08 keep values, never password | username and email kept; no password | `tests/modules/auth/handler_register_test.go:201,205,207,210`; `tests/modules/auth/handler_login_test.go:140,143` - `rafa@devkurt.io` kept, `PW-MARKER-9` absent | ✅ PASS |
| AUTH-09 GET /login | 200, form of the mock | `tests/modules/auth/handler_login_test.go:241-243` - plain `/login` `w.Code != 200`; `tests/modules/auth/login_view_test.go:31-89` mock parity | ✅ PASS |
| AUTH-10 valid POST /login | 303 to `/` | `tests/modules/auth/handler_login_test.go:53,56` - `w.Code != 303`, `Location != "/"`; `:71,74` - path and exact JSON body; `:79` `TestLoginSendsTrimmedEmailAndUntouchedPassword` - padded email, `"   "` password (M32, M33 killed); `viewmodel_test.go:109` whitespace password accepted | ✅ PASS |
| AUTH-11 cookie attributes | `session=<token>`, HttpOnly, Lax, `/`, 86400 | `tests/modules/auth/handler_login_test.go:64,67` - name/value and `!c.HttpOnly \|\| c.SameSite != Lax \|\| c.Path != "/" \|\| c.MaxAge != 86400 \|\| c.Secure` | ✅ PASS |
| AUTH-12 COOKIE_SECURE | `Secure` only when true | `tests/modules/auth/handler_login_test.go:83` - `!cookies[0].Secure`; `tests/app/auth_wiring_test.go:302` | ✅ PASS |
| AUTH-13 empty login fields | 422, error by each empty field, no API call | `tests/modules/auth/handler_login_test.go:95-97,104,108,112` - spaces-only email, empty password, both; `tests/modules/auth/viewmodel_test.go:108-112` | ✅ PASS |
| AUTH-14 401 invalid_credentials | 401, one alert, no field named, no cookie | `tests/modules/auth/handler_login_test.go:127,130,134,137,148` | ✅ PASS |
| AUTH-15 toast (amended) | `registered=1` gives the "account created" text in `role="status"`; any other value or none gives no toast | `tests/modules/auth/handler_login_test.go:230` - "Conta criada. Entre para continuar."; `:251` - `registered=0`, `yes`, empty, `10`, `1x` give 200 and no "Conta criada"; `:242` - absent gives none; `tests/modules/auth/login_view_test.go:212-227` - role `status`, `is-visible`, exact text; M13 killed | ✅ PASS (M30 killed) |
| AUTH-16 API 429 | 429, alert with Retry-After seconds | `tests/modules/auth/handler_login_test.go:176,179,184,188` - both routes, "Tente de novo em 30 s." and the no-seconds text | ✅ PASS |
| AUTH-17 POST /logout | 303 `/login`, expiring cookie, no API call | `tests/modules/auth/handler_logout_test.go:25,28,36,39`; `tests/shared/session/session_test.go:56-74` | ✅ PASS |
| AUTH-18 GET /logout | 405, cookie kept | `tests/modules/auth/handler_logout_test.go:52,55` | ✅ PASS |
| AUTH-19 LogoutAction (amended) | POST `/logout` form, one `<button type="submit">`, catalog name | `tests/modules/auth/logout_view_test.go:17,21,24,29,32` - one form, `method != "post"`, `action != "/logout"`, `len(buttons) != 1`, `type != "submit"`; `:52` - text equals `i18n.T(ctx, "layout.logout")`; `:58-59` sentinel | ✅ PASS (iteration-1 spec-precision gap closed by the rewording) |
| AUTH-20 anonymous on protected route | 303 `/login`, handler not run | `tests/shared/session/protect_test.go:46-55` | ✅ PASS |
| AUTH-21 `HX-Request: true` | 200 + `HX-Redirect: /login` | `tests/shared/session/protect_test.go:60-74` | ✅ PASS |
| AUTH-22 cookie passes token | token in context, no API call | `tests/shared/session/protect_test.go:84-104`; `tests/app/auth_wiring_test.go:219` | ✅ PASS |
| AUTH-23 API 401 ends session | clear cookie, 303 or `HX-Redirect` | `tests/shared/session/unauthorized_test.go:31-52` | ✅ PASS (helper level, by design for F3) |
| AUTH-24 cookie on GET /login, /register | 303 to `/` | `tests/modules/auth/handler_login_test.go:247` - `w.Code != 303 \|\| Location != "/"`; `tests/modules/auth/handler_register_test.go:279,282` | ✅ PASS |
| AUTH-25 XFF = peer host | `203.0.113.7` | `tests/modules/auth/handler_login_test.go:277`; `tests/modules/auth/handler_register_test.go:298`; `tests/shared/apiclient/clientip_test.go:17-20` | ✅ PASS |
| AUTH-26 browser XFF dropped | `9.9.9.9` not forwarded | `tests/modules/auth/handler_login_test.go:273,277`; `tests/modules/auth/handler_register_test.go:291,298` | ✅ PASS |
| AUTH-27 5 s timeout, 503 | `DefaultTimeout`, 503 page via production wiring | `tests/app/auth_wiring_test.go:128,131,157,160`; `tests/modules/auth/handler_login_test.go:201` - 503 and "Serviço indisponível" | ✅ PASS |
| AUTH-28 body over 64 KiB | 413 page, no API call | `tests/modules/auth/handler_register_test.go:236,247,250,253`; `tests/modules/auth/handler_login_test.go:262,265` | ✅ PASS |
| AUTH-29 no secret in logs or bodies | password and token only in `Set-Cookie` | `tests/app/auth_wiring_test.go:247,250,279,283` | ✅ PASS |
| AUTH-30 ARIA | `aria-invalid`, `aria-describedby`, `role="alert"` | `tests/modules/auth/register_view_test.go:175-222`; `tests/modules/auth/login_view_test.go:143-186` | ✅ PASS |
| AUTH-31 bad COOKIE_SECURE | reason printed, exit 1 | `tests/cmd/main_test.go:103,106,109,111`; `tests/shared/config/config_test.go:101-110` | ✅ PASS |

**Status**: ✅ All 31 ACs covered, 0 spec-precision gaps. AUTH-02 and AUTH-10 now state the value sent to the API, and the tests assert it for padded input.

---

## Discrimination Sensor

The sensor ran in a temporary `git worktree` at `HEAD` (`badbe0a`) under the scratchpad; no `git stash`. Each mutant was applied with `sed`, run with `go tool templ generate && go test -count=1 ./tests/...`, then reverted with `git checkout -- src`. The worktree was removed afterwards. The real tree's `git status --porcelain` was empty before and after.

| Mutation | File:line | Description | Killed? |
| -------- | --------- | ----------- | ------- |
| M30 | `src/modules/auth/handler_login.go:17` | `registered == "1"` → `HasPrefix(registered, "1")` | ✅ `TestLoginPageToastAndRedirect` |
| M32 | `src/modules/auth/handler_login.go:26` | login no longer trims the e-mail (`strings.Clone`) | ✅ `TestLoginSendsTrimmedEmailAndUntouchedPassword` |
| M33 | `src/modules/auth/viewmodel.go:55` | `ValidateLogin` rejects a whitespace-only password | ✅ `TestLoginSendsTrimmedEmailAndUntouchedPassword`, `TestValidateLogin` |
| M34 | `src/modules/auth/handler.go:78` | register trims the password | ✅ `TestRegisterSendsTrimmedFieldsAndUntouchedPassword` |
| M35 | `src/modules/auth/handler.go:76` | register no longer trims the username | ✅ `TestRegisterSendsTrimmedFieldsAndUntouchedPassword` |
| M38 | `src/modules/auth/handler.go:77` | register no longer trims the e-mail | ✅ `TestRegisterSendsTrimmedFieldsAndUntouchedPassword` |
| M39 | `src/modules/auth/viewmodel.go:37` | username rule checks the untrimmed value | ✅ `TestValidateRegister_Username` |

A first M32 build failed (`"strings" imported and not used`), so it was not counted; it was rebuilt with `strings.Clone` and killed by a test failure, not a build error.

M1-M29, M31, M36, M37 from iterations 1 and 2 were not re-run: production code has not changed since iteration 1 and the suite only gained tests.

**Sensor depth**: P0-full, manual (no Go mutation tool in the repo). This iteration: 7/7 killed. Cumulative: 39 distinct mutants, 39/39 killed.
**Result**: PASS ✅

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | ✅ Iterations 2 and 3 changed tests and spec only |
| Surgical changes | ✅ `git diff 923c7b0..HEAD` for the fixes: 4 files (`spec.md`, 3 test files); no production file touched |
| No scope creep | ✅ |
| Matches patterns | ✅ New tests reuse the existing helpers and table + `t.Run` style |
| Spec-anchored outcome check (asserted values match spec) | ✅ AUTH-02 and AUTH-10 state the value sent; tests assert it |
| Per-layer Coverage Expectation met (domain 1:1 ACs; routes happy+edge+error) | ✅ Route tests send padded input (`handler_register_test.go:59`, `handler_login_test.go:79`); AUTH-15 negatives include `10` and `1x` |
| Every test maps to a spec requirement - no unclaimed tests | ✅ New tests map to AUTH-02, AUTH-10, AUTH-15 and the non-form edge case |
| Documented guidelines followed: root `CLAUDE.md` (tests in `tests/`), F1 test style | ✅ |

Minor observation (carried, no fix task): the register non-form case (`handler_login_test.go:288`) asserts the username and e-mail errors but not the password error.

---

## Edge Cases

- [x] Non-form `Content-Type` on `/login` and `/register` gives `422`, the empty-field errors and 0 API hits: `tests/modules/auth/handler_login_test.go:303,307,311` for `application/json` and `text/plain`; M29 and M31 killed.
- [x] API unreachable gives `503`: `tests/modules/auth/handler_login_test.go:201`, `tests/modules/auth/handler_register_test.go:178`.
- [x] Cookie with a rejected token: `tests/shared/session/unauthorized_test.go:31-52`.
- [x] Two concurrent logins: no shared state, no requirement.

---

## Gate Check

- **Gate command**: `go tool templ generate && gofmt -l . | (! grep .) && go vet ./... && go build ./... && go test ./... && git diff --quiet HEAD -- ui` (the Build gate in `tasks.md`), run from `front-end/` with `-count=1`
- **Result**: exit 0. 169 top-level tests and 124 subtests passed, 0 failed, 0 skipped. `gofmt -l` empty, `go vet` clean, `ui/` diff empty.
- **Test count before feature** (`923c7b0`): 85 top-level, 29 subtests (114)
- **Test count after feature**: 169 top-level, 124 subtests (293)
- **Delta vs iteration 2**: +2 top-level (`TestRegisterSendsTrimmedFieldsAndUntouchedPassword`, `TestLoginSendsTrimmedEmailAndUntouchedPassword`), +1 subtest. No test deleted or weakened.
- **Skipped tests**: none
- **Failures**: none

---

## Fix Plans

None open. F3 and F4 from iteration 2 are done (`212eb9f`, `57e1829`) and re-verified: M30, M32, M33, M34, M35 are killed.

Observations: all three closed after the iteration-3 verdict (tests only, no production change). The AUTH-27 wiring test now asserts "Serviço indisponível", the register non-form case asserts the password error, and `tasks.md` is marked complete. Both new assertions fail when the catalog text is broken.

---

## Requirement Traceability Update

These statuses are proposed only. The Verifier did not edit `spec.md`.

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| AUTH-01..AUTH-31 | Pending | ✅ Verified (proposed; `spec.md` not edited by the Verifier) |
| Edge case: non-form Content-Type | ❌ Needs Fix | ✅ Verified |

---

## Summary

**Overall**: ✅ Ready

**Spec-anchored check**: 31/31 ACs have evidence; 0 spec-precision gaps.
**Sensor**: 7/7 killed this iteration; cumulative 39/39.
**Gate**: 169 top-level tests and 124 subtests passed, 0 failed.

**What works**: register, login, logout, the protect wrapper, client IP forwarding and hardening, each pinned by a test that dies under mutation.

**Issues found**: none. The three minor observations were closed afterwards.

**Next step**: open the PR (ask first).

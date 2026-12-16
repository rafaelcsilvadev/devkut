# Web Auth Validation

**Date**: 2026-12-15
**Spec**: `.specs/features/web-auth/spec.md` (working tree, with the uncommitted F2 amendments to AUTH-15 and AUTH-19)
**Diff range**: `923c7b0..HEAD` (HEAD = `4364291`) scoped to `front-end/`, plus the uncommitted working-tree changes in `spec.md` and `tests/modules/auth/handler_login_test.go` (iteration-1 fix tasks F1 and F2). Production code unchanged since iteration 1.
**Iteration**: 2 of 3
**Verifier**: independent sub-agent (author ≠ verifier)

**Verdict**: FAIL

F1 and F2 work: M13 and M29 are now killed, and AUTH-15 and AUTH-19 now state outcomes a test can check. All 31 ACs have evidence and the build gate is green. Five of the eight new mutants survive, though. Four of them show that no test pins **which value reaches the API** when an input has leading or trailing spaces (trimmed username and email, password sent unchanged). The fifth shows the AUTH-15 test does not reject values that start with `1` (for example `registered=10`).

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1-T18 | ✅ Done | Unchanged since iteration 1 |
| F1 (non-form Content-Type test) | ✅ Done, uncommitted | `tests/modules/auth/handler_login_test.go:282-317`; M29 killed |
| F2 (AUTH-15 other values) | ✅ Done, uncommitted | `spec.md` AUTH-15 amended; `tests/modules/auth/handler_login_test.go:234-239`; M13 killed |
| AUTH-19 rewording (iteration-1 observation) | ✅ Done, uncommitted | `spec.md` AUTH-19 now says "one `<button type="submit">` (native Enter/Space activation)" |

---

## Spec-Anchored Acceptance Criteria

Paths are relative to `front-end/`. The only test file that changed is `tests/modules/auth/handler_login_test.go`, and its citations below were recomputed. I spot-checked the other citations against the current files (`logout_view_test.go`, `login_view_test.go`, `handler_register_test.go:79-80`, `viewmodel_test.go`).

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AUTH-01 GET /register | 200, form of the mock, catalog text | `tests/modules/auth/handler_register_test.go:265,268` - `w.Code != 200`, `id="register-form"`; `tests/modules/auth/register_view_test.go:69-114` mock parity; `:147` sentinel | ✅ PASS |
| AUTH-02 valid POST /register | 303 to `/login?registered=1`, no cookie | `tests/modules/auth/handler_register_test.go:63,66,69` - 303, `Location`, no `Set-Cookie`; `:79-80` - `calls[0].Body != {"username":"rafa_01","email":"rafa@devkurt.io","password":"supersecret"}` | ✅ PASS (but the value sent for padded input is unpinned, see M34/M35) |
| AUTH-03 username rule | 422, error by username, no API call | `tests/modules/auth/viewmodel_test.go:23-32` - 2/3/30/31, space, dash, accent, `"  abc  "` trimmed; `tests/modules/auth/handler_register_test.go:92,104,107,110` | ✅ PASS |
| AUTH-04 email rule | 422, error by email, no API call | `tests/modules/auth/viewmodel_test.go:44-68`; `tests/modules/auth/handler_register_test.go:93,104,107,110` | ✅ PASS |
| AUTH-05 password rule | 422 for <8 chars or >72 bytes | `tests/modules/auth/viewmodel_test.go:77-83`; `tests/modules/auth/handler_register_test.go:94,104,107,110`; M37 killed | ✅ PASS |
| AUTH-06 API 409 | 409, `role="alert"`, taken message | `tests/modules/auth/handler_register_test.go:121,124` | ✅ PASS |
| AUTH-07 API 422 | 422, generic alert, API message hidden | `tests/modules/auth/handler_register_test.go:133,137,140`; `tests/modules/auth/alerts_test.go:18-52` | ✅ PASS |
| AUTH-08 keep values, never password | username and email kept; no password | `tests/modules/auth/handler_register_test.go:201,205,207,210`; `tests/modules/auth/handler_login_test.go:140,143` - `rafa@devkurt.io` kept, `PW-MARKER-9` absent | ✅ PASS |
| AUTH-09 GET /login | 200, form of the mock | `tests/modules/auth/handler_login_test.go:241-243` - plain `/login` `w.Code != 200`; `tests/modules/auth/login_view_test.go:31-89` mock parity | ✅ PASS |
| AUTH-10 valid POST /login | 303 to `/` | `tests/modules/auth/handler_login_test.go:53,56` - `w.Code != 303`, `Location != "/"`; `:71,74` - path and exact JSON body | ✅ PASS (whitespace-only password not tested, see M33) |
| AUTH-11 cookie attributes | `session=<token>`, HttpOnly, Lax, `/`, 86400 | `tests/modules/auth/handler_login_test.go:64,67` - name/value and `!c.HttpOnly \|\| c.SameSite != Lax \|\| c.Path != "/" \|\| c.MaxAge != 86400 \|\| c.Secure` | ✅ PASS |
| AUTH-12 COOKIE_SECURE | `Secure` only when true | `tests/modules/auth/handler_login_test.go:83` - `!cookies[0].Secure`; `tests/app/auth_wiring_test.go:302` | ✅ PASS |
| AUTH-13 empty login fields | 422, error by each empty field, no API call | `tests/modules/auth/handler_login_test.go:95-97,104,108,112` - spaces-only email, empty password, both; `tests/modules/auth/viewmodel_test.go:108-112` | ✅ PASS |
| AUTH-14 401 invalid_credentials | 401, one alert, no field named, no cookie | `tests/modules/auth/handler_login_test.go:127,130,134,137,148` | ✅ PASS |
| AUTH-15 toast (amended) | `registered=1` gives the "account created" text in `role="status"`; any other value or none gives no toast | `tests/modules/auth/handler_login_test.go:230` - "Conta criada. Entre para continuar."; `:234-238` - `registered=0`, `yes`, empty give 200 and no "Conta criada"; `:242` - absent gives none; `tests/modules/auth/login_view_test.go:212-227` - role `status`, `is-visible`, exact text; M13 killed | ⚠️ PASS with weak discrimination: M30 (`HasPrefix "1"`) survives, so `registered=10` is unpinned |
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

**Status**: All 31 ACs have evidence. ⚠️ One spec-precision gap: no AC says which value the web sends to the API for padded input (AUTH-02, AUTH-10). AUTH-03 and AUTH-04 trim only for validation, and AUTH-13 trims only the email for the emptiness check. Mutants M32 to M35 survive in that gap.

**Payload/conjunction check**: AUTH-02 and AUTH-10 assert the exact JSON body, but only for unpadded input. That is why the trim mutants survive. The other conjunctions hold, as in iteration 1.

---

## Discrimination Sensor

The sensor ran in a temporary `git worktree` at `HEAD` under the scratchpad. The uncommitted `spec.md` and `handler_login_test.go` were copied in, and no `git stash` was used. Each mutant was applied, checked with `go vet ./src/... && go test -count=1 ./tests/...`, then reverted with `git checkout` inside the worktree. The real tree's `git status --porcelain` was identical before and after (5 entries: the 4 `M` files and the untracked `validation.md`).

| Mutation | File:line | Description | Killed? |
| -------- | --------- | ----------- | ------- |
| M13 (re-run) | `src/modules/auth/handler_login.go:17` | `registered == "1"` → `registered != ""` | ✅ `TestLoginPageToastAndRedirect` |
| M29 (re-run) | `src/modules/auth/handler.go:44` | `readForm` answers 500 when `Content-Type` is not `application/x-www-form-urlencoded` | ✅ `TestAuthPostWithNonFormContentTypeAnswers422WithoutCallingAPI` |
| M30 | `src/modules/auth/handler_login.go:17` | `registered == "1"` → `strings.HasPrefix(registered, "1")` | ❌ Survived (`?registered=10` shows the toast; fix F4) |
| M31 | `src/modules/auth/handler.go:44` | `readForm` answers 400 for a non-form `Content-Type` | ✅ `TestAuthPostWithNonFormContentTypeAnswers422WithoutCallingAPI` |
| M32 | `src/modules/auth/handler_login.go:26` | login no longer trims the e-mail (the API gets `"  a@b.co "`) | ❌ Survived (spec-precision gap; fix F3) |
| M33 | `src/modules/auth/viewmodel.go:55` | `ValidateLogin` rejects a whitespace-only password (`TrimSpace(password) == ""`) | ❌ Survived (breaks AUTH-10/AUTH-13: the password is not trimmed; fix F3) |
| M34 | `src/modules/auth/handler.go:78` | register trims the password before calling the API | ❌ Survived (padded passwords register differently from how login sends them; fix F3) |
| M35 | `src/modules/auth/handler.go:76` | register no longer trims the username (validation passes, the API gets `"  rafa_01  "`) | ❌ Survived (spec-precision gap; fix F3) |
| M36 | `src/modules/auth/handler_login.go:47` | handled API alert rendered with 200 instead of `alert.Status` | ✅ `TestLoginInvalidCredentialsAnswer401WithOneAlert`, `TestRateLimitedShowsRetryAfterSeconds` |
| M37 | `src/modules/auth/viewmodel.go:43` | an empty register password skips the length rule | ✅ `TestValidateRegister_Password` |

The first M32 build failed (`"strings" imported and not used`). It was rebuilt as `strings.Clone(...)` and counted once.

M1-M12 and M14-M28 from iteration 1 were not re-run. Production code is unchanged and the suite only gained tests, so a mutant killed then is still killed.

**Sensor depth**: P0-full, manual (no Go mutation tool in the repo). This iteration ran 10 mutations (2 re-runs and 8 new). Across both iterations: 37 distinct mutants.
**Result**: this iteration 5/10 killed. Cumulative 32/37 killed. FAIL ❌ (M30, M32, M33, M34, M35 survived)

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | ✅ The fixes are test-only, plus two spec sentences |
| Surgical changes | ✅ `git diff HEAD --stat`: `spec.md` +2 -2, `handler_login_test.go` +44. No production file touched |
| No scope creep | ✅ |
| Matches patterns | ✅ The new test uses the existing `tokenAPI`, `newAuthMux` and table + `t.Run` style |
| Spec-anchored outcome check (asserted values match spec) | ⚠️ Values sent to the API for padded input are not specified (M32-M35) |
| Per-layer Coverage Expectation met (domain 1:1 ACs; routes happy+edge+error) | ⚠️ No route test sends padded input; the AUTH-15 negative list misses values that start with `1` |
| Every test maps to a spec requirement - no unclaimed tests | ✅ The new test maps to the non-form Content-Type edge case |
| Documented guidelines followed: root `CLAUDE.md` (tests in `tests/`), F1 test style | ✅ |

Minor observation: the register non-form case (`handler_login_test.go:288`) asserts the username and e-mail errors but not the password error ("A senha deve ter pelo menos 8 caracteres e no máximo 72 bytes."). The edge case says "the field errors of empty fields". Adding it is cheap, but no mutant of mine survived because of it.

---

## Edge Cases

- [x] Non-form `Content-Type` on `/login` and `/register` gives `422`, the empty-field errors and 0 API hits: `tests/modules/auth/handler_login_test.go:303,307,311` for `application/json` and `text/plain`; M29 and M31 killed.
- [x] API unreachable gives `503`: `tests/modules/auth/handler_login_test.go:201`, `tests/modules/auth/handler_register_test.go:178`.
- [x] Cookie with a rejected token: `tests/shared/session/unauthorized_test.go:31-52`.
- [x] Two concurrent logins: no shared state, no requirement.

---

## Gate Check

- **Gate command**: `go tool templ generate && gofmt -l . | (! grep .) && go vet ./... && go build ./... && go test ./... && git diff --quiet HEAD -- ui` (the Build gate in `tasks.md`), run from `front-end/` with `-count=1`
- **Result**: exit 0. 167 top-level tests and 123 subtests passed (290 passing result lines), 0 failed, 0 skipped. `gofmt -l` empty, `go vet` clean, `ui/` diff empty.
- **Test count before feature** (`923c7b0`, from iteration 1): 85 top-level, 29 subtests (114)
- **Test count after feature**: 167 top-level, 123 subtests (290)
- **Delta vs iteration 1**: +1 top-level (`TestAuthPostWithNonFormContentTypeAnswers422WithoutCallingAPI`), +4 subtests. `TestLoginPageToastAndRedirect` was extended. No test deleted or weakened.
- **Skipped tests**: none
- **Failures**: none

---

## Fix Plans

### Fix 3 (F3): Which value reaches the API for padded input

- **Root cause**: The spec trims the username and e-mail for validation (AUTH-03, AUTH-04, AUTH-13), but no AC says what the web sends to the API. No test sends padded input, so mutants M32 to M35 survive. M34 is a real bug if it ever ships: register would store a trimmed password while login sends it untrimmed, so the user could not log in. M33 would turn away a whitespace-only password that AUTH-10 says must reach the API.
- **Fix task**:
  1. Spec: amend AUTH-02 and AUTH-10, or add one AC, so the web SHALL send the trimmed `username` and `email` and the `password` byte for byte to the API.
  2. In `tests/modules/auth/handler_register_test.go`, post `username="  rafa_01  "`, `email=" rafa@devkurt.io "`, `password="  supersecret  "`. Assert 303 and the API body `{"username":"rafa_01","email":"rafa@devkurt.io","password":"  supersecret  "}`.
  3. In `tests/modules/auth/handler_login_test.go`, post `email=" rafa@devkurt.io "` with `password="   "`. Assert 303 and the API body `{"email":"rafa@devkurt.io","password":"   "}`.
  4. Also add `{"whitespace password", "a@b.co", "   ", nil}` to `TestValidateLogin`.
- **Verify**: re-run M32, M33, M34 and M35; all must be killed.
- **Priority**: Major (M34 locks users out)

### Fix 4 (F4): `registered` values that start with `1`

- **Root cause**: The AUTH-15 negative list (`handler_login_test.go:234`) has `0`, `yes` and an empty value. A prefix match (M30) passes it.
- **Fix task**: add `/login?registered=10` and `/login?registered=1x` to the list at `tests/modules/auth/handler_login_test.go:234`.
- **Verify**: M30 is killed.
- **Priority**: Minor

### Observations (no fix task)

- Register non-form case: also assert the password error (see Code Quality).
- From iteration 1, still open: the AUTH-27 wiring test asserts only `<h1` and `lang`; the `tasks.md` header says `Status: Draft`.
- F1 and F2 are not committed yet. Commit them together with F3 and F4.

---

## Requirement Traceability Update

These statuses are proposed only. The Verifier did not edit `spec.md`.

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| AUTH-01, 03..09, 11..14, 16..31 | Pending | ✅ Verified |
| AUTH-19 | ⚠️ Spec-precision gap | ✅ Verified (reworded) |
| AUTH-15 | ⚠️ Spec-precision gap | ❌ Needs Fix (F4, M30) |
| AUTH-02, AUTH-10 | Pending | ❌ Needs Fix (F3, M32-M35: value sent to the API unspecified and untested) |
| Edge case: non-form Content-Type | ❌ Needs Fix | ✅ Verified |

---

## Summary

**Overall**: ❌ Not Ready (spec sentence and test additions needed; production code is likely already correct)

**Spec-anchored check**: 31/31 ACs have evidence. 1 spec-precision gap: the value sent to the API (AUTH-02, AUTH-10).
**Sensor**: 5/10 killed this iteration (M30, M32, M33, M34, M35 survived). Cumulative 32/37.
**Gate**: 167 top-level tests and 123 subtests passed, 0 failed

**What works**: F1 and F2 close the iteration-1 gaps: M13, M29 and M31 are killed, and AUTH-19 is checkable. The real tree stayed unchanged during the sensor run.

**Issues found**: F3 (trim and pass-through of input to the API, Major) and F4 (`registered` prefix, Minor).

**Next step**: apply F3 and F4 as a spec amendment plus test-only changes, then re-verify (iteration 3 of 3, the last before escalating).

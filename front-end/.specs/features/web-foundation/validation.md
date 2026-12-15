# Web Foundation Validation

**Date**: 2026-12-15
**Spec**: `.specs/features/web-foundation/spec.md` (as amended in the working tree: FND-15, FND-17, FND-23)
**Diff range**: `fc45cb1..HEAD` (HEAD = `1659d8c`) **plus the uncommitted working-tree changes** (`git diff HEAD`: `src/shared/apiclient/client.go`, `static/a11y.css`, `tests/app/router_test.go`, `tests/cmd/main_test.go`, `tests/shared/apiclient/client_test.go`, `tests/shared/apiclient/errors_test.go`, `tests/static/a11y_css_test.go`, `spec.md`, `tasks.md`), scoped to `front-end/`, branch `feat/ui-base-layout`
**Iteration**: re-verification 3 of 3 (iteration 1: FAIL, 13/17 killed; iteration 2: FAIL, N10 survived + FND-23 spec-precision gap)
**Verifier**: independent sub-agent (author ≠ verifier)

**Verdict**: PASS

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1-T18 | ✅ Done | Every task in `tasks.md` carries `**Status**: ✅ Done` (T9, T16 status lines are uncommitted) |
| Iteration-1 and iteration-2 fixes + spec amendments | ✅ Present, uncommitted | Must be committed before the feature closes |

---

## Spec-Anchored Acceptance Criteria

Re-derived independently from `spec.md`. Paths are relative to `front-end/`.

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| FND-01 listen on `PORT`, read `API_URL`, defaults | `PORT=3000`, `API_URL=http://localhost:8080` | `tests/shared/config/config_test.go:19-23` - `cfg.Port != "3000"`, `APIURL != "http://localhost:8080"`; `tests/cmd/main_test.go:112` - binary answers `/healthz` 200 on `PORT`; `tests/app/server_test.go:77` | ✅ PASS |
| FND-02 invalid `API_URL` → reason printed, exit 1 before listening | exit 1, stderr names `API_URL`, port closed | `tests/cmd/main_test.go:84` - `code != 1`; `:87` - stderr contains `API_URL`; `:90-92` - dial must fail; `tests/shared/config/config_test.go:57-72` (ftp, no scheme, no host, relative); mutants F9, F11 killed | ✅ PASS |
| FND-03 `GET /healthz` → 200 `{"status":"ok"}`, no API call | 200, exact body, 0 API calls | `tests/modules/ops/handler_test.go:25,28` - body `== {"status":"ok"}`; `tests/app/router_test.go:86,90,93` - `apiCalls != 0` | ✅ PASS |
| FND-04 SIGTERM or SIGINT → stop accepting, finish in-flight within 10 s | exit 0 ≤ 10 s for both signals; in-flight completes | `tests/cmd/main_test.go:118` - table `syscall.SIGTERM, os.Interrupt`; `:140` - `wait(cmd, 10*time.Second)`; `:145` - `code != 0`; `tests/app/server_test.go:126-135` - in-flight `418` completes, `:94` no accept after shutdown; mutants M9, F1 killed | ✅ PASS |
| FND-05 head, topbar, container, toast markup + classes of the mock | classes/structure of `ui/*.html` | `tests/shared/layout/layout_test.go:46-74` (topbar, logo, `main.container.stack`), `:77-93` (auth), `:131-162` (head, stylesheets in order), `:182-195` (toast) | ✅ PASS |
| FND-06 `GET /static/<file>` with content type; `/static/styles.css` = `ui/css/styles.css` | 200, `text/css`, byte-equal | `tests/app/router_test.go:162,165,168`; `tests/assets/assets_test.go:28-34`; edge `/static/../go.mod` → `router_test.go:178,181` 404, no `module devkurt` | ✅ PASS |
| FND-07 unknown path → 404 Portuguese page in layout, link to `/` | 404, layout audit, `a[href="/"]` in main | `tests/app/router_test.go:114,129` - `StatusNotFound`, `AuditStructure(doc, 1)`; `tests/shared/errorpage/errorpage_test.go:51,56-57,73-77` - status, audit, sentinel text, home link text `error.back_home`; mutant F14 killed | ✅ PASS |
| FND-08 handler panic → 500 Portuguese page in layout, no panic text | 500 + `text/html` layout page, no leak | `tests/app/router_test.go:193` - `StatusInternalServerError`; `:196` - no `secret-panic-text`; `:200` - `text/html`; `:207` - `AuditStructure(t, doc, 1)`; `errorpage_test.go:44-78` 500 row; mutant M5 killed | ✅ PASS |
| FND-09 `ui/` byte-for-byte unchanged | empty diff | `git diff --stat fc45cb1 -- front-end/ui` empty (working tree included); `Makefile:27` `git diff --quiet HEAD -- ui` passes in `make check` | ✅ PASS |
| FND-10 every user-facing string via catalog key | no literal visible text | `tests/testutil/testutil.go:114-139` `AssertSentinel`; used at `tests/shared/layout/layout_test.go:203`, `tests/shared/errorpage/errorpage_test.go:57` | ✅ PASS (brand `devkut` exempt as proper noun) |
| FND-11 `<html lang="pt-BR">` | `pt-BR` | `tests/shared/layout/layout_test.go:137` - `lang != "pt-BR"` | ✅ PASS |
| FND-12 missing key → key rendered + warning | key returned, one WARN naming it | `tests/shared/i18n/i18n_test.go:49,53,56` | ✅ PASS |
| FND-13 skip link first focusable, hidden until focus, targets `main#main` | first focusable `a[href=#main]`; off-screen until `:focus`; `main tabindex=-1` | `tests/testutil/testutil.go:167,208-213`; `tests/static/a11y_css_test.go:69-82`; `tests/shared/layout/layout_test.go:227` (Portuguese label); mutants F10, F13 killed | ✅ PASS |
| FND-14 `main`, `header` landmarks, exactly one `<h1>` | landmarks + h1 count | `tests/testutil/testutil.go:164,171`; `tests/shared/layout/layout_test.go:50-51,91` | ✅ PASS |
| FND-15 (amended) no positive `tabindex`; DOM = visual order is manual UAT | no `tabindex > 0` | `tests/testutil/testutil.go:179-182` - `i > 0` fails | ✅ PASS (manual UAT item not performed: no browser authorized) |
| FND-16 3 px solid brand outline on focus; no stylesheet removes it | `outline: 3px solid var(--brand)`; every `X:focus` outline removal restored on `X:focus-visible` | `tests/static/a11y_css_test.go:92` - `== "3px solid var(--brand)"`; `:125-130` - a11y.css never removes it; `:133-147` - styles.css removals restored; `static/a11y.css:26-30`; mutant M17 killed | ✅ PASS |
| FND-17 (amended) Enter on link, Enter/Space on button activate | native `a[href]` / `button` only | `tests/testutil/testutil.go:193-202` - only `a[href]` and `button` allowed | ✅ PASS (structural, native activation) |
| FND-18 accessible name + ≥ 24×24 px | name non-empty; `min-width/min-height: 24px` | `tests/testutil/testutil.go:203`; `tests/static/a11y_css_test.go:107` | ✅ PASS |
| FND-19 toast via `role="status"` without moving focus | `role=status`, `aria-live=polite` | `tests/shared/layout/layout_test.go:190,193` | ✅ PASS (no toast script yet) |
| FND-20 `Authorization: Bearer <token>`; body → `Content-Type: application/json` | exact headers; absent when not applicable | `tests/shared/apiclient/client_test.go:29` - `"Bearer abc"`; `:45`; `:64` - `"application/json"`; `:86`; mutants F4, F5 killed | ✅ PASS |
| FND-21 status ≥ 400 + error shape → `APIError{status, code, message}` | all three fields, boundary 400 | `tests/shared/apiclient/client_test.go:129` (400 boundary), `:151` - `Status`, `Code`, `RetryAfter`; `tests/shared/apiclient/errors_test.go:28,31,34` - `Message == "email is invalid"`; mutant M12 killed | ✅ PASS |
| FND-22 ≥ 400 + body not that shape → `APIError{status, "unknown"}` | `Code == "unknown"` for any non-conforming body, partial shapes included | `tests/shared/apiclient/errors_test.go:45` (plain text), `:53` (empty), `:61` (`{"message":"nope"}`), `:66-78` - `{"error":{"message":"x"}}` and `{"error":{}}` → `Status == 400 && Code == "unknown"`; `client_test.go:132`; mutants N10, F7 killed | ✅ PASS (was GAP) |
| FND-23 (amended) unreachable or no answer within 5 s → `ErrUnavailable`; callers build with `apiclient.DefaultTimeout` (5 s), wiring asserted by the first feature that creates a client | `ErrUnavailable` on refused connection and on timeout; `DefaultTimeout == 5s` | `tests/shared/apiclient/client_test.go:165` and `:182` - `errors.Is(err, ErrUnavailable)`; `:211` - `DefaultTimeout != 5*time.Second`; `:202,205` - caller cancel is not `ErrUnavailable`; `src/shared/apiclient/client.go:21`; mutants N20 (rerun), F6 killed | ✅ PASS (was spec-precision gap) - see judgment |
| FND-24 handler gets `ErrUnavailable` → 503 Portuguese page in layout | 503 + layout page | `tests/shared/errorpage/errorpage_test.go:44-78` (503 row), `TestFailMapsUnavailableTo503`; `tests/app/router_test.go:222` | ✅ PASS |
| FND-25 `429` → `Retry-After` in seconds | `RetryAfter == 30` | `tests/shared/apiclient/client_test.go:131,151`; `errors_test.go:88`; date form → 0 at `:101`; mutant F8 killed | ✅ PASS |
| FND-26 CSP, `nosniff`, `DENY` on every response | exact values | `tests/app/router_test.go:58-67` exact map on healthz, 404, 500, 503; `tests/shared/httpx/headers_test.go:20`; mutant F3 killed | ✅ PASS |
| FND-27 `Cache-Control: no-store` on HTML | `no-store` | `tests/shared/httpx/render_test.go:35`; `tests/app/router_test.go:118`; mutant F12 killed | ✅ PASS |
| FND-28 one `slog` line + `X-Request-Id` | method, path, status, duration_ms, request_id; header match | `tests/shared/httpx/observe_test.go:78-90`; `tests/app/router_test.go:138,145,148`; mutant F2 killed | ✅ PASS |
| FND-29 documented test command, non-zero on failure | exit ≠ 0 on failing test | `Makefile:10-11` (`templ generate` + `go test ./...`); every killed mutant made `go test ./...` exit 1 | ✅ PASS |

**FND-23 judgment**: The amended AC now states two precise things: (1) the client returns `ErrUnavailable` when the API is unreachable or the client timeout expires, and (2) the budget is the named constant `apiclient.DefaultTimeout = 5s`, which callers SHALL use. Both are asserted in F1: (1) at `client_test.go:165,182`, (2) at `client_test.go:211` (N20, 5 s → 6 s, killed). The remaining clause, that callers use the constant, has no subject in F1: `grep` over `src/` finds no call to `apiclient.New`, so there is no wiring to assert yet, and the AC now says so explicitly and names who asserts it. That is a scoped deferral, not an imprecise outcome. Judgment: matched. Carry-forward obligation (not a gap for F1): the `web-auth` spec (not written yet; `.specs/features/` holds only `web-foundation`) must include an AC + test that the client it builds uses `apiclient.DefaultTimeout`.

**Status**: ✅ All 29 ACs covered and matched to the spec-defined outcome; 0 spec-precision gaps

---

## Discrimination Sensor

Scratch: `git worktree add --detach /tmp/claude-1000/s/879324860549/scratchpad/wt HEAD`, then `git apply` of `git diff HEAD`; baseline `go test -count=1 ./...` green in the scratch. Per mutant (script `sensor.py`, exact-one-occurrence replace): `go tool templ generate && go vet ./... && go build ./...` (all 20 mutants compiled and vetted clean, so no kill is a compile error), then `go test -count=1 -timeout 90s ./...`; file restored after each mutant. Worktree removed with `git worktree remove --force` + `git worktree prune`; real tree `git status --porcelain` before = after (12 entries, identical).

| Mutation | File:line | Description | Killed? |
| -------- | --------- | ----------- | ------- |
| N10 (rerun) | `src/shared/apiclient/errors.go:43` | Dropped `&& payload.Error.Code != ""` | ✅ Killed - `TestNewAPIErrorPartialErrorShapeIsUnknown/{message_only,empty_object}` |
| M5 (rerun) | `src/app/router.go:42` | `onPanic` → plain `http.Error(w, "Internal Server Error", 500)` | ✅ Killed - `TestPanickingRouteAnswers500WithoutPanicText` |
| M9 (rerun) | `src/cmd/web/main.go:26` | Removed `os.Interrupt` from `signal.NotifyContext` | ✅ Killed - `TestShutdownSignalExitsZeroWithinTenSeconds/interrupt` |
| M12 (rerun) | `src/shared/apiclient/client.go:65` | `>= 400` → `> 400` | ✅ Killed - `TestDoMapsErrorStatusesToAPIError/400_boundary` |
| M17 (rerun) | `static/a11y.css:32` | Added `.btn:focus { outline: none; }` | ✅ Killed - `TestNoStylesheetRemovesTheFocusRing` |
| N20 (rerun) | `src/shared/apiclient/client.go:21` | `DefaultTimeout` 5 s → 6 s | ✅ Killed - `TestDefaultTimeoutIsFiveSeconds` |
| F1 | `src/app/app.go:18` | `shutdownTimeout` 10 s → 1 ms | ✅ Killed - `TestRunFinishesInFlightRequest` |
| F2 | `src/shared/httpx/observe.go:66` | Log `r.URL.RawQuery` instead of the path | ✅ Killed - router + observe log tests |
| F3 | `src/shared/httpx/headers.go:15` | `X-Frame-Options: DENY` → `SAMEORIGIN` | ✅ Killed - 6 header tests |
| F4 | `src/shared/apiclient/client.go:53` | `"Bearer "+token` → `"Bearer"+token` | ✅ Killed - `TestDoSendsBearerTokenWhenSet` |
| F5 | `src/shared/apiclient/client.go:49` | Always set `Content-Type` (`if true`) | ✅ Killed - `TestDoWithoutBodyOmitsContentType` |
| F6 | `src/shared/apiclient/client.go:58` | Caller cancel mapped to `ErrUnavailable` (ctx check disabled) | ✅ Killed - `TestDoReturnsContextCanceledWhenCallerCancels` |
| F7 | `src/shared/apiclient/errors.go:43` | Dropped `payload.Error != nil` guard | ✅ Killed - `TestNewAPIErrorOtherJSONShapeIsUnknown` (nil deref) |
| F8 | `src/shared/apiclient/errors.go:50` | `RetryAfter = secs * 1000` (ms instead of s) | ✅ Killed - `TestNewAPIErrorReadsRetryAfterSeconds`, client 429 row |
| F9 | `src/shared/config/config.go:41` | Dropped `u.Host == ""` check | ✅ Killed - `TestLoad_InvalidAPIURL/no_host` |
| F10 | `src/shared/layout/layout.templ:16` | Removed `tabindex="-1"` from `main#main` (App) | ✅ Killed - layout, errorpage and router audits |
| F11 | `src/cmd/web/main.go:23` | Config error exit code 1 → 2 | ✅ Killed - `TestInvalidAPIURLExitsOneAndNothingListens` |
| F12 | `src/shared/httpx/render.go:24` | Removed `Cache-Control: no-store` | ✅ Killed - `TestRenderWritesHeadersStatusAndBody`, router 404 test |
| F13 | `static/a11y.css:14` | `.skip-link:focus left` 8px → -8px (stays off-screen) | ✅ Killed - `TestSkipLinkIsOffScreenUntilFocused` |
| F14 | `src/shared/errorpage/errorpage.go:21` | 404 page uses the 500 title key | ✅ Killed - `TestWriteRendersLocalizedPageInTheBaseLayout/404` |

**Sensor depth**: expanded (5 reruns of former survivors incl. N10, 1 rerun of N20, 14 fresh mutants across shutdown, request log, security headers, apiclient headers/cancel/shape guard/Retry-After, config, layout focus target, exit code, cache header, skip-link CSS, error-page keys)
**Result**: 20/20 killed - PASS ✅

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | ✅ (whole WIP diff: +90 / -16; iteration-3 delta is one test + one spec sentence) |
| Surgical changes | ✅ (`ui/` untouched; production change limited to the `a11y.css` restore rule and the `DefaultTimeout` constant) |
| No scope creep | ✅ |
| Matches patterns | ✅ (new test mirrors the sibling `TestNewAPIError*IsUnknown` tests) |
| Spec-anchored outcome check (asserted values match spec) | ✅ |
| Per-layer Coverage Expectation met (domain 1:1 ACs; routes happy+edge+error) | ✅ |
| Every test maps to a spec requirement - no unclaimed tests | ✅ |
| Documented guidelines followed: `CLAUDE.md` (tests in `tests/`, small commits) | ✅ (fixes still uncommitted) |

---

## Edge Cases

- [x] `/static/../go.mod` is not served: `tests/app/router_test.go:178,181` - 404, no `module devkurt` in body.
- [x] API error body with the `error` object but no `code` (partial shape): `tests/shared/apiclient/errors_test.go:66-78` → `unknown`.

---

## Gate Check

- **Gate command**: `make check` in `front-end/` (= `go tool templ generate`, `gofmt -l .` empty, `go vet ./...`, `go build ./...`, `go test ./...`, `git diff --quiet HEAD -- ui`) - exit 0
- **Also run**: `go test ./... -count=1 -v` - exit 0, 11 test packages ok
- **Result**: 85 top-level tests passed (114 including subtests), 0 failed, 0 skipped
- **Test count before feature**: 0 (no Go code in `front-end/` at `fc45cb1`)
- **Test count after feature**: 85 top-level / 114 with subtests (iteration 2: 84 / 111)
- **Delta**: +1 top-level, +3 subtests since iteration 2 (`TestNewAPIErrorPartialErrorShapeIsUnknown` with 2 rows); no test removed or weakened
- **Skipped tests**: none
- **Failures**: none

---

## Fix Plans

None blocking. Open items:

- **Housekeeping**: commit the working-tree fixes (iterations 1-3) in small commits; they are verified here but not yet in history.
- **Carry-forward (web-auth)**: add an AC + test that the client `web-auth` builds uses `apiclient.DefaultTimeout` (FND-23 deferral).
- **Manual UAT (not performed, no browser authorized)**: FND-15 DOM order = visual order; Tab/Enter/Space on the 404 page.
- **Design open item (unchanged)**: brand text contrast about 4.0:1 on white (spec assumption, user's call).

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| FND-01..21, 24..29 | ✅ Verified (iteration 2) | ✅ Verified |
| FND-22 | ❌ Needs Fix (N10) | ✅ Verified |
| FND-23 | ⚠️ Spec-precision gap | ✅ Verified (wiring carried to `web-auth`) |

(Proposed; `spec.md` not edited by the Verifier.)

---

## Summary

**Overall**: ✅ Ready (after the fixes are committed)

**Spec-anchored check**: 29/29 ACs matched the spec outcome; 0 spec-precision gaps
**Sensor**: 20/20 mutations killed (N10, M5, M9, M12, M17, N20 reruns + 14 fresh)
**Gate**: `make check` exit 0; `go test ./... -count=1` exit 0; 85 top-level tests (114 with subtests) passed, 0 failed

**What works**: partial error shapes now map to `unknown`; FND-23 is precise (named 5 s constant, pinned) with the caller wiring explicitly deferred; all earlier fixes (SIGTERM/SIGINT, 500 layout page, focus ring restore, 400 boundary) still hold.

**Issues found**: none blocking.

**Next steps**: commit the working-tree changes; carry the FND-23 wiring AC into `web-auth`; offer the manual keyboard UAT.

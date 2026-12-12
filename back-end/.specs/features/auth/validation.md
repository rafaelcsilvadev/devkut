# Validation: Auth - PASS

**Date**: 2026-12-11 (iteration 2 of 3, re-verify after Fix 1)
**Spec**: `.specs/features/auth/spec.md`
**Diff range**: `42180dc^..a8a2bc8` (T1-T12 plus Fix 1 commit `a8a2bc8`, 13 commits)
**Verifier**: independent sub-agent (author != verifier)

**Verdict**: PASS - all 7 ACs and both edge cases have spec-anchored evidence; 15/15 mutants killed. Iteration 1 was FAIL (M10 survived on AUTH-06); Fix 1 closed it.

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | Done | migration applied by `app.Run` (`tests/app/app_test.go:98`) |
| T2 | Done | `PasswordHash` has `json:"-"` |
| T3 | Done | fake enforces email + case-insensitive username uniqueness |
| T4 | Done | real PostgreSQL via testcontainers |
| T5 | Done | - |
| T6 | Done | - |
| T7 | Done | - |
| T8 | Done | - |
| T9 | Done | - |
| T10 | Done | - |
| T11 | Done | - |
| T12 | Done | Fix 1 (`a8a2bc8`) adds `TestRunStoresBcryptHashOfPassword` |

---

## Spec-Anchored Acceptance Criteria

| Criterion | Spec-defined outcome | `file:line` + assertion | Status |
| --------- | -------------------- | ----------------------- | ------ |
| AUTH-01 register valid | 201, body `id`, `username`, `email`, no password data | `tests/modules/auth/controller/auth_test.go:66` `rec.Code != http.StatusCreated`; `:73` `body["username"] != "alice" \|\| body["email"] != "alice@example.com"`; `:76` `len(body) != 3`; `:79` body does not contain plaintext or hash. Service: `tests/modules/auth/service/register_test.go:55-69`. Real HTTP + DB: `tests/app/auth_wiring_test.go:77` `code != http.StatusCreated` | PASS |
| AUTH-02 duplicate email or username | 409 `already_exists` | `tests/modules/auth/controller/auth_test.go:91` `rec.Code != http.StatusConflict`; `:94` `got != "already_exists"`. Email case/space and username case: `tests/modules/auth/service/register_test.go:129` `errors.Is(err, apperr.ErrAlreadyExists)` (3 cases at :116-118). DB constraint: `tests/modules/auth/repository/user_test.go:115,127`. Real HTTP: `tests/app/auth_wiring_test.go:110` `code != http.StatusConflict` | PASS |
| AUTH-03 missing/empty/invalid input | 422 `validation_failed` | HTTP: `tests/modules/auth/controller/auth_test.go:109` `rec.Code != http.StatusUnprocessableEntity`; `:112` `got != "validation_failed"` (missing email, short password). Rules: `tests/modules/auth/service/register_test.go:41` `appErr.Code != "validation_failed"` over username 2/3/30/31 + charset + empty (:143-152), email (:183-191), password 7/8 chars, 72/73 bytes, empty (:219-226) | PASS |
| AUTH-04 login ok | 200 with JWT `token` valid 24h | `tests/modules/auth/controller/auth_test.go:126` `rec.Code != http.StatusOK`; `:130` `Verify(tok)` ok. Subject = user: `tests/modules/auth/service/login_test.go:58` `id != user.ID`. 24h: `tests/modules/auth/token/jwt_test.go:67` `claims.ExpiresAt == issued+24h`; `:76-80` valid at 24h-1s, unauthorized at 24h+1s. Real HTTP: `tests/app/auth_wiring_test.go:82,88` | PASS |
| AUTH-05 unknown email / wrong password | 401 `invalid_credentials`, identical | `tests/modules/auth/controller/auth_test.go:144` `rec.Code != http.StatusUnauthorized`; `:147` `got != "invalid_credentials"`; `:151` `wrongPassword.Body.String() != unknownEmail.Body.String()`. Service: `tests/modules/auth/service/login_test.go:79,82`; dummy compare `:93` `hasher.compares != 1` | PASS |
| AUTH-06 bcrypt only | stored value is a bcrypt hash, never plaintext | Service stores hasher output: `tests/modules/auth/service/register_test.go:84` `stored.PasswordHash != wantHash`; bcrypt impl: `tests/modules/auth/security/hasher_test.go:18,33,41,49`. Composed app over real PostgreSQL: `tests/app/auth_wiring_test.go:137` `hash == "s3cretpw1"` fails; `:140` `bcrypt.CompareHashAndPassword([]byte(hash), []byte("s3cretpw1")) != nil` fails (reads `users.password_hash`). M10 and M10b killed | PASS |
| AUTH-07 missing/malformed/expired token on non-public route | 401 `unauthorized` | `tests/modules/auth/controller/middleware_test.go:65` `rec.Code != http.StatusUnauthorized`; `:68` `got != "unauthorized"`; `:71` handler not reached. Cases: missing `:77`, wrong scheme `:83`, malformed `:90`, expired `:98`, other secret `:106`, alg none `:121`. Router default-deny: `tests/modules/auth/controller/router_test.go:72-76` (unregistered path), `:84-88` (registered protected route), `:96` (method-specific allowlist), `:57-64` (allowlist works without token), `:118,125` (valid token reaches protected route with right user id). Real HTTP: `tests/app/auth_wiring_test.go:95` 401 without token | PASS |

**Status**: 7/7 ACs matched spec outcome. No blocking spec-precision gap.

### Spec-precision notes (non-blocking)

- **Independent Test** names `GET /feed`, which does not exist in this feature. T12 uses an unregistered path as the protected probe: 401 without token, 404 with a valid token (`tests/app/auth_wiring_test.go:95,98`). Judgment: acceptable for now. The 404 assertion does discriminate (mutant M12, wrong verifier secret in `app.Run`, was killed by it), and the 200-with-token path is proven through the real `NewRouter` with a stub route (`tests/modules/auth/controller/router_test.go:118`). Replace the probe with the first real protected route (feed/posts feature) and run the spec's Independent Test then.
- Assumptions for password, email, username and error body are marked `Confirmed? n` in the spec. Tests follow the chosen defaults exactly; confirm them with the user.
- AUTH-03 at HTTP level only covers missing email and short password; the other rules are covered at service level and share the same error path. Acceptable per the Test Coverage Matrix.

---

## Edge Cases

- [x] Valid token, user no longer exists -> 401 `unauthorized`: `tests/modules/auth/controller/middleware_test.go:114-117` (`assertUnauthorized`); mutant M2 killed.
- [x] Invalid JSON -> 400 `bad_request`: `tests/modules/auth/controller/auth_test.go:162` `rec.Code != http.StatusBadRequest`; `:165` `got != "bad_request"` (register and login).

---

## Discrimination Sensor

Scratch: temporary `git worktree` (iteration 1 at `b856046`, iteration 2 at `a8a2bc8`; all mutants re-run in iteration 2) under the session scratchpad; each mutant applied to a clean checkout of the worktree, full suite `go test -count=1 ./tests/...` run, worktree removed after. Real tree `git status --porcelain` empty before and after (unchanged).

| # | File:line | Mutation | Killed? |
| - | --------- | -------- | ------- |
| M1 | `src/app/router.go:42` | Allowlist ignores method (GET or POST of a public path) | Killed (`TestRouterAllowlistIsMethodSpecific`) |
| M2 | `src/modules/auth/middleware/auth.go:33` | Skip deleted-user check | Killed (`TestMiddlewareRejectsTokenForDeletedUser`) |
| M3 | `src/modules/auth/service/auth.go:110` | Remove dummy compare on unknown email | Killed (`TestLoginComparesDummyHashOnUnknownEmail`) |
| M4 | `src/modules/auth/token/jwt.go:13` | Token lifetime 24h -> 48h | Killed (`TestExpiryBoundary`, `TestIssueSetsHS256SubAndExpiry24h`, `TestMiddlewareRejectsExpiredToken`) |
| M5 | `src/modules/auth/service/auth.go:75` | Password min `<` -> `<=` | Killed (many, incl. `TestRegisterPasswordRules/8_chars`) |
| M6 | `src/modules/auth/service/auth.go:78` | Password max `>` -> `>=` | Killed (`TestRegisterPasswordRules/72_bytes`) |
| M7 | `src/modules/auth/service/auth.go:108` | Login skips email normalization | Killed (`TestLoginNormalizesEmail`) |
| M8 | `src/modules/auth/controller/auth.go:60` | Register 201 -> 200 | Killed (controller, router, app tests) |
| M9 | `src/modules/auth/repository/postgres/user.go:40` | Unique violation not mapped to `ErrAlreadyExists` | Killed (repository tests, `TestRunRejectsDuplicateRegister`) |
| M10 | `src/app/app.go:43` | `app.Run` wires a plaintext hasher instead of bcrypt | Iteration 1: Survived. Iteration 2: Killed (`TestRunStoresBcryptHashOfPassword`) |
| M10b | `src/app/app.go:43` | `app.Run` wires a non-bcrypt deterministic hex hasher (not plaintext) | Killed (`TestRunStoresBcryptHashOfPassword`) |
| M11 | `src/modules/auth/service/auth.go:67` | Register does not lowercase email | Killed (`TestRegisterNormalizesEmailAndUsername`, others) |
| M12 | `src/app/app.go:49` | Verifier built with a different secret than the issuer | Killed (`TestRunServesAuthFlow`, probe 404 assertion) |
| M13 | `src/modules/auth/middleware/auth.go:40` | User id not put in context | Killed (`TestMiddlewarePassesValidTokenWithUserID`, router test) |
| M14 | `src/modules/auth/service/auth.go:116` | Login skips password compare | Killed (`TestLoginFailuresReturnIdentical401`, `TestLoginFailuresReturnIdenticalError`) |

**Sensor depth**: P0 (auth) - 15 manual behavior-level mutations (no Go mutation tool installed).
**Sensor outcome**: 15/15 killed in iteration 2 (iteration 1: 13/14, M10 survived).

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | OK |
| Surgical changes | OK (`migrations/embed.go` pattern narrowed to `*.sql`, needed for T1) |
| No scope creep | OK (`Deps.Routes` is an extension point used by tests and later features; small) |
| Matches patterns | OK (apperr + httpx from foundation) |
| Spec-anchored outcome check | OK |
| Per-layer Coverage Expectation met | OK (service 1:1; routes happy + edge + error; repo on real PostgreSQL) |
| Every test maps to a spec requirement | OK (each test carries an AUTH-xx or edge-case comment) |
| Documented guidelines followed: `CLAUDE.md` (tests apart from production code) | OK - all tests under `back-end/tests/` |

Notes (non-blocking): `GET /healthz` is on the allowlist but not served yet; it belongs to the `ops` feature (`.specs/features/ops/spec.md`), so the app answers 404 for it today.

---

## Gate Check

- **Gate command**: `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` (run with `-count=1 -v`)
- **Build, vet, gofmt**: clean
- **Tests**: 127 passed (incl. subtests), 0 failed, 0 skipped (iteration 1: 126)
- **Test count before feature** (top-level `func Test`, `42180dc^`): 19
- **Test count after feature** (`a8a2bc8`): 71
- **Delta**: +52 top-level tests; no test deleted or skipped
- **Failures**: none

---

## Fix Plans

### Fix 1: Prove the app stores bcrypt hashes (AUTH-06) - DONE in `a8a2bc8`, verified in iteration 2

- **Root cause**: service tests use a fake hasher; the bcrypt hasher is unit-tested alone; nothing checks the composition in `app.Run`. Swapping the hasher in `src/app/app.go:43` for a plaintext one keeps every test green.
- **Fix task**: in `tests/app/auth_wiring_test.go`, after a real register, read `password_hash` for that email from the test database and assert `bcrypt.CompareHashAndPassword(hash, password) == nil` and `hash != password`. Re-run the sensor M10 (plaintext hasher in `app.Run`) and confirm it is killed.
- **Priority**: Major (P0 security requirement, behavior is correct today, the regression net is missing).

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| AUTH-01 | Pending | Verified |
| AUTH-02 | Pending | Verified |
| AUTH-03 | Pending | Verified |
| AUTH-04 | Pending | Verified |
| AUTH-05 | Pending | Verified |
| AUTH-06 | Pending | Verified (after Fix 1) |
| AUTH-07 | Pending | Verified |

---

## Summary

**Overall**: Ready.

**Spec-anchored check**: 7/7 ACs matched spec outcome.
**Sensor**: 15/15 mutations killed.
**Gate**: 127 passed, 0 failed.

**What works**: register, login, duplicate and validation errors, identical login failures with dummy compare, JWT HS256 24h with alg/none/tamper/expiry rejection, default-deny router with method-specific allowlist, deleted-user 401, invalid JSON 400, full flow over real HTTP and PostgreSQL.

**Issues found**: iteration 1 found Fix 1 (AUTH-06 wiring not asserted); closed in `a8a2bc8`. Remaining items are non-blocking notes (probe path in T12, unconfirmed assumptions, `/healthz` owned by `ops`).

**Next steps**: when the first real protected route lands (feed/posts), replace the `/protected-probe` assertion with it and run the spec's Independent Test; confirm the `Confirmed? n` assumptions with the user.

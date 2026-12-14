# Token and Secret Hardening Validation

**Date**: 2026-12-14
**Spec**: `.specs/features/token-hardening/spec.md`
**Diff range**: `132ce9e..f96f291` (`origin/main..feat/token-hardening`; commits 645f00e T1, cba6a1c T2, f96f291 T3). Local `main` is stale at d0ecfcc, so `main..HEAD` also lists already-merged input/http-hardening commits; they are out of scope.
**Verifier**: independent sub-agent (author ≠ verifier)
**Verdict**: PASS

---

## Task Completion

| Task | Status  | Notes |
| ---- | ------- | ----- |
| T1   | ✅ Done | 645f00e; `docker compose config` renders `APP_ENV: development` under `api` |
| T2   | ✅ Done | cba6a1c; `src/shared/config/config.go:39-56,73-81` |
| T3   | ✅ Done | f96f291; `src/modules/auth/token/jwt.go:15-16,35-36,62-63` |

---

## Spec-Anchored Acceptance Criteria

### P1: No dev secret in production

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1: `APP_ENV` production or unset + secret with `dev-only`/`change-me` in any case → fail naming `JWT_SECRET`, exit non-zero | error; message names `JWT_SECRET`; process exit ≠ 0 | `tests/shared/config/config_test.go:146` - `err == nil` → Fatal; `:149` - `strings.Contains(err.Error(), "JWT_SECRET")`; cases `:137` unset, `:138` production, `:139` `Dev-Only-...`, `:140` `Prod-CHANGE-ME-...` unset, `:141` `change-me` only. Exit: `src/cmd/api/main.go:20-22` maps every `Load` error to `os.Exit(1)`, proven by `tests/app/app_test.go:159` - `exitErr.ExitCode() != 1` → Fatal | ✅ PASS |
| AC2: `APP_ENV=development` accepts a marker secret | `Load` returns no error | `tests/shared/config/config_test.go:159-166` - `err != nil` → Fatal; `cfg.AppEnv != "development"` → Error | ✅ PASS |
| AC3: `APP_ENV` not `production`/`development` → error naming `APP_ENV` | error; message names `APP_ENV` | `tests/shared/config/config_test.go:180` values `staging`, `Production`, `Development`, `prod`; `:183` `err == nil` → Fatal; `:186` `strings.Contains(err.Error(), "APP_ENV")` | ✅ PASS |
| AC4: 32-byte minimum kept in every environment | 31-byte secret fails in unset, production, development | `tests/shared/config/config_test.go:194` envs `"", "production", "development"`; `:197` `err == nil` → Fatal; `:200` `strings.Contains(err.Error(), "JWT_SECRET")` | ✅ PASS |
| AC5: secret value never in error or log line | error string lacks the secret; `main` logs only the error | `tests/shared/config/config_test.go:152` - `strings.Contains(err.Error(), tt.secret)` → Error (dev-secret path); `:203` - `strings.Contains(err.Error(), validSecret[:31])` → Error (length path). Log line is `main.go:21` `log.Error("load config", "error", err)`, so it carries only the asserted error text | ✅ PASS |

Default (design, spec assumption row 1): unset `APP_ENV` → `production`: `tests/shared/config/config_test.go:174` - `cfg.AppEnv != "production"` → Error.

### P2: Issuer and audience binding

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1: issued token has `iss=devkurt-api`, `aud=["devkurt-web"]` | exact values | `tests/modules/auth/token/jwt_test.go:156` - `claims.Issuer != "devkurt-api"`; `:159` - `len(claims.Audience) != 1 \|\| claims.Audience[0] != "devkurt-web"` | ✅ PASS |
| AC2: missing or different `iss` → 401 `unauthorized` | 401, code `unauthorized` | Unit: `tests/modules/auth/token/jwt_test.go:167-168` cases `missing iss`, `different iss`; `:177` `assertUnauthorized` = `errors.Is(err, apperr.ErrUnauthorized)` (`:38`; code `"unauthorized"` at `src/shared/apperr/apperr.go:40`). Router: `tests/app/auth_wiring_test.go:167` - `code != http.StatusUnauthorized \|\| !strings.Contains(body, "\"unauthorized\"")` for `iss: other` on `GET /feed` | ✅ PASS |
| AC3: missing `aud` or `aud` without `devkurt-web` → 401 `unauthorized` | 401, code `unauthorized` | Unit: `tests/modules/auth/token/jwt_test.go:169-170` cases `missing aud`, `aud without web`; `:177` `assertUnauthorized`. HTTP mapping: `src/modules/auth/middleware/auth.go:28-30` maps every `Verify` error to `ErrUnauthorized`, asserted as 401 + code `unauthorized` at `tests/modules/auth/controller/middleware_test.go:65,68` | ✅ PASS (router-level proof is for `iss` only; `aud` reuses the same error path) |
| AC4: correct `iss`, `aud`, signature, expiry → accepted as before | user id returned, no error; 200 through router | `tests/modules/auth/token/jwt_test.go:188` - `err != nil \|\| got != want` (aud list `["other","devkurt-web"]`); existing `:45-50` round trip; router `tests/app/auth_wiring_test.go:181` - `code != http.StatusOK` with real login token | ✅ PASS |

**Status**: ✅ All 9 ACs covered and matched to the spec outcome. No spec-precision gap.

---

## Edge Cases

- [x] Short secret containing `dev-only` never starts: `tests/shared/config/config_test.go:210-217` - `Load` with `APP_ENV=production`, `JWT_SECRET=dev-only`; `err == nil` → Fatal; message names `JWT_SECRET` (length error fires first, allowed by spec).
- [x] `APP_ENV=Production` fails with the `APP_ENV` error: `tests/shared/config/config_test.go:180,186` (`Production` and `Development` subcases). Killed by M10.

---

## Discrimination Sensor

Scratch: `git worktree add --detach <scratchpad>/wt HEAD`, removed with `git worktree remove --force`. Tests run: `go test ./tests/shared/config/... ./tests/modules/auth/...`. Real tree `git status --porcelain` baseline empty; identical after cleanup.

| Mutation | File:line | Description | Killed? |
| -------- | --------- | ----------- | ------- |
| M1  | `src/modules/auth/token/jwt.go:62` | Removed `jwt.WithIssuer(issuer)` | ✅ Killed (`missing iss`, `different iss`) |
| M2  | `src/modules/auth/token/jwt.go:63` | Removed `jwt.WithAudience(audience)` | ✅ Killed (`missing aud`, `aud without web`) |
| M3  | `src/modules/auth/token/jwt.go:35` | `Issue` sets `Issuer: "other"` (verifier unchanged) | ✅ Killed (login/middleware round trips) |
| M4  | `src/modules/auth/token/jwt.go:36` | `Issue` sets `Audience: {"other","x"}` (verifier unchanged) | ✅ Killed (login/middleware round trips) |
| M5  | `src/shared/config/config.go:74` | Dropped `strings.ToLower` in marker check | ✅ Killed (mixed-case subcases) |
| M6  | `src/shared/config/config.go:40-42` | Unset `APP_ENV` defaults to development | ✅ Killed (`unset env`, `TestLoadAppEnvDefaultsToProduction`) |
| M7  | `src/shared/config/config.go:54` | Guard `!= envDevelopment` → `!= envProduction` (skip check in production) | ✅ Killed |
| M8  | `src/shared/config/config.go:55` | Dev-secret error includes `%q` of the secret | ✅ Killed (leak assertion `:152`) |
| M9  | `src/shared/config/config.go:52` | Length error includes `%q` of the secret | ✅ Killed (leak assertion `:203`) |
| M10 | `src/shared/config/config.go:39` | `APP_ENV` compared case-insensitively | ✅ Killed (`Production`, `Development`) |
| M11 | `src/shared/config/config.go:20` | Removed `change-me` marker | ✅ Killed |
| M12 | `src/shared/config/config.go:54` | Dev-secret check disabled (`false &&`) | ✅ Killed |

**Sensor depth**: P0-full (auth; 12 manual mutations covering every new branch)
**Result**: 12/12 killed - PASS ✅

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | ✅ Two constants, two parser options, one helper |
| Surgical changes | ✅ Only `docker-compose.yml`, `config.go`, `jwt.go` and their tests |
| No scope creep | ✅ |
| Matches patterns | ✅ Same `switch getenv` style as `TRUST_FORWARDED_FOR`; library options per design |
| Spec-anchored outcome check (asserted values match spec) | ✅ |
| Per-layer Coverage Expectation met (unit 1:1 ACs; router happy + error) | ✅ |
| Every test maps to a spec requirement - no unclaimed tests | ✅ |
| Documented guidelines followed: `CLAUDE.md` (tests apart from production code) | ✅ |

Minor, no action: `APP_ENV` error echoes the bad `APP_ENV` value (design text omitted it; not a secret). Constants are `issuer`/`audience` rather than design's `issuerName`/`audienceName`.

---

## Gate Check

- **Gate command**: `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./... && docker compose -f ../docker-compose.yml config -q`
- **Result**: exit 0; 354 passed, 0 failed, 0 skipped (tests + subtests, `go test -count=1 -json`)
- **Test count before feature** (`132ce9e`): 328
- **Test count after feature**: 354
- **Delta**: +26
- **Skipped tests**: none
- **Failures**: none
- Existing tests: only `TestWrongAlgRejected` and `TestNoneAlgRejected` changed, to use `validClaims()` with `iss`/`aud`; the rejection assertion is unchanged, so no weakening.

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| TOK-01 | Done | ✅ Verified |
| TOK-02 | Done | ✅ Verified |
| TOK-03 | Done | ✅ Verified |
| TOK-04 | Done | ✅ Verified |

`spec.md` still reads "Coverage: 4 total, 0 mapped to tasks, 4 unmapped ⚠️", which is stale; the orchestrator should set it to 4/4 mapped and the statuses to Verified.

---

## Summary

**Overall**: ✅ Ready

**Spec-anchored check**: 9/9 ACs matched the spec outcome; 2/2 edge cases covered
**Sensor**: 12/12 mutations killed
**Gate**: 354 passed, 0 failed

**What works**: production or unset `APP_ENV` refuses `dev-only`/`change-me` secrets in any case; unknown or mis-cased `APP_ENV` fails; length minimum holds everywhere; no error leaks the secret; tokens carry and require `iss=devkurt-api` and `aud` containing `devkurt-web`, proven through the real router.

**Issues found**: none.

**Next steps**: update the `spec.md` traceability statuses; open the PR.

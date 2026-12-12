# Validation: Foundation - PASS

**Date**: 2026-12-11
**Spec**: `.specs/features/foundation/spec.md` does not exist. ACs taken from the "Done when" criteria in `.specs/features/foundation/tasks.md` and `.specs/features/foundation/design.md` (Components section).
**Diff range**: `40be375^..b68ce98`
**Verifier**: independent agent (author != verifier)

**Verdict**: PASS (with non-blocking gaps listed below)

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | Done | build/vet/gofmt clean; layout matches design |
| T2 | Done | - |
| T3 | Done | - |
| T4 | Done | - |
| T5 | Done | - |
| T6 | Done | - |
| T7 | Done | main.go exit path has no test (see gaps) |
| T8 | Done | Dockerfile not rebuilt by verifier (tasks.md claim only) |
| T9 | Done | `docker compose config -q` re-run by verifier: ok; `up` not re-run |

---

## Done-when criteria (spec-anchored)

| Criterion | Expected outcome | `file:line` + assertion | Result |
| --------- | ---------------- | ----------------------- | ------ |
| T2 errors.As works | wrapped error found | `back-end/tests/shared/apperr/apperr_test.go:32` - `errors.As(wrapped, &got)`; `:38` `errors.Is(wrapped, ErrPostNotFound)` | PASS |
| T2 each sentinel Kind+Code | per design table | `back-end/tests/shared/apperr/apperr_test.go:59-64` - `tt.err.Kind != tt.kind`, `tt.err.Code != tt.code` (6 sentinels, lines 50-55) | PASS |
| T2 Validation code `validation_failed` | design | `back-end/tests/shared/apperr/apperr_test.go:78` - `err.Code != "validation_failed"` | PASS |
| T3 body shape + status for every Kind | 422/409/401/404/400, `{"error":{code,message}}` | `back-end/tests/shared/httpx/response_test.go:50,57,60` - `rec.Code != tc.wantStatus`, `body.Error.Code`, `body.Error.Message` | PASS |
| T3 plain error -> 500, no leak | 500 `internal_error`, generic msg | `back-end/tests/shared/httpx/response_test.go:85,89,92` - status, code, `strings.Contains(body,"password")` | PASS |
| T3 DecodeJSON rejects malformed and trailing garbage | `ErrBadRequest` | `back-end/tests/shared/httpx/response_test.go:149` - `errors.Is(err, apperr.ErrBadRequest)` (3 cases, lines 138-140) | PASS |
| T3 WriteJSON status/header/body | design | `back-end/tests/shared/httpx/response_test.go:105,108,115` | PASS |
| T4 missing DATABASE_URL, missing/short JWT_SECRET | error naming var | `back-end/tests/shared/config/config_test.go:55-58,69` - `strings.Contains(err.Error(), tt.want)` (incl. 31-byte boundary) | PASS |
| T4 default port 8080, explicit port, invalid port | per design | `back-end/tests/shared/config/config_test.go:44` (`Port != "8080"`), `:31` (`"9090"`), `:59-61` (abc/0/65536) | PASS |
| T5 valid URL -> working pool | `SELECT 1` = 1 | `back-end/tests/shared/db/pool_test.go:25` - `got != 1` | PASS |
| T5 unreachable URL -> error containing cause | error contains cause | `back-end/tests/shared/db/pool_test.go:39` - `strings.Contains(err.Error(), "connect")` | PASS (cause wrapping via `%w` not asserted, see gaps) |
| T6 applies once | table exists | `back-end/tests/shared/db/migrate_test.go:46` - `!exists` via `to_regclass` | PASS |
| T6 second call no-op | nil | `back-end/tests/shared/db/migrate_test.go:51` - `Migrate(...) ; err != nil` | PASS |
| T6 broken SQL -> error | non-nil | `back-end/tests/shared/db/migrate_test.go:63` - `err == nil` fatal | PASS |
| T7 Run starts, answers on port, nil after cancel | nil | `back-end/tests/app/app_test.go:42` (`http.Get` on cfg.Port), `:57` `err != nil` | PASS |
| T7 Run errors when DB unreachable (OPS-04) | non-nil | `back-end/tests/app/app_test.go:71` - `err == nil` fatal | PASS |
| T7 main.go os.Exit(1) only on Run error | design | `back-end/src/cmd/api/main.go:28-31` read only; no test | PASS (inspection) |
| T8 Dockerfile multi-stage static binary | design | `back-end/Dockerfile:1,6,8` (CGO_ENABLED=0, distroless) | PASS (inspection) |
| T9 compose postgres healthcheck + api depends_on healthy | design | `docker-compose.yml:8,16-18`; `docker compose config -q` exit 0 | PASS |

**Status**: all criteria covered; two criteria are by inspection (build-only tasks, as the Coverage Matrix allows).

---

## Discrimination Sensor

Run in a temporary git worktree under the scratchpad; removed afterwards.

| # | File:line | Mutation | Killed? |
| - | --------- | -------- | ------- |
| 1 | `back-end/src/shared/config/config.go:12` | minSecretLen 32 -> 31 | Killed (secret_31_bytes) |
| 2 | `back-end/src/shared/httpx/response.go:25` | Conflict -> 400 | Killed (conflict) |
| 3 | `back-end/src/shared/httpx/response.go:47` | disable trailing-data check | Killed (trailing_garbage, second_document) |
| 4 | `back-end/src/shared/db/migrate.go:29` | treat ErrNoChange as error | Killed (TestMigrateAppliesOnce...) |
| 5 | `back-end/src/shared/db/pool.go:18` | skip Ping error | Killed (TestNewPoolUnreachable...) |
| 6 | `back-end/src/shared/httpx/response.go:65` | 500 message = err.Error() | Killed (HidesUnknownErrorDetails) |
| 7 | `back-end/src/app/app.go:39` | hardcode port 8080 | Killed (TestRunServes..., 16.8s timeout) |
| 8 | `back-end/src/app/app.go:62` | Run returns error after clean shutdown | Killed |
| 9 | `back-end/src/shared/config/config.go:11` | default port 8081 | Killed (TestLoadDefaultPort) |
| 10 | `back-end/src/shared/db/pool.go:20` | `%w` -> `%v` for ping error | SURVIVED |
| 11 | `back-end/src/shared/apperr/apperr.go:37` | ErrInvalidCredentials code changed | Killed |
| 12 | `back-end/src/app/app.go:32` | disable migration branch (`len>0` -> `<0`) | SURVIVED |
| 13 | `back-end/src/shared/httpx/response.go:63` | unknown error status 502 | Killed |

Notes: first attempts of mutants 4 and 7 were compile errors (false kills) and were redone as valid behavioral mutants. Mutant 5 also made `TestRunReturnsErrorWhenDatabaseUnreachable` hang (Run with Background ctx blocks serving), a test with no timeout of its own; it was killed by the db test first.

**Sensor depth**: lightweight+ (13 mutations)
**Result**: 11/13 killed. The 2 survivors are non-blocking (see gaps): #12 is equivalent today because `src/shared/migrations` has no `.sql` file yet; #10 relates to the "wraps the cause" wording in T5/design.

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code / surgical changes | OK |
| Matches design patterns and layout | OK |
| Tests apart from production code (`back-end/tests`) | OK |
| Every test maps to a Done-when item | OK |
| Guidelines followed: CLAUDE.md (tests apart, small commits) | OK |

---

## Gate Check

- **Gate command**: `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test -count=1 ./...`
- **Result**: exit 0; 0 failed, 0 skipped; 5 test packages all ok (tests/app, shared/apperr, shared/config, shared/db, shared/httpx).
- **Test count**: 11 top-level tests (plus subtests); no prior baseline (new module).
- **Docker containers**: none left from verifier runs.

---

## Gaps (non-blocking, ranked)

1. T5 "error wraps the cause" is only checked by substring; `%w` -> `%v` survives - `back-end/tests/shared/db/pool_test.go:39` (suggest `errors.As`/`errors.Is` on a `*net.OpError` or `pgconn.ConnectError`).
2. The `app.Run` migration branch is untested; it is dead until the first migration lands - `back-end/src/app/app.go:32`. Add a test when the first `.sql` is added.
3. `back-end/tests/app/app_test.go:71` runs `app.Run` with `context.Background()`; if the DB check regresses, the test hangs until the go test timeout. Use a cancellable ctx.
4. `main.go` exit-1 path has no test (build/wiring only) - `back-end/src/cmd/api/main.go:28`.
5. No `spec.md` for foundation; criteria derived from tasks.md/design.md.

---

## Summary

**Overall**: Ready
**Spec-anchored check**: 19/19 Done-when criteria matched (2 by inspection)
**Sensor**: 11/13 killed; 2 survivors non-blocking
**Gate**: all packages pass

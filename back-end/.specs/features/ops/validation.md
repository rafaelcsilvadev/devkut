# Ops Validation

**Date**: 2026-12-13
**Spec**: `back-end/.specs/features/ops/spec.md`
**Diff range**: `44c36a7..a839b3b`
**Verifier**: fresh-eyes standalone pass (no sub-agent); author != verifier is not guaranteed

**Verdict**: PASS (2 minor gaps found and closed in re-verification)

---

## Task Completion

| Task | Status  | Notes |
| ---- | ------- | ----- |
| T1   | ✅ Done | `25d2ba7` logging middleware |
| T2   | ✅ Done | `df08035` health endpoint |
| T3   | ✅ Done | `9133f7a` fail fast on startup |
| T4   | ✅ Done | `a839b3b` wiring |

---

## Spec-Anchored Acceptance Criteria

| Criterion | Spec-defined outcome | `file:line` + assertion | Result |
| --------- | -------------------- | ----------------------- | ------ |
| AC1 GET /healthz | 200, body `{"status":"ok"}`, no auth | `back-end/tests/modules/ops/controller/health_test.go:56` - `rec.Code != http.StatusOK`; `:59` body equals `{"status":"ok"}`; `back-end/tests/app/ops_wiring_test.go:47` over real HTTP | ✅ PASS |
| AC1 invalid token | still 200 | `back-end/tests/modules/ops/controller/health_test.go:68` - `rec.Code != http.StatusOK` | ✅ PASS |
| AC2 migrations on start | pending migrations applied by `Run` | `back-end/tests/app/app_test.go:177` - `to_regclass('public.users') IS NOT NULL` | ✅ PASS |
| AC2 before serving | table exists when the server first answers, fresh database | `back-end/tests/app/ops_startup_test.go:117` - `!exists` fails with "table users does not exist when the server first answered" | ✅ PASS (gap closed) |
| AC3 request log line | one line with method, path, status, duration | `back-end/tests/shared/httpx/logging_test.go:42` - `len(lines) != 1`; `:46-57` method, path, status 201, `duration_ms` | ✅ PASS |
| AC3 status capture | 404/500/401 and default 200 | `back-end/tests/shared/httpx/logging_test.go:65`, `:73`, `:82` | ✅ PASS |
| AC3 auth-rejected request logged | 401 logged | `back-end/tests/app/ops_wiring_test.go:71` - `rec["status"] != float64(401)` | ✅ PASS |
| AC4 DB unreachable | non-zero exit and log line naming cause | `back-end/tests/app/app_test.go:88` - `strings.HasPrefix(err.Error(), "connect database: ")`; `:91` port not listening | ✅ PASS |
| AC4 binary level | exit code 1, one JSON ERROR line with `error` prefixed `connect database: ` | `back-end/tests/app/ops_startup_test.go:41` - `exitErr.ExitCode() != 1`; `:52` - `strings.HasPrefix(msg, "connect database: ")` | ✅ PASS (gap closed) |
| Edge: migration fails | non-zero exit and log line naming cause | `back-end/tests/app/app_test.go:139` - `strings.HasPrefix(err.Error(), "run migrations: ")` | ✅ PASS |

**Status**: ✅ All ACs covered

---

## Discrimination Sensor

Scratch: temporary `git worktree` under the session scratchpad, removed afterwards. Real-tree `git status --porcelain` matched the baseline.

| # | File | Mutation | Killed? |
| - | ---- | -------- | ------- |
| M1 | `back-end/src/shared/httpx/logging.go` | default status 200 -> 0 | ✅ Killed (`TestLoggingDefaultsStatusTo200*`) |
| M2 | `back-end/src/app/router.go` | `/healthz` removed from public allowlist | ✅ Killed (`TestHealthReturnsOkWithoutToken`, `TestHealthzIsPublicAndReturnsOK`) |
| M3 | `back-end/src/app/app.go` | error prefix `run migrations:` -> `migrate:` | ✅ Killed (`TestRunReturnsMigrationsErrorWhenMigrationFails`) |
| M4 | `back-end/src/app/app.go` | server uses `router`, logging not wired | ✅ Killed (`TestUnauthorizedRequestIsLoggedWithStatus401`) |
| M5 | `back-end/src/shared/httpx/logging.go` | `path` field logs `r.URL.Host` | ✅ Killed (`TestLoggingWritesOneStructuredLinePerRequest`) |
| M6 | `back-end/src/modules/ops/controller/health.go` | body `ok` -> `up` | ✅ Killed (controller and app tests) |
| M7 | `back-end/src/app/app.go` | migration call removed | ✅ Killed (`TestRunAppliesUsersMigration` and others) |

| N1 | `back-end/src/cmd/api/main.go` | `os.Exit(1)` -> `os.Exit(0)` on `Run` failure | ✅ Killed (`TestMainExitsWithCodeOneAndLogsCauseWhenDatabaseUnreachable`) |
| N2 | `back-end/src/cmd/api/main.go` | error cause dropped from log line | ✅ Killed (same test) |
| N3 | `back-end/src/app/app.go` | migrate after listening (1.5s later) | ✅ Killed (`TestRunAppliesMigrationsBeforeServing`) |

**Sensor depth**: lightweight, 10 mutations (first M4 attempt was invalid: build error, redone; N1-N3 added for the new tests)
**Result**: 10/10 killed - PASS ✅

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code, no scope creep | ✅ |
| Surgical changes (`app.go` +14, `router.go` untouched in diff range) | ✅ |
| Matches existing patterns | ✅ |
| Tests map to spec ACs and live in `tests/` | ✅ |
| Documented guidelines followed: `CLAUDE.md` (tests apart, see red first) | ✅ |

---

## Gate Check

- **Gate command**: `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...`
- **Result**: build, vet, gofmt clean; all test packages `ok`, 0 failed (output partly cached; sensor runs used `-count=1`)
- **Skipped tests**: none

---

## Fix Plans

Both gaps from the first pass are closed in `back-end/tests/app/ops_startup_test.go` (AC4 at `main` level, AC2 ordering on a fresh database). No open gaps.

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| OPS-01 | Implemented | ✅ Verified |
| OPS-02 | Pending | ✅ Verified |
| OPS-03 | Implemented | ✅ Verified |
| OPS-04 | Pending | ✅ Verified |

---

## Summary

**Overall**: ✅ Ready

**Spec-anchored check**: 10/10 rows matched
**Sensor**: 10/10 mutations killed
**Gate**: all packages pass

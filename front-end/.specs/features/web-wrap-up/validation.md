# Web Wrap-up Validation

**Date**: 2026-12-17
**Spec**: `.specs/features/web-wrap-up/spec.md`
**Diff range**: `main..HEAD` (HEAD = `93eea21`, 23 commits) on `feat/web-wrap-up`
**Verifier**: independent sub-agent (author ≠ verifier)
**Iteration**: 7 (past the usual limit of 3, authorized by the user)

**Verdict**: PASS

Reason: Every spec AC (OPS-01 to OPS-15) traces to a `file:line` assertion that targets the spec-defined outcome, and the Build gate is green. All 10 iteration 6 survivors that were re-run are killed, so the loop is closing. A new sweep of 29 mutants found no kill: all 29 survive. None is a Blocker or Major. They split into a realistic Minor tail (wrong README directory or command, Dockerfile output path or entrypoint drift, compose `user:` or `profiles:` override, inverted remedial sentence) and an exotic tail (duplicate keys that `docker compose config -q` already rejects, `.dockerignore` glob variants, `go.work` extras). The realistic Minor tail needs semantic checks (a real `docker build`, or prose understanding) that the chosen plain-text test approach cannot give. This verdict PASS departs from the strict skill rule "a surviving mutant is a fix task" on purpose: the user asked for a stop-or-continue judgement after 6 loops, and the Verifier judges that more text-level tests have fast-falling value. Residual risk is listed below so the user can still overrule it.

## Iteration history

| Iter | Outcome | Main findings |
| ---- | ------- | ------------- |
| 1-2 | FAIL | Missing or shallow ops tests; test count baseline 359 measured at `728b966` |
| 3 | FAIL | Dockerfile checks matched by substring (EXPOSE, USER, runtime stage) |
| 4 | FAIL | README and compose checks matched by substring; C and G classes of survivors |
| 5 | FAIL | 9 survivors (G4, G5, C3, R1, R2, R5, R6, R8, C12); fixed by T11 |
| 6 | FAIL | T11 closed 8 of 9; a 22-mutant sweep found 18 survivors in 6 classes (H1-H5 RUN text, H7-H10 compose key tie, H13-H14 negations, H15-H17 and H21 multi-line HTML comments, H18-H19 OPS-09 clauses, H20 Tests prefix); fixed by later `test(web-wrap-up)` commits (`6df4ab7`, `a095d70`, `0729074`, `a1440d6`, `93eea21`) |
| 7 | PASS (this report) | All re-run iteration 6 survivors killed; new sweep of 29 mutants survives, rated Minor/Cosmetic. After the report, T18 closed the cheap Minor gaps (Fix Plans 1, 2, 4); the user accepted the rest as residual risk |

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | ✅ Done | No code. OPS-15 pinned by `tests/cmd/main_test.go:105` and `tests/shared/config/config_test.go:101-108` |
| T2 | ✅ Done | `tests/ops/dockerfile_test.go` |
| T3 | ✅ Done | `tests/ops/compose_test.go` (4 tests) |
| T4 | ✅ Done | `tests/ops/gowork_test.go` (2 tests) |
| T5 | ✅ Done | `tests/ops/readme_test.go` (4 tests) |
| T6 | ✅ Done | Manual end-to-end evidence in the T6 Status of `tasks.md` |
| T7-T11 | ✅ Done | Test-strength fixes from iterations 3-6 |
| Follow-ups after T11 | ✅ Done | Five `test(web-wrap-up)` commits close the iteration 6 survivors |

---

## Spec-Anchored Acceptance Criteria

Paths are relative to `front-end/`. Target files are read by `tests/ops/helpers_test.go:12` (`readRepoFile`).

| AC | Spec-defined outcome | `file:line` + assertion | Result |
| -- | -------------------- | ----------------------- | ------ |
| OPS-01 | Build `./src/cmd/web` after `go tool templ generate` | `tests/ops/dockerfile_test.go:114-120` - `gen, after, _ := buildSteps(...)`; `if !gen` / `if !after`; `:93` - `f[0] == "go" && f[1] == "build" && f[len(f)-1] == "./src/cmd/web"`; `:83` - `slices.Equal(f[:4], {"go","tool","templ","generate"})`; stage and `&&`/comment handling pinned by `:129-155` (11 cases) | ✅ PASS |
| OPS-02 | Runtime image non-root, exposes `3000` | `dockerfile_test.go:176` - `strings.TrimSpace(first) != "FROM "+runtimeImage` on last stage; `:207` - `user != "nonroot" && user != "65532"` + `:216` `t.Errorf`; `:288` - `hasInstruction(stage, "EXPOSE", "3000")`; spellings pinned `:220-244`, `:263-284` | ✅ PASS (see residual: compose `user:` override, M5) |
| OPS-03 | `web` built from `./front-end`, publishes `3000:3000` | `tests/ops/compose_test.go:31` - `hasLine(web, "build: ./front-end")`; `:34` - `wantChild(t, web, "ports", "- \"3000:3000\"")` | ✅ PASS |
| OPS-04 | `API_URL=http://api:8080`, `PORT=3000`, `COOKIE_SECURE=false` | `compose_test.go:44` - `wantChild(t, web, "environment", want)` for `API_URL: http://api:8080`, `PORT: "3000"`, `COOKIE_SECURE: "false"` | ✅ PASS |
| OPS-05 | `depends_on: api`, no health condition | `compose_test.go:50` - `wantChild(t, web, "depends_on", "- api")`; `:51-53` - fails if the web block contains `condition` | ✅ PASS |
| OPS-06 | `GET http://localhost:3000/healthz` answers `200` | Manual by design (Test Coverage Matrix "Running stack" row). T6 Status in `tasks.md`: `HTTP/1.1 200 OK`. Handler test `tests/cmd/main_test.go` `TestValidStartAnswersHealthz` (status check). `docker compose config -q` re-run, exit 0 | ✅ PASS (manual, not re-run) |
| OPS-07 | `.dockerignore` lists `bin/`, `.specs/`, `*_templ.go` | `dockerfile_test.go:298` - `strings.TrimSpace(l) == want` for the three entries; `:330-331` - `dockerignoreNegations(...)` must be empty | ✅ PASS |
| OPS-08 | `api` sets `TRUST_FORWARDED_FOR` to `true` | `compose_test.go:57` - `wantChild(t, serviceBlock(t, "api"), "environment", "TRUST_FORWARDED_FOR: \"true\"")` | ✅ PASS |
| OPS-09 | README warns: safe only when API not reachable directly; `api` port published for local use only | `tests/ops/readme_test.go:44-45` - one line holds `TRUST_FORWARDED_FOR` and `published`; `:55` - `strings.Contains(warning, "safe only when clients cannot reach the API directly")`; `:56` - `"is published for local use only"`; `:58` - `t.Errorf` | ✅ PASS (clause-level; see residual L2) |
| OPS-10 | README shows `docker compose up --build`, `http://localhost:3000`, `http://localhost:8080` | `readme_test.go:9` - `markdownSection(..., "Run with Docker")` over `readReadme` (HTML comments stripped); `:11` - `hasLine(section, want)` for the command and both `- Web:` / `- API:` lines | ✅ PASS |
| OPS-11 | README shows `make run`, back-end command, `PORT`, `API_URL`, `COOKIE_SECURE` | `readme_test.go:19` - `hasLine(section, "make run")`; `:22` - `lineWithPrefix(section, "DATABASE_URL=")` + `HasSuffix(" go run ./src/cmd/api")`; `:26` - `lineWithPrefix(section, "| \`"+name+"\` |")` | ⚠️ PASS with spec-precision gaps: the working directory (`front-end/`, L1) and the back-end env set (`JWT_SECRET`, L3) are not asserted |
| OPS-12 | README lists test commands for both services | `readme_test.go:35` - `lineWithPrefix(section, prefix)` for ``- Web: `make check` `` and ``- API: `go test ./...` `` in the "Tests" section | ✅ PASS (directory text not asserted, L4, Cosmetic) |
| OPS-13 | `go.work` uses `./back-end` and `./front-end` | `tests/ops/gowork_test.go:31` - `hasLine(work, want)` for `use ./back-end`, `use ./front-end` | ✅ PASS |
| OPS-14 | `go build ./...` succeeds in both modules with `go.work` | Gate: `go build ./...` ok in `back-end/`; `make check` (runs `go build ./...`) exit 0 in `front-end/`. Version pinned `gowork_test.go:22` - `got != work` | ✅ PASS (build-level) |
| OPS-15 | Invalid `COOKIE_SECURE` → exit 1, message names it | `tests/cmd/main_test.go:105` - `code != 1`; `:108` - `strings.Contains(stderr.String(), "COOKIE_SECURE")`; `tests/shared/config/config_test.go:101` - values `maybe`, `1`, `TRUE`, ` true`; `:107` - `strings.Contains(err.Error(), "COOKIE_SECURE")` | ✅ PASS |

**Status**: ✅ 15/15 ACs have `file:line` evidence that targets the spec outcome (OPS-06 manual, OPS-14 build-level). ⚠️ 1 spec-precision gap on OPS-11 (directory and back-end variables), plus the OPS-09 and OPS-12 notes above.

---

## Discrimination Sensor

Scratch: temporary `git worktree` (detached `HEAD` = `93eea21`) in the session scratchpad. Baseline in scratch: 46 passed in `./tests/ops/... ./tests/shared/config/...`. A script (`GOWORK=off go test -count=1 ./tests/ops/... ./tests/shared/config/...`, exit code decides) applied each mutant with an exact-once string replacement and reverted it with `git checkout -- .`. Harness controls Z1 and Z2 were killed (exit 1), so a survivor means exit 0 for real. The real tree's `git status --porcelain` was captured before and after (see Isolation).

### Re-run of iteration 6 survivors (10)

| Mutation | File | Description | Killed? |
| -------- | ---- | ----------- | ------- |
| H1 | `front-end/Dockerfile:6` | `RUN echo go tool templ generate` | ✅ Killed (`dockerfile_test.go:116`) |
| H2/H3 shape | `front-end/Dockerfile:6` | `RUN true # go tool templ generate` | ✅ Killed (`dockerfile_test.go:116`) |
| H7 | `docker-compose.yml:32` | `depends_on: [postgres]` plus `profiles: [api]` | ✅ Killed (`compose_test.go:50`) |
| H9 | `docker-compose.yml:39` | web `ports:` renamed `labels:` | ✅ Killed (`compose_test.go:34`) |
| C12 | `docker-compose.yml:34` | web `environment:` renamed `labels:` | ✅ Killed (`compose_test.go:44`) |
| H14 | `front-end/.dockerignore:4` | appends `!*_templ.go` | ✅ Killed (`dockerfile_test.go:331`) |
| H15 | `README.md:5-7` | `docker compose up --build` only inside a multi-line HTML comment | ✅ Killed (`readme_test.go:11`) |
| H18 | `README.md:14` | "safe only when" → "safe even when" | ✅ Killed (`readme_test.go:58`) |
| H19 | `README.md:14` | drops "for local use only" | ✅ Killed (`readme_test.go:58`) |
| H20 | `README.md:38` | Web line becomes `make test` plus optional `make check` | ✅ Killed (`readme_test.go:35`) |

### New mutants (iteration 7)

| Mutation | File:line | Description | Killed? | Severity |
| -------- | --------- | ----------- | ------- | -------- |
| J1 | `front-end/Dockerfile:12` | `ENTRYPOINT ["/web"]` → `["/api"]` | ❌ Survived | Minor |
| J2 | `front-end/Dockerfile:7` | build output `-o /out/web2` while `COPY --from=build /out/web` | ❌ Survived | Minor |
| J3 | `front-end/Dockerfile:6` | `RUN go tool templ generate || true` | ❌ Survived | Cosmetic |
| J4 | `front-end/Dockerfile:7` | adds `go build -n` (dry run) | ❌ Survived | Cosmetic |
| J5 | `front-end/Dockerfile:11` | adds `USER root # nonroot` (4 fields, skipped by the USER allowlist) | ❌ Survived | Cosmetic (Docker treats the whole text as the user name, so the build fails) |
| J6 | `front-end/Dockerfile:11` | adds `ENV PORT=8080` in the runtime stage | ❌ Survived | Cosmetic (compose sets `PORT=3000`) |
| M1 | `front-end/Dockerfile:5` | removes `COPY . .` | ❌ Survived | Minor |
| M2 | `front-end/Dockerfile:1` | `golang:1.27-alpine` → `golang:1.20-alpine` | ❌ Survived | Minor |
| M3 | `front-end/Dockerfile:12` | removes `ENTRYPOINT` | ❌ Survived | Minor (same class as J1) |
| K1 | `docker-compose.yml` web | adds `profiles: ["manual"]` (web no longer starts by default) | ❌ Survived → ✅ killed after T18 | Minor |
| K2 | `docker-compose.yml` web | adds `command: ["/api"]` | ❌ Survived → ✅ killed after T18 | Cosmetic |
| K3 | `docker-compose.yml` web env | second `API_URL: http://localhost:8080` in the same map | ❌ Survived | Cosmetic (`docker compose config -q` rejects duplicate keys) |
| K4 | `docker-compose.yml` web | second `build: ./back-end` | ❌ Survived | Cosmetic (gate rejects: "mapping key build already defined") |
| K5 | `docker-compose.yml` web ports | duplicate `- "3000:3000"` entry | ❌ Survived | Cosmetic |
| K6 | `docker-compose.yml` api env | second `TRUST_FORWARDED_FOR: "false"` | ❌ Survived | Cosmetic (gate rejects) |
| M4 | `docker-compose.yml` api | removes `ports: - "8080:8080"` while README still says the port is published | ❌ Survived → ✅ killed after T18 | Minor |
| M5 | `docker-compose.yml` web | adds `user: root` (overrides the non-root image) | ❌ Survived → ✅ killed after T18 | Minor (same class as lesson L-014) |
| L1 | `README.md:18` | "Web (from `front-end/`)" → "(from `back-end/`)" | ❌ Survived → ✅ killed after T18 | Minor |
| L2 | `README.md:14` | "Do not publish that port in a real deployment" → "Publish that port ..." | ❌ Survived → ✅ killed after T18 | Minor |
| L3 | `README.md:33` | API command drops `JWT_SECRET=<long-secret>` (the API needs it) | ❌ Survived → ✅ killed after T18 | Minor |
| L4 | `README.md:38` | "`make check` in `front-end/`" → "in `back-end/`" | ❌ Survived → ✅ killed after T18 | Cosmetic |
| L5 | `README.md:28` | `COOKIE_SECURE` default `false` → `true` in the table | ❌ Survived | Cosmetic (defaults are not an AC) |
| L6 | `README.md:12` | stray opening code fence before a sentence | ❌ Survived | Cosmetic (no spec outcome) |
| L7 | `README.md:21` | indented duplicate `make run` after the code block | ❌ Survived | Cosmetic |
| D1 | `front-end/.dockerignore:4` | appends `!bin` (no slash) | ❌ Survived | Cosmetic |
| D2 | `front-end/.dockerignore:4` | appends `!**/*_templ.go` | ❌ Survived | Cosmetic |
| D3 | `front-end/.dockerignore:4` | appends `!.specs/*` | ❌ Survived | Cosmetic |
| W1 | `go.work:5` | adds `replace github.com/x/y => ./nowhere` | ❌ Survived | Cosmetic |
| W2 | `go.work:5` | adds a `godebug` line | ❌ Survived | Cosmetic |

### Fragility probes (a correct change that should stay green)

| Probe | Description | Result |
| ----- | ----------- | ------ |
| E1 | Idiomatic multi-line `RUN go tool templ generate && \` + continuation line | Test fails (false alarm): `instructionLines` does not join backslash continuations (`dockerfile_test.go:11-20`, `helpers_test.go` `runCommands`) |
| E4 | `COPY --from=0` (stage index) | Test fails: `copiedStageCommands` only matches stage names (`dockerfile_test.go:64`) |
| E5 | `go.work` block form `use ( ... )` | Test fails: `hasLine` needs `use ./back-end` as a whole line (`gowork_test.go:31`) |
| E6 | Lowercase `from gcr.io/...` | Test fails: `dockerfile_test.go:176` compares the exact text `FROM ` |
| CRLF compose | `docker-compose.yml` with CRLF line endings | Test fails: `serviceLines` suffix check `:` misses `\r` (`helpers_test.go:131`) |
| CRLF README | `README.md` with CRLF | Test fails: `markdownSection` marker `"## X\n"` (`helpers_test.go:61`) |
| CRLF Dockerfile, `go.work`, `.dockerignore` | CRLF | Stay green |

These are false alarms, not missed regressions, so they weaken nothing the spec asks for. They only make future edits in idiomatic style fail until the helper is widened. All Cosmetic.

**Sensor depth**: lightweight plus an expanded manual sweep (10 re-runs, 29 new mutants, 2 controls, 8 probes; no mutation tooling exists for config text)
**Result**: re-runs 10/10 killed; new 0/29 killed (29 survived: 0 Blocker, 0 Major, 11 Minor, 18 Cosmetic). Controls 2/2 killed. Verdict kept at PASS by judgement, see top of report.

**Isolation**: real tree `git status --porcelain` captured before the sensor was ` M front-end/.specs/LESSONS.md`, ` M front-end/.specs/lessons.json`, `?? front-end/.specs/features/web-wrap-up/validation.md`, `?? go.work.sum`. After cleanup it matches, except this report and the lessons recorded below. The scratch worktree is removed.

---

## Interactive UAT Results

Not performed. Infra/config feature; OPS-06 evidence comes from T6; the spec puts browser checks out of scope.

---

## Code Quality

| Principle | Status |
| --------- | ------ |
| Minimum code | ✅ Production surface is 76 lines across Dockerfile, compose, `.dockerignore`, `go.work`, README, one `CLAUDE.md` rule. Tests are 799 lines in `tests/ops/` |
| Surgical changes | ✅ Diff touches only `README.md`, `docker-compose.yml`, `go.work`, `CLAUDE.md`, `front-end/Dockerfile`, `front-end/.dockerignore`, `front-end/tests/ops/*` and feature `.specs/` |
| No scope creep | ✅ No api healthcheck, no CI change |
| Matches patterns | ⚠️ Minor: Dockerfile and compose parsing helpers live in two places (`helpers_test.go`, `dockerfile_test.go`); `go.work` untracked file `go.work.sum` sits in the real tree and must not be committed unless wanted |
| Spec-anchored outcome check | ✅ 15/15 (see table), 1 precision gap on OPS-11 |
| Per-layer Coverage Expectation | ✅ Every row of the Test Coverage Matrix has tests or the planned manual check |
| Every test maps to a spec requirement | ✅ 27 ops tests: Dockerfile and `.dockerignore` → OPS-01, OPS-02, OPS-07 (helper tests pin the parsing); compose → OPS-03, 04, 05, 08; README → OPS-09 to OPS-12; `go.work` → OPS-13 |
| Documented guidelines followed | ✅ Root `CLAUDE.md` (tests in `front-end/tests/`, small `test(web-wrap-up)` commits) |

---

## Edge Cases

The spec has no separate edge-case section. The one failure path (OPS-15) is covered.

- [x] `COOKIE_SECURE=maybe`, `1`, `TRUE`, ` true` → error naming the variable (`config_test.go:101`), exit 1 and nothing listening (`main_test.go:96-113`)
- [x] Every `USER` spelling that means root is flagged (`dockerfile_test.go:220-244`)
- [x] A later stage that replaces the distroless runtime is detected (`dockerfile_test.go:181-195`)
- [x] `echo`, shell-comment, other-stage and `&&`-tail forms of the build steps are detected (`dockerfile_test.go:129-155`)
- [x] Compose values under the wrong key, in a block scalar or after the last service are detected (`helpers_line_test.go:42-69`)
- [x] `.dockerignore` negations of listed entries and multi-line HTML comments in the README are detected (`dockerfile_test.go:335-353`, `helpers_line_test.go:93-109`)
- [ ] Dockerfile wiring between instructions (build output path vs `COPY`, `ENTRYPOINT`, `COPY . .`, base image version) is not detected (J1, J2, M1-M3)
- [ ] README directory and variable accuracy of commands is not detected (L1, L3, L4)
- [ ] Compose overrides that change runtime behavior (`user:`, `profiles:`, `command:`, removed api port) are not detected (K1, K2, M4, M5)

---

## Gate Check

- **Gate command**: the Build gate = `make check` in `front-end/` + `go build ./... && go test ./...` in `back-end/` + `docker compose config -q` at the repo root
- **Result**:
  - `make check` (front-end): exit 0. Go `./...`: 386 top-level tests passed, 0 failed, 0 skipped (`go test -count=1 -v ./...`). Script tests: 18/18. `git diff --quiet HEAD -- ui` passed.
  - back-end: `go build ./...` ok; `go test ./...`: 242 top-level tests passed, 0 failed.
  - `docker compose config -q`: exit 0.
- **Test count before feature**: front-end 359 (re-measured on `main` in a scratch worktree)
- **Test count after feature**: front-end 386
- **Delta**: +27 new tests (27 in `tests/ops/`). back-end unchanged at 242. No test removed; no assertion weakened.
- **Skipped tests**: none
- **Failures**: none

---

## Fix Plans (all test-only; the shipped files meet the spec)

Status after T18 (the user chose: stop looping, accept the residual risk, fix the cheap gaps):

1. ✅ **Done (T18)**: README directory text and API command (L1, L3, L4). `readme_test.go` now requires the lines starting `Web (from \`front-end/\`)` and `API (from \`back-end/\``, `JWT_SECRET=` and `PORT=` in the API command, and `in \`front-end/\`` / `in \`back-end/\`` on the Tests lines.
2. ✅ **Done (T18)**: compose `web` has no `profiles:`, `user:`, `command:` or `entrypoint:` line, and `api` publishes `- "8080:8080"` (K1, K2, M4, M5). New tests `TestCompose_WebHasNoOverridesThatChangeHowItRuns` and `TestCompose_ApiPublishes8080`.
3. ⏭️ **Accepted as residual risk**: Dockerfile wiring (J1, J2, M1-M3). Only a real `docker build` settles them, and the spec puts CI out of scope. The one manual `docker compose up --build` of T6 covers it today.
4. ✅ **Done (T18)**: the OPS-09 remedial sentence "Do not publish that port in a real deployment" (L2) is a third exact clause in `TestReadme_WarnsAboutTrustForwardedForAndPublishedPort`.
5. ⏭️ **Accepted**: Cosmetic items (J3-J6, K3-K6, L5-L7, D1-D3, W1-W2, fragility probes).

### T18 evidence

- Scratch copy of the repo outside the tree (removed afterwards); real files untouched by the mutants.
- Re-run on the scratch: L1, L2, L3, L4, M4 and M5 each fail the matching test with the T18 tests in place; the unmutated copy passes. K1 and K2 were not run as separate mutants: they are caught by the same key-prefix loop that kills M5.
- Gate (quick): `go tool templ generate && go test ./tests/ops/... ./tests/shared/config/...` → 48 passed, 0 failed (2 new tests).
- Not re-verified by a fresh Verifier run (user decision). The sensor numbers above are the iteration 7 sweep, before T18.

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| OPS-01 to OPS-10, OPS-12 to OPS-15 | Done | ✅ Verified |
| OPS-11 | Done | ✅ Verified (precision gap closed by T18: directory and `JWT_SECRET` now asserted) |

The Verifier did not edit `spec.md` or `tasks.md`.

---

## Summary

**Overall**: ✅ Ready, with accepted Minor residual risk.

**Spec-anchored check**: 15/15 ACs matched the spec outcome; 1 spec-precision gap (OPS-11)
**Sensor**: re-runs 10/10 killed; new sweep 0/29 killed (11 Minor, 18 Cosmetic survivors, none Major)
**Gate**: front-end 386 Go + 18 script tests passed; back-end 242 passed; compose config exit 0

**What works**: Every iteration 3-6 survivor class is closed: RUN text, compose key tie, block scalars, negations, multi-line comments, OPS-09 clauses, Tests prefix. The stack ran end to end in T6.

**Issues found**: Minor wiring and prose-accuracy gaps. T18 closed the README, compose-override and OPS-09 ones (Fix Plans 1, 2, 4). The Dockerfile wiring gaps (Fix Plan 3) stay open: plain-text tests cannot settle them without a real `docker build`.

**Next steps**: Stop here, as decided by the user. Residual risk accepted: Dockerfile wiring (J1, J2, M1-M3) and the Cosmetic tail. No further sweep.

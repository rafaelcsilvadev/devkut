# Web Wrap-up Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path.

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

Project rules on top: see the test fail first, tests live in `front-end/tests/`, Conventional Commits, one commit per task, never push without an explicit request.

---

**Spec**: `front-end/.specs/features/web-wrap-up/spec.md`
**Design**: none (config files only; decisions are in the spec's Assumptions)
**Status**: ✅ T1–T18 done. Verifier iteration 7 PASS; the user accepted the residual risk (Dockerfile wiring and Cosmetic tail) and stopped the loop

Branch `feat/web-wrap-up`, cut from updated `main`. Go commands run from `front-end/`; Docker commands run from the repo root.

Notes every task shares:

- Config files cannot be unit tested by behavior, so `front-end/tests/ops/` holds plain-text assertions on the files (Dockerfile, `.dockerignore`, `docker-compose.yml`, `go.work`, `README.md`), read from the repo root with a helper. No YAML dependency is added.
- Each text test asserts an exact value from the spec (port, variable, path), never "file exists" alone.
- The real build and run (`docker build`, `docker compose up`) happen once, in T6.
- Docker may be unavailable in some environments; if so, T6 stops and reports instead of skipping.

---

## Test Coverage Matrix

> Generated from codebase, project guidelines, and spec - confirm before Execute. Guidelines found: root `CLAUDE.md` (tests apart from production code, see red first); `front-end/tests/` tree as style sample; no coverage thresholds in `Makefile` or `.github/workflows/ci.yml` - strong defaults applied.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
|------------|--------------------|----------------------|------------------|-------------|
| `front-end/Dockerfile`, `.dockerignore` | unit (text assertions) | Every OPS AC about build steps, user, port, ignored paths | `tests/ops/*_test.go` | `go test ./tests/ops/...` |
| root `docker-compose.yml` | unit (text assertions per service block) | `web` service fields, `depends_on` without condition, `TRUST_FORWARDED_FOR` on `api` | `tests/ops/*_test.go` | `go test ./tests/ops/...` |
| `go.work` | unit (text assertions) + build | `use` lines; both modules still build | `tests/ops/*_test.go` | `go test ./tests/ops/...` |
| root `README.md` | unit (text assertions) | Required sections and warning present | `tests/ops/*_test.go` | `go test ./tests/ops/...` |
| `shared/config` (`COOKIE_SECURE`) | unit (existing) | Invalid value is an error naming the variable | `tests/shared/config/*_test.go` | `go test ./tests/shared/config/...` |
| Running stack | manual end-to-end | `/healthz` answers `200` through compose | none | `docker compose up --build` |

## Gate Check Commands

> Generated from `front-end/Makefile` and `back-end` layout - confirm before Execute.

| Gate Level | When to Use | Command |
|------------|-------------|---------|
| Quick | After tasks with text tests only | `go tool templ generate && go test ./tests/ops/... ./tests/shared/config/...` |
| Full | After tasks that touch Go code or `go.work` | `make check` in `front-end/` plus `go build ./... && go test ./...` in `back-end/` |
| Build | After phase completion | Full gate, then `docker compose config -q` from the repo root |

---

## Execution Plan

### Phase 1: Container artifacts

```
T1 → T2 → T3
```

### Phase 2: Workspace, docs and proof

```
T3 → T4 → T5 → T6 → T7
```

### Phase 3: Verifier fixes

```
T6 → T7 → T8 → T9 → T10 → T11 → T12 → T13 → T14 → T15 → T16 → T17 → T18
```

---

## Task Breakdown

### T1: Pin the invalid `COOKIE_SECURE` exit

**What**: Prove that a bad `COOKIE_SECURE` makes the web exit with status 1 and a message naming the variable. Add the test only for the part missing today.
**Where**: `front-end/tests/shared/config/config_test.go`
**Depends on**: None
**Requirement**: OPS-15

**Done when**:

- [x] Checked what `tests/` already covers (config error text and the `cmd/web` exit path); the new test fills only the gap, or no code is added and the existing test is cited as evidence.
- [x] If a test is added: it fails first for the right reason (or is shown passing on existing behavior and recorded as a regression pin, not as new behavior).
- [x] Quick gate passes

**Tests**: unit
**Gate**: quick

**Status**: ✅ Done, no code added. Evidence (OPS-15 already pinned):
- `tests/cmd/main_test.go:96` `TestInvalidCookieSecureExitsOneAndNothingListens`: runs the binary with `COOKIE_SECURE=maybe`, asserts exit code `1` (`:105`), stderr contains `COOKIE_SECURE` (`:108`), nothing listens.
- `tests/shared/config/config_test.go:100` `TestLoad_CookieSecureInvalid`: error names `COOKIE_SECURE` (`:107`).
- Gate: `go test ./tests/cmd/... ./tests/shared/config/...` → 25 passed.

**Commit**: `test(web-wrap-up): pin exit on invalid COOKIE_SECURE` (skipped if nothing is added; T1 is then closed in `tasks.md` with the evidence inside T2's commit)

---

### T2: Add `front-end/Dockerfile` and `.dockerignore`

**What**: Multi-stage build: `golang` stage runs `go mod download`, `go tool templ generate`, then `go build` of `./src/cmd/web`; runtime is `distroless/static` nonroot, `EXPOSE 3000`. `.dockerignore` lists `bin/`, `.specs/`, `*_templ.go`.
**Where**: `front-end/Dockerfile` (the `.dockerignore` rides in the same commit; one concern)
**Depends on**: T1
**Reuses**: `back-end/Dockerfile`
**Requirement**: OPS-01, OPS-02, OPS-07

**Done when**:

- [x] Red first: `tests/ops` text test fails because the files do not exist.
- [x] Test asserts the `templ generate` line comes before the `go build` line, the build target `./src/cmd/web`, the nonroot base image, `EXPOSE 3000`, and the three `.dockerignore` entries.
- [x] Quick gate passes
- [x] Test count: at least 4 new tests pass

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. 5 new tests in `tests/ops/dockerfile_test.go` (red first: files missing; green after). Gate: `go test ./tests/ops/... ./tests/shared/config/...` passed.

**Commit**: `feat(web-wrap-up): add front-end Dockerfile and dockerignore`

---

### T3: Add the `web` service and `TRUST_FORWARDED_FOR` to the compose file

**What**: New `web` service (`build: ./front-end`, `ports: 3000:3000`, env `API_URL=http://api:8080`, `PORT=3000`, `COOKIE_SECURE=false`, `depends_on: api` plain). Add `TRUST_FORWARDED_FOR: "true"` to `api`.
**Where**: `docker-compose.yml`
**Depends on**: T2
**Requirement**: OPS-03, OPS-04, OPS-05, OPS-08

**Done when**:

- [x] Red first: text test fails on the current compose file.
- [x] Test slices the file by service block and asserts each value in its own block; `depends_on` of `web` has no `condition` line.
- [x] `docker compose config -q` exits 0 (run, if Docker exists).
- [x] Quick gate passes
- [x] Test count: at least 4 new tests pass

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. 4 new tests in `tests/ops/compose_test.go` (red first: no `web` service, no `TRUST_FORWARDED_FOR`; green after). `docker compose config -q` exit 0. Gate: `go test ./tests/ops/... ./tests/shared/config/...` passed.

**Commit**: `feat(web-wrap-up): run the web in compose and trust forwarded IP on the api`

---

### T4: Add `go.work`

**What**: Root `go.work` with `go 1.27.4`, `use ./back-end`, `use ./front-end`.
**Where**: `go.work`
**Depends on**: T3
**Requirement**: OPS-13, OPS-14

**Done when**:

- [x] Red first: text test fails because the file does not exist.
- [x] Test asserts the `go` version equals the one in both `go.mod` files and both `use` lines.
- [x] `go build ./...` passes in `back-end/` and `front-end/` with `go.work` present.
- [x] Full gate passes

**Tests**: unit (text) + build
**Gate**: full

**Status**: ✅ Done. 2 new tests in `tests/ops/gowork_test.go` (red first: `go.work` missing; green after). `go build ./...` ok in `back-end/` and `front-end/` with `go.work` active. Full gate: `make check` exit 0, `back-end` `go test ./...` all ok.

**Commit**: `chore(web-wrap-up): add go.work for local development`

---

### T5: Update the root README

**What**: Add sections "Run with Docker" (command and URLs), "Run locally" (`make run` for the web, back-end command from its docs, web env vars `PORT`, `API_URL`, `COOKIE_SECURE`), "Tests" (commands for both services) and the `TRUST_FORWARDED_FOR` warning about direct API exposure.
**Where**: `README.md`
**Depends on**: T4
**Requirement**: OPS-09, OPS-10, OPS-11, OPS-12

**Done when**:

- [x] Red first: text test fails on the current README.
- [x] Test asserts `docker compose up --build`, `http://localhost:3000`, `http://localhost:8080`, the three variable names, `make check`, the back-end test command, and a warning sentence naming `TRUST_FORWARDED_FOR` and the published `api` port.
- [x] The back-end run and test commands in the README were read from the back-end sources and are correct.
- [x] Quick gate passes
- [x] Test count: at least 4 new tests pass

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. 4 new tests in `tests/ops/readme_test.go` (red first: README had none of the sections; green after). Back-end run command read from `back-end/src/cmd/api/main.go` and `back-end/src/shared/config` (`DATABASE_URL`, `JWT_SECRET`, `PORT`); web defaults read from `front-end/src/shared/config/config.go`. Gate: `go test ./tests/ops/... ./tests/shared/config/...` passed.

**Commit**: `docs(web-wrap-up): document how to run, configure and test`

---

### T6: Prove the stack runs and close the feature docs

**What**: Build and start the whole stack, call `/healthz`, walk register → login → feed with `curl`, then mark statuses.
**Where**: `front-end/.specs/features/web-wrap-up/tasks.md` (the spec traceability rows ride in the same commit)
**Depends on**: T5
**Requirement**: OPS-06

**Done when**:

- [x] `docker compose up --build -d` succeeds; `curl -i http://localhost:3000/healthz` answers `200`.
- [x] `curl` registers a user, logs in (`Set-Cookie: session=...; HttpOnly`) and loads `/` with `200` using that cookie.
- [x] Stack is stopped with `docker compose down` (only what this task started).
- [x] Build gate passes
- [x] Spec traceability rows and `tasks.md` statuses updated in the same commit.

**Tests**: manual end-to-end (evidence pasted in the commit body or `validation.md`)
**Gate**: build

**Status**: ✅ Done. Evidence (manual end-to-end, `docker compose up --build -d` from repo root):
- `curl -i http://localhost:3000/healthz` → `HTTP/1.1 200 OK`, body `{"status":"ok"}`.
- `POST /register` → `303`, `Location: /login?registered=1`.
- `POST /login` → `303`, `Location: /`, `Set-Cookie: session=...; Path=/; Max-Age=86400; HttpOnly; SameSite=Lax`.
- `GET /` with that cookie → `HTTP/1.1 200 OK`.
- `docker compose down` removed only this stack (postgres, api, web, network).
- Build gate: `make check` (front-end) exit 0; `go build ./... && go test ./...` (back-end) ok; `docker compose config -q` exit 0.

**Commit**: `docs(web-wrap-up): record compose run evidence and mark tasks done`

---

### T7: Strengthen the OPS-02 and OPS-10 text tests

**What**: Close the two surviving mutants from the Verifier run. The non-root test also rejects any `USER root` or `USER 0` instruction; the Docker URL assertions look only inside the README section `## Run with Docker`.
**Where**: `front-end/tests/ops/dockerfile_test.go`, `front-end/tests/ops/readme_test.go`, `front-end/tests/ops/helpers_test.go`
**Depends on**: T6
**Requirement**: OPS-02, OPS-10

**Done when**:

- [x] Red first: with `USER root` inserted before `EXPOSE`, the new Dockerfile test fails; with `- API: http://localhost:8080` removed from `README.md`, the README test fails. Both files restored afterwards.
- [x] Both tests pass on the real files.
- [x] Quick gate passes
- [x] Test count: at least 1 new test, none removed or weakened

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. 1 new test (`TestDockerfile_NoUserInstructionSwitchesToRoot`), `TestReadme_DockerRunAndURLs` now scoped to its section through `markdownSection`. Red shown against both mutants, then green on the real files.

**Commit**: `test(web-wrap-up): catch root user and scope docker urls`

---

### T8: Allowlist the USER instruction (Verifier iteration 2)

**What**: Replace the root denylist with an allowlist: every `USER` line names `nonroot` or `65532`, with an optional `:group`. Closes `USER root:root` and `USER 0:0`.
**Where**: `front-end/tests/ops/dockerfile_test.go`
**Depends on**: T7
**Requirement**: OPS-02

**Done when**:

- [x] Red first: with the old logic, `USER root:root`, `USER 0:0`, `USER 0:65532`, `USER 1000` and `user ROOT` are not flagged.
- [x] All spellings flagged after the allowlist; the real Dockerfile passes.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. `disallowedUserLines` plus `TestDisallowedUserLines_AllowlistCatchesEverySpelling`.

**Commit**: `test(web-wrap-up): allow only nonroot USER in Dockerfile`

---

### T9: Assert runtime properties on the last Dockerfile stage (Verifier iteration 3)

**What**: The runtime image and `EXPOSE 3000` are asserted on the last `FROM` stage only. Closes mutant N6 (a trailing `FROM alpine` stage).
**Where**: `front-end/tests/ops/dockerfile_test.go`
**Depends on**: T8
**Requirement**: OPS-02

**Done when**:

- [x] Red first: with `runtimeStage` returning the whole file, the stage tests fail, including the trailing-`alpine` case.
- [x] Green after `runtimeStage` starts at the last `FROM`.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. `runtimeStage`, `TestDockerfile_RuntimeStageIsNonRootImage`, `TestRuntimeStage_AnchorsOnLastFrom`.

**Commit**: `test(web-wrap-up): assert runtime properties on the last Dockerfile stage`

---

### T10: Match values as whole fields and lines (Verifier iteration 4)

**What**: Close mutant F6 (`EXPOSE 30000`) and the same prefix hole in the build path, compose lines and `go.work` directives.
**Where**: `front-end/tests/ops/dockerfile_test.go`, `compose_test.go`, `gowork_test.go`, `helpers_test.go`, `helpers_line_test.go`
**Depends on**: T9
**Requirement**: OPS-02

**Done when**:

- [x] Red first: `EXPOSE 30000`, `EXPOSE 3000/tcp`, `./src/cmd/webx`, `- api2`, `http://api:80801` and `use ./back-end-x` were accepted by a substring match.
- [x] Green after `hasInstruction` (whole field) and `hasLine` (whole trimmed line).
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. `hasInstruction`, `hasLine` and two table tests; two commits.

**Commit**: `test(web-wrap-up): match EXPOSE port and build path as whole fields` and `test(web-wrap-up): match compose and go.work values as whole lines`

---

### T11: Scope README, Dockerfile order and compose port checks (Verifier iteration 5)

**What**: Close the surviving mutants from iteration 5. README checks run inside their own section and match whole lines; templ generate and go build are ordered by `RUN` lines, skipping comments; the published web port must be the whole line `- "3000:3000"`.
**Where**: `front-end/tests/ops/readme_test.go`, `front-end/tests/ops/dockerfile_test.go`, `front-end/tests/ops/compose_test.go`, `front-end/tests/ops/helpers_test.go`
**Depends on**: T10
**Requirement**: OPS-01, OPS-10

**Done when**:

- [x] Each mutant fails the matching test on the real files, then the files are restored: README `localhost:30000` and `localhost:80801` (R1, R2), `COOKIE_SECURE` row renamed (R5), `make check` swapped for `make test` (R6), `make run` inside an HTML comment (R8), commented `RUN go tool templ generate` (G4, G5), `# - "3000:3000"` next to `"3001:3000"` (C3).
- [x] All tests pass on the real files.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. 8 mutants killed (R1, R2, R5, R6, R8, G4, G5, C3). Residual risk accepted: C12 (`environment:` renamed to `labels:`), because plain-text tests cannot see YAML structure.

**Commit**: `test(web-wrap-up): scope README checks to their section and whole lines`, `test(web-wrap-up): order templ generate and build by RUN lines` and `test(web-wrap-up): match the published web port as a whole line`

---

### T12: Find templ generate and go build by command, in the copied stage (Verifier iteration 6)

**What**: Strip the shell comment (` #` onward) from each `RUN` command and split it on `&&`. Require a command starting with `go tool templ generate` and a later `go build` command whose last field is `./src/cmd/web`, both in the stage the runtime stage copies from (`COPY --from=build`).
**Where**: `front-end/tests/ops/dockerfile_test.go`, `helpers_test.go`
**Depends on**: T11
**Requirement**: OPS-01

**Done when**:

- [x] Red first: each mutant (H1-H5: `RUN echo go tool templ generate`, `RUN true # go tool templ generate`, templ in an unused stage, `./src/cmd/api` build with `./src/cmd/web` after `&&` or `#`) passes the current tests on a scratch copy, then fails the matching test once the fix is in. Files are restored afterwards.
- [x] All tests pass on the real files.
- [x] Table tests cover any new helper.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. Fix 1 of the iteration 6 report. Red first: H1-H5 survived the old tests on a scratch copy; with the fix all five are killed (`dockerfile_test.go:116`, `:119`) and the real files pass. New helpers: `runCommands` (`helpers_test.go`, table test `TestRunCommands_StripsCommentAndSplitsOnAnd`), `copiedStageCommands`, `buildSteps` (table test `TestBuildSteps_FindsCommandsInTheCopiedStageOnly`, 11 cases). Gate: `go test ./tests/ops/... ./tests/shared/config/...` → 41 passed.

**Commit**: `test(web-wrap-up): find templ generate and build by command in the copied stage`

---

### T13: Tie compose values to their parent key (Verifier iteration 6)

**What**: End `serviceBlock` at any line with no indent. Add `childLines(block, key)` returning the lines exactly one indent level under `key:`, stopping at the next sibling. Assert `- "3000:3000"` under `ports`, the three variables under `environment` and `- api` under `depends_on`.
**Where**: `front-end/tests/ops/compose_test.go`, `helpers_test.go`
**Depends on**: T12
**Requirement**: OPS-03, OPS-04, OPS-05

**Done when**:

- [x] Red first: each mutant (C12 `environment:` renamed to `labels:`, H7 `depends_on: [postgres]` plus `profiles: [api]`, H8 top-level `x-notes:` after `web`, H9 `ports:` renamed to `labels:`, H10 value inside a block scalar) passes the current tests on a scratch copy, then fails the matching test once the fix is in. Files are restored afterwards.
- [x] All tests pass on the real files.
- [x] Table tests cover any new helper.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. Fix 2 of the iteration 6 report. This also retires the C12 residual risk accepted in T11 (`compose_test.go:11`, `:18`).
- Red first: C12, H7, H8, H9 and H10 all passed the old tests on a scratch copy. With the fix each fails the matching test: C12 and H10 `TestCompose_WebEnvironment`, H7 `TestCompose_WebDependsOnApiWithoutCondition`, H8 and H9 `TestCompose_WebBuildsFrontEndAndPublishes3000`. Scratch discarded; real tree untouched.
- Helpers `serviceLines` and `childLines` (`helpers_test.go`) have table tests in `helpers_line_test.go`. The `api` `TRUST_FORWARDED_FOR` check also moved under `environment` because `serviceBlock` now returns lines.
- Gate: `go tool templ generate && go test ./tests/ops/... ./tests/shared/config/...` → 43 passed.
- Deviations:
  - H7 mutant form: `depends_on: [postgres]` inline already failed the old tests (the `depends_on:` line vanished). The scratch mutant keeps `depends_on:` with `- postgres` and adds `profiles:` with `- api`, which is the form that stayed green.
  - Scope: the `api` `TRUST_FORWARDED_FOR` test moved under `environment` too, since `serviceBlock` now returns lines. Only the `web` checks were listed in the task.

**Commit**: `test(web-wrap-up): tie compose values to their parent key`

---

### T14: Reject `.dockerignore` negations of listed paths (Verifier iteration 6)

**What**: Fail when any line is `!` followed by one of the three required entries.
**Where**: `front-end/tests/ops/dockerfile_test.go`
**Depends on**: T13
**Requirement**: OPS-07

**Done when**:

- [x] Red first: each mutant (H13 later `!bin/`, H14 later `!*_templ.go`) passes the current tests on a scratch copy, then fails the matching test once the fix is in. Files are restored afterwards.
- [x] All tests pass on the real files.
- [x] Table tests cover any new helper.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. H13 (`!bin/`) and H14 (`!*_templ.go`) passed the old tests on a scratch copy, then failed `TestDockerignore_DoesNotNegateListedPaths` (`dockerfile_test.go:329`) with the fix. New helper `dockerignoreNegations` has a table test (`:335`, 7 cases). Scratch removed; real files untouched. Quick gate green.

**Commit**: `test(web-wrap-up): reject dockerignore negations of listed paths`

---

### T15: Strip multi-line HTML comments from the README (Verifier iteration 6)

**What**: Strip every `<!--` ... `-->` span, across lines, once before the section and line checks.
**Where**: `front-end/tests/ops/readme_test.go`, `helpers_test.go`
**Depends on**: T14
**Requirement**: OPS-09, OPS-10, OPS-11

**Done when**:

- [x] Red first: each mutant (H15, H16, H17, H21: required content, URLs, variable rows and warning inside a multi-line HTML comment) passes the current tests on a scratch copy, then fails the matching test once the fix is in. Files are restored afterwards.
- [x] All tests pass on the real files.
- [x] Table tests cover any new helper.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. H15, H16, H17 and H21 passed the old tests on a scratch copy of the README, then failed with the fix. New helper `stripHTMLComments` has a table test (`helpers_line_test.go:95`, 6 cases); `readReadme` feeds the four README tests. README restored. Quick gate green.

**Commit**: `test(web-wrap-up): ignore multi-line HTML comments in README checks`

---

### T16: Pin the OPS-09 warning clauses (Verifier iteration 6)

**What**: Assert the warning line holds the exact clauses `safe only when clients cannot reach the API directly` and `is published for local use only`.
**Where**: `front-end/tests/ops/readme_test.go`
**Depends on**: T15
**Requirement**: OPS-09

**Done when**:

- [x] Red first: each mutant (H18 inverted sentence ("safe even when clients reach the API directly"), H19 without "for local use only") passes the current tests on a scratch copy, then fails the matching test once the fix is in. Files are restored afterwards.
- [x] All tests pass on the real files.
- [x] Table tests cover any new helper.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. H18 and H19 survived the old test and fail the new one (`readme_test.go:54-57` clauses in the warning table); README restored, quick gate green. Fix 5 of the iteration 6 report; closes the OPS-09 spec-precision gap (`readme_test.go:46`, `:54`).

**Commit**: `test(web-wrap-up): pin the exact OPS-09 warning clauses`

---

### T17: Match the README Tests line by prefix (Verifier iteration 6)

**What**: Require the Tests lines to start with ``- Web: `make check` `` and ``- API: `go test ./...` ``.
**Where**: `front-end/tests/ops/readme_test.go`
**Depends on**: T16
**Requirement**: OPS-12

**Done when**:

- [x] Red first: each mutant (H20 ``- Web: `make test` ... (`make check` is optional)``) passes the current tests on a scratch copy, then fails the matching test once the fix is in. Files are restored afterwards.
- [x] All tests pass on the real files.
- [x] Table tests cover any new helper.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. H20 passed the old test on a scratch edit of `README.md` and fails the new one (`no line starts with - Web: `make check``); README restored. Quick gate passes. Fix 6 of the iteration 6 report, Cosmetic (`readme_test.go:36`). After T17, re-run the Verifier only if the user asks.

**Commit**: `test(web-wrap-up): match the README tests line by prefix`

---

### T18: Close the cheap Minor gaps of Verifier iteration 7

**What**: README tests also pin the directories (`front-end/`, `back-end/`), `JWT_SECRET=` and `PORT=` in the API command, and the clause "Do not publish that port in a real deployment". Compose tests reject `profiles:`, `user:`, `command:` and `entrypoint:` on `web`, and require `- "8080:8080"` on `api`.
**Where**: `front-end/tests/ops/readme_test.go`, `front-end/tests/ops/compose_test.go`
**Depends on**: T17
**Requirement**: OPS-09, OPS-11, OPS-12, OPS-05, OPS-08

**Done when**:

- [x] Red first: each mutant (L1 wrong directory, L2 inverted remedial sentence, L3 API command without `JWT_SECRET`, L4 wrong Tests directory, M4 `api` ports removed, M5 `user: root` on `web`) passes the old tests and fails the matching new test on a scratch copy. Files are restored afterwards.
- [x] All tests pass on the real files.
- [x] Quick gate passes

**Tests**: unit (text)
**Gate**: quick

**Status**: ✅ Done. Fix Plans 1, 2 and 4 of the iteration 7 report. Gate: `go tool templ generate && go test ./tests/ops/... ./tests/shared/config/...` → 48 passed (2 new tests). Left open on purpose: Dockerfile wiring (J1, J2, M1-M3), which needs a real `docker build`, and the Cosmetic tail. No re-run of the Verifier.

**Commit**: `test(web-wrap-up): pin README directories and warning, reject web run overrides`

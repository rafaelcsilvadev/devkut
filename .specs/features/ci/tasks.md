# CI Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path.

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: skipped (one workflow file, no architectural decisions)
**Spec**: `.specs/features/ci/spec.md`
**Status**: In Progress (T1, T2 done)

---

## Test Coverage Matrix

> Generated from codebase, project guidelines, and spec - confirm before Execute. Guidelines found: `CLAUDE.md` (tests live apart from production code; see red first).

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Back-end Go code (unchanged by this feature) | integration + unit | Not touched; must stay green | `back-end/tests/**/*_test.go` | `cd back-end && go test -race ./...` |
| Workflow file (config) | none | - (build gate only) | `.github/workflows/*.yml` | build gate only |

A workflow cannot be unit tested locally. Its gate runs the same commands the job runs, plus a YAML structure check. The real proof is the first run on GitHub (listed in Open items).

## Gate Check Commands

> Generated from codebase - confirm before Execute.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Not used (no unit tests in this feature) | - |
| Full | Not used (no integration tests in this feature) | - |
| Build | Every task (config-only) | YAML parses and has the expected jobs/steps, then the job's own commands run locally: `gofmt -l back-end`, `cd back-end && go vet ./... && go test -race ./...`, `npx @redocly/cli@2.92.0 lint openapi.yaml`, `docker build back-end` |

---

## Execution Plan

### Phase 1: Workflow

```
T1 → T2 → T3
```

---

## Task Breakdown

### T1: Create workflow with the back-end job

**What**: Create the workflow with triggers, least-privilege permissions, concurrency, and the `back-end` job (gofmt, vet, race tests).
**Where**: `.github/workflows/ci.yml`
**Depends on**: None
**Reuses**: `back-end/go.mod` Go version; `back-end/tests/testdb` (starts Postgres itself, so no service container)
**Requirement**: CI-01, CI-02, CI-05

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Triggers are `pull_request` on `main` and `push` on `main`, with no path filters
- [x] Top-level `permissions` is exactly `contents: read`; no `secrets.` reference in the file
- [x] `concurrency` cancels in-progress runs of the same ref
- [x] `back-end` job uses `actions/setup-go` with `go-version-file: back-end/go.mod`
- [x] `back-end` job fails when `gofmt -l back-end` prints anything, then runs `go vet ./...` and `go test -race ./...` in `back-end/`
- [x] Build gate passes

**Tests**: none
**Gate**: build

**Commit**: `ci: add workflow with back-end checks`

**Status**: ✅ Done

---

### T2: Add the openapi job

**What**: Add the `openapi` job that lints `openapi.yaml`.
**Where**: `.github/workflows/ci.yml` (modify)
**Depends on**: T1
**Reuses**: `redocly.yaml`, README lint command
**Requirement**: CI-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] `openapi` job runs `npx @redocly/cli@2.92.0 lint openapi.yaml` from the repo root
- [x] Lint exits 0 locally on the current `openapi.yaml`, and exits non-zero when a `$ref` is broken in a scratch copy
- [x] Build gate passes

**Tests**: none
**Gate**: build

**Commit**: `ci: lint the OpenAPI contract`

**Status**: ✅ Done

---

### T3: Add the docker job

**What**: Add the `docker` job that builds the image without pushing.
**Where**: `.github/workflows/ci.yml` (modify)
**Depends on**: T2
**Reuses**: `back-end/Dockerfile`
**Requirement**: CI-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] `docker` job builds `back-end/Dockerfile` with context `back-end` and `push: false`
- [ ] Local `docker build back-end` exits 0
- [ ] Build gate passes

**Tests**: none
**Gate**: build

**Commit**: `ci: build the back-end image`

---

## Phase Execution Map

```
Phase 1:  T1 ------→ T2 ------→ T3
```

## Task Granularity Check

| Task | Scope | Status |
| ---- | ----- | ------ |
| T1: workflow + back-end job | 1 file, 1 job (plus header) | ✅ Granular |
| T2: openapi job | 1 job | ✅ Granular |
| T3: docker job | 1 job | ✅ Granular |

## Diagram-Definition Cross-Check

| Task | Depends On (task body) | Diagram Shows | Status |
| ---- | ---------------------- | ------------- | ------ |
| T1 | None | none | ✅ Match |
| T2 | T1 | T1 → T2 | ✅ Match |
| T3 | T2 | T2 → T3 | ✅ Match |

## Test Co-location Validation

| Task | Code Layer Created/Modified | Matrix Requires | Task Says | Status |
| ---- | --------------------------- | --------------- | --------- | ------ |
| T1 | Workflow file (config) | none | none | ✅ OK |
| T2 | Workflow file (config) | none | none | ✅ OK |
| T3 | Workflow file (config) | none | none | ✅ OK |

## Open items

- First real run on GitHub is the final proof. Manual step: enable branch protection on `main` and require the `back-end`, `openapi` and `docker` checks.

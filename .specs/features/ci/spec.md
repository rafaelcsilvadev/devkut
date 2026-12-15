# Continuous Integration Specification

## Problem Statement

Nothing runs the back-end tests, the OpenAPI lint or the Docker build when code is pushed. A broken test, a drifted `openapi.yaml` or an image that no longer builds is only found by hand, after merge. A GitHub Actions workflow must run these checks on every pull request and on `main`.

## Goals

- [ ] Every pull request to `main` runs back-end checks, the OpenAPI lint and the Docker build, and shows one pass/fail status per job.
- [ ] A change that breaks tests, `go vet`, formatting, the contract or the image build cannot show a green check.

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Deploy / CD / image push to a registry | No deploy target exists yet. |
| Front-end checks | `front-end/` has no code yet. Add a job when it does. |
| Coverage reports and thresholds | No coverage policy decided. |
| Dependabot / dependency updates | Separate concern, own PR. |
| Branch protection rules | Repo setting in GitHub, not a file in the repo. Listed as a manual step. |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Triggers | `pull_request` targeting `main`, and `push` to `main` | Covers review and post-merge; avoids double runs on every feature-branch push. | n |
| Go version | Read from `back-end/go.mod` (`go-version-file`) | One source of truth, no drift with the Dockerfile. | n |
| Integration tests need Docker | Run on `ubuntu-latest`, which ships Docker, so testcontainers works with no service container | `back-end/tests/testdb` starts `postgres:16-alpine` itself. | n |
| Jobs | Three parallel jobs: `back-end` (format, vet, test), `openapi` (lint), `docker` (build, no push) | Each failure points to one cause; jobs run in parallel. | n |
| Format check | `gofmt -l` must print nothing | No linter config exists; gofmt adds no new tool. | n |
| Race detector | `go test -race ./...` | Server has rate limiters and shared state; cost is small. | n |
| Redocly version | `npx @redocly/cli@<pinned>` in workflow | Same command as README, pinned so CI does not change under us. | n |
| Action versions | Pinned to a major tag (`actions/checkout@v4`, etc.) | Readable and gets patch fixes; SHA pinning is overkill for a portfolio repo. | n |
| Permissions | `contents: read` only | Least privilege; no job writes. | n |
| Stale runs | `concurrency` group per ref cancels older runs on the same PR | Saves minutes. | n |

**Open questions:** none - all resolved or logged above.

---

## User Stories

### P1: Back-end checks on every PR ⭐ MVP

**User Story**: As the repo owner, I want tests, vet and format checked automatically so that a broken back-end is caught before merge.

**Why P1**: The back-end is the only code with tests; this is the core value of CI.

**Acceptance Criteria**:

1. WHEN a pull request targets `main` THEN the workflow SHALL run the `back-end` job.  <!-- event-driven -->
2. WHEN a push lands on `main` THEN the workflow SHALL run the `back-end` job.  <!-- event-driven -->
3. WHEN the `back-end` job runs THEN it SHALL execute `go vet ./...` and `go test -race ./...` from `back-end/`.  <!-- event-driven -->
4. IF `gofmt -l` lists any file under `back-end/` THEN the `back-end` job SHALL fail.  <!-- unwanted-behavior -->
5. IF any Go test fails THEN the `back-end` job SHALL fail.  <!-- unwanted-behavior -->
6. The `back-end` job SHALL use the Go version declared in `back-end/go.mod`.  <!-- ubiquitous -->

**Independent Test**: Open a PR that adds a failing test; the `back-end` check turns red. Fix it; the check turns green.

---

### P1: OpenAPI contract stays valid ⭐ MVP

**User Story**: As the repo owner, I want the contract linted in CI so that `openapi.yaml` never merges invalid.

**Why P1**: The contract is the front-end's source of truth (CONTRACT-08).

**Acceptance Criteria**:

1. WHEN a pull request targets `main` THEN the workflow SHALL run the `openapi` job, which runs `redocly lint openapi.yaml` from the repo root.  <!-- event-driven -->
2. IF the lint reports any error THEN the `openapi` job SHALL fail.  <!-- unwanted-behavior -->

**Independent Test**: Break a `$ref` in `openapi.yaml` on a branch; the `openapi` check turns red.

---

### P2: Docker image keeps building

**User Story**: As the repo owner, I want the image built in CI so that a broken `Dockerfile` or build step is found before deploy time.

**Why P2**: Nothing ships yet, but `docker-compose.yml` depends on the image.

**Acceptance Criteria**:

1. WHEN a pull request targets `main` THEN the workflow SHALL run the `docker` job, which builds `back-end/Dockerfile` without pushing.  <!-- event-driven -->
2. IF the image build fails THEN the `docker` job SHALL fail.  <!-- unwanted-behavior -->

**Independent Test**: Add a bad `COPY` path to the Dockerfile on a branch; the `docker` check turns red.

---

### P2: Safe and cheap runs

**User Story**: As the repo owner, I want the workflow to run with least privilege and no wasted runs so that CI is safe and fast.

**Why P2**: Hardening, no new behavior.

**Acceptance Criteria**:

1. The workflow SHALL declare `permissions: contents: read` and no other permission.  <!-- ubiquitous -->
2. WHEN a new commit is pushed to a ref that already has a run in progress THEN the workflow SHALL cancel the older run.  <!-- event-driven -->
3. The workflow SHALL NOT use any repository secret.  <!-- ubiquitous -->

**Independent Test**: Read the workflow file; push two commits quickly and see the first run cancelled.

---

## Edge Cases

- IF the PR touches only `.md` files THEN the workflow SHALL still run (no path filters), so required checks never stay pending.
- IF the Docker daemon is unavailable on the runner THEN the `back-end` job SHALL fail instead of skipping the integration tests.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| CI-01 | P1: Back-end checks (triggers, AC 1-2) | Tasks | Implementing |
| CI-02 | P1: Back-end checks (vet, test, gofmt, Go version, AC 3-6) | Tasks | Implementing |
| CI-03 | P1: OpenAPI contract (AC 1-2) | Tasks | Implementing |
| CI-04 | P2: Docker image (AC 1-2) | Tasks | Implementing |
| CI-05 | P2: Safe and cheap runs (AC 1-3) | Tasks | Implementing |

**Coverage:** 5 total, 0 mapped to tasks, 5 unmapped ⚠️

---

## Success Criteria

- [ ] A PR with a failing test, unformatted Go, a bad contract or a broken Dockerfile shows a red check for exactly the matching job.
- [ ] A clean PR shows three green checks in under 10 minutes.

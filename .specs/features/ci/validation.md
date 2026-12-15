# CI Validation

**Result**: PASS

**Diff range**: `5c42cce..d5ebe92` (spec/tasks commit, then T1-T3)
**Verifier**: standalone fresh-eyes pass by the same session (no sub-agent was spawned, so author = verifier). Treat the independence claim as weak.

## Per-AC evidence

| Requirement | AC | Evidence | Outcome |
| ----------- | -- | -------- | ------- |
| CI-01 | PR to `main` runs `back-end` | `.github/workflows/ci.yml:4` `branches: [main]` under `pull_request` | Met |
| CI-01 | push to `main` runs `back-end` | `.github/workflows/ci.yml:7` `branches: [main]` under `push` | Met |
| CI-02 | vet + race tests in `back-end/` | `.github/workflows/ci.yml:41` `run: go vet ./...`; `:46` `run: go test -race ./...`; `:22` `working-directory: back-end` | Met |
| CI-02 | gofmt failure fails the job | `.github/workflows/ci.yml:33-37` `gofmt -l .` then `exit 1` (red proven on a scratch unformatted file) | Met |
| CI-02 | Go version from `go.mod` | `.github/workflows/ci.yml:28` `go-version-file: back-end/go.mod` | Met |
| CI-03 | `openapi` lint, fails on error | `.github/workflows/ci.yml:59` `npx --yes @redocly/cli@2.92.0 lint openapi.yaml`; exit 0 on real file, exit 1 on a broken `$ref` | Met |
| CI-04 | `docker` build without push | `.github/workflows/ci.yml:73-74` `context: back-end`, `push: false`; `docker build back-end` exit 0 | Met |
| CI-05 | read-only permissions | `.github/workflows/ci.yml:9-10` `permissions: contents: read` | Met |
| CI-05 | cancel older runs | `.github/workflows/ci.yml:14` `cancel-in-progress: true` | Met |
| CI-05 | no secrets | `grep -c 'secrets\.' .github/workflows/ci.yml` = 0 | Met |
| Edge | no path filters | `.github/workflows/ci.yml:3-7` has no `paths` key | Met |
| Edge | Docker daemon missing fails the job | No `continue-on-error` or skip; testcontainers errors with `t.Fatalf` at `back-end/tests/testdb/testdb.go:40` | Met |

## Discrimination sensor

Checker script in the scratchpad parsed the workflow and compared it to the ACs. It passed on the real file and killed all 7 mutants made on scratch copies: `-race` removed, `contents: write`, `cancel-in-progress: false`, `push: true`, `go vet` replaced by `true`, lint replaced by `--version`, branch `main` replaced by `dev`. The `go vet` mutant made the checker crash (YAML parsed `run: true` as a boolean), which still counts as caught. Real tree was not touched.

## Gaps

- The workflow has not run on GitHub yet. Local proof covers the commands and the YAML (`actionlint` clean), not the runner environment (Docker daemon, `type=gha` cache, `npx` download).
- `-race` and Postgres container startup may be slower on the runner than the 15 min timeout allows. Unknown until the first run.

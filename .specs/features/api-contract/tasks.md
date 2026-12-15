# API Contract: Tasks

Each task is one commit. Every commit builds and passes tests.

## T1. Publish the contract and spec (done)

- Files: `openapi.yaml`, `.specs/features/api-contract/spec.md`
- Commit: `docs: add OpenAPI contract and spec for the front-end`
- Covers: CONTRACT-01..07
- Done when: YAML parses and lists the 6 routes. Verified.

## T2. Document design and tasks

- Files: `design.md`, `tasks.md`
- Commit: `docs(specs): add design and tasks for the API contract`
- Depends on: T1

## T3. Extract the route list from `Run` (refactor) (done)

- Files: `back-end/src/app/app.go`
- Commit: `refactor(back-end): extract API route patterns from Run`
- Change: new `APIRoutes` returning the pattern list used by `Run`. No behavior change.
- Done when: existing tests pass unchanged.
- Depends on: T1

## T4. Contract sync test (see red first)

- Files: `back-end/tests/contract/openapi_routes_test.go`, `go.mod`, `go.sum`
- Commit: `test(back-end): fail when openapi.yaml and the router drift apart`
- Covers: CONTRACT-08
- Steps:
  1. Write the test. Temporarily remove `/feed` from `openapi.yaml`, run it, confirm it fails naming `GET /feed`. Restore the file.
  2. Run again, confirm it passes.
- Depends on: T3

## T5. Lint the contract

- Files: `README.md` (one line on how to lint)
- Commit: `docs: document how to lint the OpenAPI contract`
- Command: `npx @redocly/cli lint openapi.yaml`
- Done when: lint reports no errors.
- Depends on: T1

## Requirement traceability

| Requirement | Task |
|-------------|------|
| CONTRACT-01..07 | T1 |
| CONTRACT-08 | T3, T4 |
| Validation (lint) | T5 |

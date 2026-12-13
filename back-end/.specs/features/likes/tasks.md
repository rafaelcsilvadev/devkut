# Likes Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/likes/design.md`
**Status**: Draft

---

## Test Coverage Matrix

> Generated from the spec, `.specs/features/foundation/design.md` and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config yet - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Service | unit | All branches; 1:1 to spec ACs; every listed edge case; fake repositories | `back-end/tests/modules/likes/service/*_test.go` | `cd back-end && go test ./tests/modules/likes/service/...` |
| Controller / router / middleware | integration | Every route in scope: happy + edge + error paths; `httptest` through the real router, real services, fake repositories | `back-end/tests/modules/likes/controller/*_test.go` | `cd back-end && go test ./tests/modules/likes/controller/...` |
| Repository (postgres) | integration | Key query paths, error paths, constraints; real PostgreSQL via testcontainers | `back-end/tests/modules/likes/repository/*_test.go` | `cd back-end && go test ./tests/modules/likes/repository/...` |
| Utility (token, security, cursor; shared: config, httpx, db runner) | unit | All branches | `back-end/tests/modules/likes/<pkg>/*_test.go`, shared in `back-end/tests/shared/<pkg>/*_test.go` | `cd back-end && go test ./tests/modules/likes/... ./tests/shared/...` |
| App wiring | integration | Boots against real PostgreSQL, serves, shuts down | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| Model / interfaces / SQL schema / Docker files | none | Build gate only; schema is exercised by repository tests | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI yet) - confirm before Execute. No `golangci-lint` installed, so lint = `go vet` + `gofmt`.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with unit/service/controller tests only (no Docker) | `cd back-end && go test ./tests/modules/likes/service/... ./tests/modules/likes/controller/... ./tests/shared/...` |
| Full | Tasks with repository or app integration tests (needs Docker) | `cd back-end && go test ./...` |
| Build | Model/interface/schema/Docker tasks and end of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Persistence

Repository contract and postgres implementation.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1
T1 → T2
```

### Phase 2: Service

Like and unlike.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1 → T3
T3 → T4
```

### Phase 3: HTTP

Controller and wiring.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T4 → T5
T2 → T6
T5 → T6
```

---

## Task Breakdown

### T1: Create LikeRepository interface

**What**: `Add(ctx, userID, postID)`, `Remove(ctx, userID, postID)` and `State(ctx, userID, postID) (model.LikeState, error)`, plus an in-memory fake in `tests/modules/likes/fakes/like_repository.go` with its own in-memory state (posts and likes sets; no import of the posts module).
**Where**: `back-end/src/modules/likes/repository/like.go`
**Depends on**: None
**Reuses**: Foundation design patterns
**Requirement**: LIKE-01, LIKE-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Interface and fake compile; fake `Add` is idempotent and returns `ErrPostNotFound` for an unknown post
- [x] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `feat(back-end): add like repository contract and fake`

---

### T2: Implement Postgres LikeRepository

**What**: `Add` with `ON CONFLICT DO NOTHING`, FK violation `23503` -> `ErrPostNotFound`; `Remove` as a plain delete.
**Where**: `back-end/src/modules/likes/repository/postgres/like.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: LIKE-01, LIKE-02, LIKE-03, LIKE-04, LIKE-05, LIKE-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Real container tests: add once and twice leaves one row; remove existing and missing both succeed; unknown post returns `post_not_found`
- [x] Concurrency: 50 distinct users like the same post in parallel -> `like_count` is 50; the same user liking 20 times in parallel -> 1
- [x] Inserting a duplicate `(user_id, post_id)` directly fails on the primary key (`LIKE-06`)
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): add postgres like repository`

---

### T3: Implement LikeService.Like

**What**: `Add`, then `LikeRepository.State` for the response; unknown post -> `ErrPostNotFound`.
**Where**: `back-end/src/modules/likes/service/like.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: LIKE-01, LIKE-02, LIKE-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests: first like returns count 1 and `liked_by_me` true; repeat keeps 1; two users give 2; unknown post returns `post_not_found`; liking own post works
- [x] Gate passes: `go test ./tests/modules/likes/service/... ./tests/modules/likes/controller/... ./tests/shared/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add like service`

---

### T4: Implement LikeService.Unlike

**What**: `State` first (404 if missing), `Remove`, then `State` again for the response; removing a like that does not exist succeeds.
**Where**: `back-end/src/modules/likes/service/like.go (modify)`
**Depends on**: T3
**Reuses**: Foundation design patterns
**Requirement**: LIKE-03, LIKE-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] Tests: unlike drops the count and sets `liked_by_me` false; unlike without like returns 200 data with count unchanged; unknown post returns `post_not_found`
- [ ] Gate passes: `go test ./tests/modules/likes/service/... ./tests/modules/likes/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add unlike service`

---

### T5: Create LikeController

**What**: `PUT` and `DELETE /posts/{id}/like`; invalid UUID -> `ErrPostNotFound`; 200 `{like_count, liked_by_me}`.
**Where**: `back-end/src/modules/likes/controller/like.go`
**Depends on**: T4
**Reuses**: Foundation design patterns
**Requirement**: LIKE-01, LIKE-02, LIKE-03, LIKE-04

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] httptest through the real router: 200 shapes for PUT, repeated PUT, DELETE, DELETE without like; 404 `post_not_found` for unknown id and for `not-a-uuid` on both methods; 401 without token
- [ ] Gate passes: `go test ./tests/modules/likes/service/... ./tests/modules/likes/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): add like controller`

---

### T6: Wire likes in router and app

**What**: Register the two routes in `NewRouter`; construct repository, service and controller in `app.Run`.
**Where**: `back-end/src/app/router.go (modify)`
**Depends on**: T2, T5
**Reuses**: Foundation design patterns
**Requirement**: LIKE-01, LIKE-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] App test over real HTTP: two users like one post (count 2), one unlikes (count 1), repeated PUT stays 1, feed shows the same counts and `liked_by_me` per viewer
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): wire likes into the application`

---

## Phase Execution Map

```
Phase 1 > Phase 2 > Phase 3

Phase 1:  T1, T2
Phase 2:  T3, T4
Phase 3:  T5, T6
```

Execution is strictly sequential within and across phases.

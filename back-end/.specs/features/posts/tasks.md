# Posts and Feed Tasks

## Execution Protocol (MANDATORY -- do not skip)

Implement these tasks with the `tlc-spec-driven` skill: **activate it by name and follow its Execute flow and Critical Rules.** Do not search for skill files by filesystem path. The skill is the source of truth for the full flow (per-task cycle, sub-agent delegation, adequacy review, Verifier, discrimination sensor).

**If the skill cannot be activated, STOP and tell the user - do not proceed without it.**

---

**Design**: `.specs/features/posts/design.md`
**Status**: Draft

---

## Test Coverage Matrix

> Generated from the spec, `.specs/features/foundation/design.md` and CLAUDE.md (tests apart from production code, see red first). Guidelines found: `CLAUDE.md` (Development workflow); no test config yet - strong defaults applied. Confirm before Execute.

| Code Layer | Required Test Type | Coverage Expectation | Location Pattern | Run Command |
| ---------- | ------------------ | -------------------- | ---------------- | ----------- |
| Service | unit | All branches; 1:1 to spec ACs; every listed edge case; fake repositories | `back-end/tests/modules/posts/service/*_test.go` | `cd back-end && go test ./tests/modules/posts/service/...` |
| Controller / router / middleware | integration | Every route in scope: happy + edge + error paths; `httptest` through the real router, real services, fake repositories | `back-end/tests/modules/posts/controller/*_test.go` | `cd back-end && go test ./tests/modules/posts/controller/...` |
| Repository (postgres) | integration | Key query paths, error paths, constraints; real PostgreSQL via testcontainers | `back-end/tests/modules/posts/repository/*_test.go` | `cd back-end && go test ./tests/modules/posts/repository/...` |
| Utility (token, security, cursor; shared: config, httpx, db runner) | unit | All branches | `back-end/tests/modules/posts/<pkg>/*_test.go`, shared in `back-end/tests/shared/<pkg>/*_test.go` | `cd back-end && go test ./tests/modules/posts/... ./tests/shared/...` |
| App wiring | integration | Boots against real PostgreSQL, serves, shuts down | `back-end/tests/app/*_test.go` | `cd back-end && go test ./tests/app/...` |
| Model / interfaces / SQL schema / Docker files | none | Build gate only; schema is exercised by repository tests | - | build gate only |

## Gate Check Commands

> Generated from the repo (no CI yet) - confirm before Execute. No `golangci-lint` installed, so lint = `go vet` + `gofmt`.

| Gate Level | When to Use | Command |
| ---------- | ----------- | ------- |
| Quick | Tasks with unit/service/controller tests only (no Docker) | `cd back-end && go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/shared/...` |
| Full | Tasks with repository or app integration tests (needs Docker) | `cd back-end && go test ./...` |
| Build | Model/interface/schema/Docker tasks and end of each phase | `cd back-end && go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./...` |

---

## Execution Plan

Phases are ordered and run sequentially - each phase completes before the next begins, and tasks within a phase execute in order.

### Phase 1: Schema and contracts

Posts and likes tables, model, repository interface.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T1
T1 → T2
T2 → T3
```

### Phase 2: Persistence

Cursor helper and postgres repository.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T2 → T4
T3 → T5
T1 → T5
```

### Phase 3: Service

Create and feed rules.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T3 → T6
T4 → T7
T6 → T7
```

### Phase 4: HTTP

Controller and wiring.

Tasks run in numeric order. Arrows are `Depends on` edges.

```
T7 → T8
T5 → T9
T8 → T9
```

---

## Task Breakdown

### T1: Create posts and likes migration

**What**: `0002_posts_likes.up.sql` / `.down.sql` as in the design (feed index, likes primary key and FKs).
**Where**: `back-end/src/shared/migrations/0002_posts_likes.up.sql`
**Depends on**: None
**Reuses**: Foundation design patterns
**Requirement**: POST-01, LIKE-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Applies after `0001_users` and reverts cleanly (checked in T5 tests)
- [x] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `feat(back-end): add posts and likes migration`

---

### T2: Create post models

**What**: `model.PostView`, `Author`, `FeedCursor`, `FeedPage` with JSON tags matching the spec fields (`like_count`, `liked_by_me`, `created_at`, `next_cursor`).
**Where**: `back-end/src/modules/posts/model/post.go`
**Depends on**: T1
**Reuses**: Foundation design patterns
**Requirement**: POST-01, POST-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Compiles; JSON field names match the spec
- [x] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `feat(back-end): add post models`

---

### T3: Create PostRepository interface

**What**: `Create`, `GetView`, `Feed` as in the design, plus an in-memory fake in `tests/modules/posts/fakes/post_repository.go` (keeps likes in a set for `like_count`/`liked_by_me`).
**Where**: `back-end/src/modules/posts/repository/post.go`
**Depends on**: T2
**Reuses**: Foundation design patterns
**Requirement**: POST-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Interface and fake compile; fake orders by `(created_at, id)` descending and honors the cursor
- [x] Gate passes: `go build ./... && go vet ./... && gofmt -l . (empty) && go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: none
**Gate**: build
**Commit**: `feat(back-end): add post repository contract and fake`

---

### T4: Create feed cursor codec

**What**: `EncodeCursor` / `DecodeCursor` opaque base64url of `created_at|id`; malformed input returns `ErrInvalidCursor`.
**Where**: `back-end/src/modules/posts/service/cursor.go`
**Depends on**: T2
**Reuses**: Foundation design patterns
**Requirement**: POST-04, POST-06

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests: round trip keeps nanosecond-free microsecond precision, non-base64, missing separator, bad time, bad uuid, empty string all behave as designed
- [x] Gate passes: `go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/shared/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add feed cursor codec`

---

### T5: Implement Postgres PostRepository

**What**: `Create`, `GetView`, `Feed` with the keyset query from the design.
**Where**: `back-end/src/modules/posts/repository/postgres/post.go`
**Depends on**: T3, T1
**Reuses**: Foundation design patterns
**Requirement**: POST-01, POST-03, POST-04, POST-05, POST-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests on the real container: 25 posts -> page 1 has 20, page 2 has 5, no duplicates or gaps, newest first
- [x] Two posts with identical `created_at` are ordered by id descending and never repeated across pages
- [x] `like_count` and `liked_by_me` correct for viewer with and without a like (rows inserted directly)
- [x] Empty table returns an empty slice, not nil
- [x] `GetView` of an unknown id returns `post_not_found`
- [x] Gate passes: `go test ./...`
- [x] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): add postgres post repository`

---

### T6: Implement PostService.Create

**What**: Trim, count runes, accept 1..280, create with UUIDv7, return `PostView` with count 0 and `liked_by_me` false.
**Where**: `back-end/src/modules/posts/service/post.go`
**Depends on**: T3
**Reuses**: Foundation design patterns
**Requirement**: POST-01, POST-02

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests: 1 and 280 chars ok; 0, whitespace only and 281 rejected; 280 emoji count as 280; surrounding whitespace trimmed; nothing created on rejection
- [x] Gate passes: `go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/shared/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add post creation service`

---

### T7: Implement PostService.Feed

**What**: Decode cursor, request 21 rows, return 20 and `next_cursor` only when the 21st exists; empty feed returns an empty list.
**Where**: `back-end/src/modules/posts/service/post.go (modify)`
**Depends on**: T4, T6
**Reuses**: Foundation design patterns
**Requirement**: POST-03, POST-04, POST-05, POST-06, POST-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [x] Tests with fake repo: exactly 20 -> `next_cursor` nil; 21 -> cursor of the 20th; invalid cursor -> `invalid_cursor`; empty -> empty list; the cursor passed to the repo equals the decoded one
- [x] Gate passes: `go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/shared/...`
- [x] No existing test deleted, skipped or weakened

**Tests**: unit
**Gate**: quick
**Commit**: `feat(back-end): add feed service with cursor pagination`

---

### T8: Create PostController

**What**: `Create` (201) and `Feed` (200 with `posts` and `next_cursor`); reads the user id from the context.
**Where**: `back-end/src/modules/posts/controller/post.go`
**Depends on**: T7
**Reuses**: Foundation design patterns
**Requirement**: POST-01, POST-02, POST-03, POST-05, POST-06, POST-07

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] httptest through the real router: 201 shape, 422 for missing/empty/281-char text, 400 `bad_request` for invalid JSON, 200 feed shape, 400 `invalid_cursor`, `"posts": []` on an empty feed, 401 without token
- [ ] Gate passes: `go test ./tests/modules/posts/service/... ./tests/modules/posts/controller/... ./tests/shared/...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: quick
**Commit**: `feat(back-end): add post controller`

---

### T9: Wire posts in router and app

**What**: Register `POST /posts` and `GET /feed` in `NewRouter`; construct repository, service and controller in `app.Run`.
**Where**: `back-end/src/app/router.go (modify)`
**Depends on**: T5, T8
**Reuses**: Foundation design patterns
**Requirement**: POST-01, POST-03

**Tools**:

- MCP: NONE
- Skill: NONE

**Done when**:

- [ ] App test over real HTTP: register, login, create 25 posts, read both pages via `next_cursor`, check order and no duplicates
- [ ] Gate passes: `go test ./...`
- [ ] No existing test deleted, skipped or weakened

**Tests**: integration
**Gate**: full
**Commit**: `feat(back-end): wire posts into the application`

---

## Phase Execution Map

```
Phase 1 > Phase 2 > Phase 3 > Phase 4

Phase 1:  T1, T2, T3
Phase 2:  T4, T5
Phase 3:  T6, T7
Phase 4:  T8, T9
```

Execution is strictly sequential within and across phases.

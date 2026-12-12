# Likes Design

**Spec**: `.specs/features/likes/spec.md`
**Foundation**: `.specs/features/foundation/design.md`
**Posts design**: `likes` table already exists (created in `posts`); `likes` is its own module and does not import `posts` (AD-007)
**Status**: Draft

---

## Architecture Overview

```mermaid
graph TD
    R[PUT/DELETE /posts/id/like] --> LC[LikeController]
    LC --> LS[LikeService]
    LS --> LR[LikeRepository]
```

## Components

### LikeService (`src/modules/likes/service/like.go`)

- `Like(ctx, userID, postID) (model.LikeState, error)`: `LikeRepository.Add`, then `LikeRepository.State` for the response (`LIKE-01`, `LIKE-02`).
- `Unlike(ctx, userID, postID) (model.LikeState, error)`: `State` first (404 if the post is missing), `Remove` (no error when absent), then `State` again (`LIKE-03`).
- A non-existent post returns `ErrPostNotFound` from both (`LIKE-04`).

### LikeRepository (`src/modules/likes/repository/like.go`)

- `Add(ctx, userID, postID) error`: `INSERT ... ON CONFLICT (user_id, post_id) DO NOTHING`; FK violation `23503` on `post_id` -> `ErrPostNotFound`. The primary key is the uniqueness guarantee and also makes concurrent likes safe (`LIKE-05`, `LIKE-06`).
- `Remove(ctx, userID, postID) error`: `DELETE ... WHERE user_id=$1 AND post_id=$2`; does not check the post; the service calls `State` first for that.
- `State(ctx, userID, postID) (model.LikeState, error)`: `like_count` and `liked_by_me` for the post, reading `posts` and `likes` in SQL; `ErrPostNotFound` when the post does not exist.

### LikeController (`src/modules/likes/controller/like.go`)

- `PUT /posts/{id}/like` and `DELETE /posts/{id}/like`: parse `{id}` with `uuid.Parse`; invalid UUID -> `ErrPostNotFound` (404). Response 200 `{like_count, liked_by_me}` taken from the `LikeState`.

## Data Models

No new tables. Reuses the `likes` table. New type `model.LikeState{LikeCount int; LikedByMe bool}` in `src/modules/likes/model/`.

## Error Handling Strategy

| Scenario | Handling | Client sees |
| -------- | -------- | ----------- |
| Unknown or malformed post id | `NotFound` | 404 `post_not_found` |
| Repeated PUT/DELETE | no-op | 200 with current counts |

## Risks & Concerns

| Concern | Location | Impact | Mitigation |
| ------- | -------- | ------ | ---------- |
| Count read after write is not atomic with the write | `LikeService` | Count may include a concurrent like | Acceptable: response shows the current count, which is what `LIKE-05` requires at the end state |
| Concurrent insert race | `LikeRepository.Add` | Duplicate or error | `ON CONFLICT DO NOTHING` + PK; covered by a concurrency test with the real database |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Idempotency | `ON CONFLICT DO NOTHING` | One round trip, race-free |

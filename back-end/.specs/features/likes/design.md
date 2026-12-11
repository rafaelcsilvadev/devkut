# Likes Design

**Spec**: `.specs/features/likes/spec.md`
**Foundation**: `.specs/features/foundation/design.md`
**Posts design**: `likes` table already exists (created in `posts`)
**Status**: Draft

---

## Architecture Overview

```mermaid
graph TD
    R[PUT/DELETE /posts/id/like] --> LC[LikeController]
    LC --> LS[LikeService]
    LS --> LR[LikeRepository]
    LS --> PR[PostRepository.GetView]
```

## Components

### LikeService (`internal/service/like.go`)

- `Like(ctx, userID, postID) (model.PostView, error)`: `LikeRepository.Add`, then `PostRepository.GetView` for the response (`LIKE-01`, `LIKE-02`).
- `Unlike(ctx, userID, postID) (model.PostView, error)`: `Remove` (no error when absent), then `GetView` (`LIKE-03`).
- A non-existent post returns `ErrPostNotFound` from both (`LIKE-04`).

### LikeRepository (`internal/repository/like.go`)

- `Add(ctx, userID, postID) error`: `INSERT ... ON CONFLICT (user_id, post_id) DO NOTHING`; FK violation `23503` on `post_id` -> `ErrPostNotFound`. The primary key is the uniqueness guarantee and also makes concurrent likes safe (`LIKE-05`, `LIKE-06`).
- `Remove(ctx, userID, postID) error`: `DELETE ... WHERE user_id=$1 AND post_id=$2`; returns `ErrPostNotFound` if the post does not exist (checked through `GetView` in the service, not here).

### LikeController (`internal/controller/like.go`)

- `PUT /posts/{id}/like` and `DELETE /posts/{id}/like`: parse `{id}` with `uuid.Parse`; invalid UUID -> `ErrPostNotFound` (404). Response 200 `{like_count, liked_by_me}` taken from the `PostView`.

## Data Models

No new tables. Reuses `likes` and `model.PostView`.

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

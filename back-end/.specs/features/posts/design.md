# Posts and Feed Design

**Spec**: `.specs/features/posts/spec.md`
**Foundation**: `.specs/features/foundation/design.md`
**Status**: Draft

---

## Architecture Overview

```mermaid
graph TD
    R[POST /posts, GET /feed] --> PC[PostController]
    PC --> PS[PostService]
    PS --> PR[PostRepository]
    PS --> CU[cursor encode/decode]
    PR --> DB[(posts + likes + users)]
```

## Components

### PostService (`src/modules/posts/service/post.go`)

- `Create(ctx, authorID, text) (model.PostView, error)`: trim, count `utf8.RuneCountInString`, 1..280 else `Validation(msg)` (`POST-01`, `POST-02`).
- `Feed(ctx, viewerID, cursor string) (model.FeedPage, error)`: decodes the cursor (malformed -> `ErrInvalidCursor`), asks the repository for `limit=20+1` rows, trims to 20 and builds `next_cursor` from the last returned post, or nil when there is no extra row (`POST-03..07`).

### Cursor (`src/modules/posts/service/cursor.go`)

- Opaque string: base64url of `<created_at RFC3339Nano UTC>|<post uuid>`. `EncodeCursor(model.FeedCursor) string`, `DecodeCursor(string) (model.FeedCursor, error)`.

### PostRepository (`src/modules/posts/repository/post.go`)

- `Create(ctx, model.Post) error`
- `GetView(ctx, postID, viewerID uuid.UUID) (model.PostView, error)` returns `NotFound` `post_not_found`
- `Feed(ctx, viewerID uuid.UUID, after *model.FeedCursor, limit int) ([]model.PostView, error)`

Postgres feed query (keyset, stable under inserts):

```sql
SELECT p.id, p.text, p.created_at, u.id, u.username,
       (SELECT count(*) FROM likes l WHERE l.post_id = p.id) AS like_count,
       EXISTS (SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = $1) AS liked_by_me
FROM posts p JOIN users u ON u.id = p.author_id
WHERE ($2::timestamptz IS NULL OR (p.created_at, p.id) < ($2, $3))
ORDER BY p.created_at DESC, p.id DESC
LIMIT $4;
```

### PostController (`src/modules/posts/controller/post.go`)

- `Create`: body `{"text": "..."}` -> 201 `PostView`. `Feed`: query `cursor` -> 200 `{"posts":[...],"next_cursor":"..."|null}`; empty feed returns `"posts": []`, never null.

## Data Models

```sql
CREATE TABLE posts (
  id         uuid PRIMARY KEY,
  author_id  uuid        NOT NULL REFERENCES users(id),
  text       text        NOT NULL CHECK (char_length(text) BETWEEN 1 AND 280),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX posts_feed_idx ON posts (created_at DESC, id DESC);

CREATE TABLE likes (
  user_id    uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  post_id    uuid        NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, post_id)
);
CREATE INDEX likes_post_idx ON likes (post_id);
```

`likes` is created here because `like_count` and `liked_by_me` are part of the post payload (`POST-01`, `POST-03`). The `likes` feature adds only the write path.

```go
type PostView struct { ID uuid.UUID; Text string; Author Author; CreatedAt time.Time; LikeCount int; LikedByMe bool }
type FeedCursor struct { CreatedAt time.Time; ID uuid.UUID }
type FeedPage struct { Posts []PostView; NextCursor *string }
```

## Error Handling Strategy

| Scenario | Handling | Client sees |
| -------- | -------- | ----------- |
| text missing/empty/>280 | `Validation(msg)` | 422 `validation_failed` |
| bad cursor | `BadRequest` code `invalid_cursor` | 400 `invalid_cursor` |
| Invalid JSON | `DecodeJSON` | 400 `bad_request` |

## Risks & Concerns

| Concern | Location | Impact | Mitigation |
| ------- | -------- | ------ | ---------- |
| Correlated subqueries per row | feed query | Slower on large tables | 21 rows per page and `likes_post_idx`; fine at portfolio scale |
| `created_at` precision: Go ns vs Postgres us | cursor | Skipped or repeated rows | Cursor is built from the value read back from Postgres, never from a Go `time.Now()` |
| DB `char_length` counts code points | `posts.text` CHECK | Matches service rule | Service remains the primary validator; CHECK is a safety net |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Pagination | keyset on `(created_at, id)` | No duplicates or gaps under inserts (`POST-04`) |
| Fetch size | limit+1 | Detects "has next" without a count query |

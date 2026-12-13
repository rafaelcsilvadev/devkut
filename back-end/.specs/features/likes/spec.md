# Likes Specification

Lives in `back-end/`.

## Problem Statement

Logged-in users like and unlike posts written by anyone, including themselves.

## Goals

- [ ] Every acceptance criterion below passes through the HTTP API.

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Like notifications, like lists per post | Not requested |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Like semantics | Toggle through PUT/DELETE, one like per user per post, idempotent | Safe retries | y |
| Liking own post | Allowed | No product reason to forbid it | y |
| Error body | JSON `{"error": {"code": "<snake_case>", "message": "<text>"}}` | One predictable shape | y |

**Open questions:** none - all resolved or logged above.

---

## User Stories

### P1: Like and unlike posts ⭐ MVP

**User Story**: As a logged-in user, I want to like posts so that I can show appreciation.

**Why P1**: Required interaction in the brief.

**Acceptance Criteria**:

1. WHEN an authenticated user sends PUT /posts/{id}/like for an existing post THEN the system SHALL record one like for that user and respond 200 with the post's current `like_count` and `liked_by_me` true.
2. WHEN the same user sends PUT /posts/{id}/like again THEN the system SHALL leave `like_count` unchanged and respond 200 (idempotent).
3. WHEN an authenticated user sends DELETE /posts/{id}/like THEN the system SHALL remove that user's like and respond 200 with the updated `like_count` and `liked_by_me` false, also when no like existed.
4. IF the post does not exist THEN the system SHALL respond 404 with error code `post_not_found` for both PUT and DELETE.
5. WHILE two users like the same post concurrently the system SHALL end with `like_count` equal to the number of distinct users that liked it.
6. The system SHALL enforce one like per user per post with a database uniqueness constraint.

**Independent Test**: Two users like one post, `like_count` is 2; one unlikes, it is 1; repeated PUT keeps it at 1.

---

## Edge Cases

- IF `{id}` is not a valid UUID THEN the system SHALL respond 404 with error code `post_not_found`.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| LIKE-01 | P1: Like and unlike posts ⭐ MVP | Phases 1-3 (T1, T2, T3, T5, T6) | Verified |
| LIKE-02 | P1: Like and unlike posts ⭐ MVP | Phases 1-3 (T2, T3, T5) | Verified |
| LIKE-03 | P1: Like and unlike posts ⭐ MVP | Phases 1-3 (T1, T2, T4, T5, T6) | Verified |
| LIKE-04 | P1: Like and unlike posts ⭐ MVP | Phases 1-3 (T2, T3, T4, T5) | Verified |
| LIKE-05 | P1: Like and unlike posts ⭐ MVP | Phase 1 (T2) | Verified |
| LIKE-06 | P1: Like and unlike posts ⭐ MVP | Phase 1 (T2) | Verified |

**Coverage:** 6 total, 6 mapped to tasks, 0 unmapped; 6 verified

---

## Success Criteria

- [ ] All 6 requirements verified by tests.

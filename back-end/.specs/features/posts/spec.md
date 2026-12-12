# Posts and Feed Specification

Lives in `back-end/`.

## Problem Statement

Logged-in users write short texts and read a global feed of everyone's texts.

## Goals

- [ ] Every acceptance criterion below passes through the HTTP API.

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Edit or delete posts | Keeps the MVP small |
| Comments, follows, profiles, avatars | Not requested |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Post length | 1 to 280 characters after trimming whitespace | Short-post social feel, easy to test boundaries | y |
| Feed scope and order | Global, newest first, ties broken by id descending | No follow graph exists | y |
| Feed pagination | Cursor based, 20 posts per page, opaque `next_cursor` | Stable under inserts, unlike offset | y |
| Error body | JSON `{"error": {"code": "<snake_case>", "message": "<text>"}}` | One predictable shape | y |

**Open questions:** none - all resolved or logged above.

---

## User Stories

### P1: Publish and read posts ⭐ MVP

**User Story**: As a logged-in user, I want to write a short text and see texts from everyone so that I can share and read.

**Why P1**: Core value of the product.

**Acceptance Criteria**:

1. WHEN an authenticated user sends POST /posts with `text` of 1 to 280 characters after trimming THEN the system SHALL create the post and respond 201 with `id`, `text`, `author` (`id`, `username`), `created_at`, `like_count` 0 and `liked_by_me` false.
2. IF `text` is missing, empty or whitespace only, or longer than 280 characters THEN the system SHALL respond 422 with error code `validation_failed` and create nothing.
3. WHEN an authenticated user sends GET /feed THEN the system SHALL respond 200 with up to 20 posts from all users, newest first, each with `like_count` and `liked_by_me` for the caller.
4. WHEN more posts exist than the page size THEN the system SHALL return `next_cursor` and GET /feed?cursor=<value> SHALL return the following posts without repeating or skipping any.
5. WHEN there are no more posts THEN the system SHALL return `next_cursor` as null.
6. IF the cursor is malformed THEN the system SHALL respond 400 with error code `invalid_cursor`.
7. WHEN there are no posts at all THEN the system SHALL respond 200 with an empty `posts` list.

**Independent Test**: Create 25 posts, read page 1 (20) and page 2 (5) with the cursor, check order and no duplicates.

---

## Edge Cases

- WHEN the text contains emoji or multibyte characters THEN the system SHALL count characters as Unicode code points, not bytes.
- IF the JSON body is not valid JSON THEN the system SHALL respond 400 with error code `bad_request`.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| POST-01 | P1: Publish and read posts ⭐ MVP | Phases 1, 3, 4 (T1, T2, T5, T6, T8, T9) | Verified |
| POST-02 | P1: Publish and read posts ⭐ MVP | Phases 3, 4 (T6, T8) | Verified |
| POST-03 | P1: Publish and read posts ⭐ MVP | Phases 1-4 (T2, T3, T5, T7, T8, T9) | Verified |
| POST-04 | P1: Publish and read posts ⭐ MVP | Phases 2, 3 (T4, T5, T7, T9) | Verified |
| POST-05 | P1: Publish and read posts ⭐ MVP | Phases 2-4 (T5, T7, T8) | Verified |
| POST-06 | P1: Publish and read posts ⭐ MVP | Phases 2-4 (T4, T7, T8) | Verified |
| POST-07 | P1: Publish and read posts ⭐ MVP | Phases 2-4 (T5, T7, T8) | Verified |

**Coverage:** 7 total, 7 mapped to tasks, 0 unmapped; 7 verified

---

## Success Criteria

- [ ] All 7 requirements verified by tests.

# Web Feed Validation

**Date**: 2026-12-16
**Spec**: `.specs/features/web-feed/spec.md`
**Diff range**: `main..HEAD` (branch `feat/web-feed`, 16 commits)
**Verifier**: fresh session after `/clear` (author ≠ verifier)

**Result**: PASS

## Task Completion

T1-T14 all ✅ in `tasks.md`.

## Spec-Anchored Acceptance Criteria

| Criterion | Evidence (`file:line`) | Result |
|-----------|------------------------|--------|
| FEED-01 full page, Bearer, order | `tests/modules/feed/handler_test.go:99` TestHandler_FirstPageAnswersTheFullPage; `tests/app/feed_wiring_test.go:147` | ✅ |
| FEED-02 article structure | `tests/modules/feed/post_view_test.go:31` TestPost_StructureMatchesTheMock | ✅ |
| FEED-03 escape, line breaks | `post_view_test.go:152`, `post_view_test.go:174` | ✅ |
| FEED-04 `<time datetime>` + relative text | `post_view_test.go:86`; `reltime_test.go:19-108` | ✅ |
| FEED-05 read-only like count | `post_view_test.go:117`, `post_view_test.go:135` | ✅ |
| FEED-06 `Cache-Control: no-store` | `handler_test.go:109` `cc != "no-store"`; `tests/app/feed_wiring_test.go:157` | ✅ |
| FEED-07 logout in topbar | `tests/modules/feed/page_view_test.go:35` | ✅ |
| FEED-08 empty state, no control | `handler_test.go:195`; `page_view_test.go:133` | ✅ |
| FEED-09 link + htmx attrs, URL-encoded | `more_view_test.go:17`; `viewmodel_test.go:110` | ✅ |
| FEED-10 no control on last page | `fragment_view_test.go:118`; `handler_test.go:284` | ✅ |
| FEED-11 cursor passed unchanged | `model_test.go:64`; `handler_test.go:132` | ✅ |
| FEED-12 fragment on HX-Request | `handler_test.go:247`; `fragment_view_test.go:32` | ✅ |
| FEED-13 full page without HX | `handler_test.go:163` | ✅ |
| FEED-14 swap replaces control | `more_view_test.go:61` | ✅ |
| FEED-15 control disabled in flight | `more_view_test.go:17` (htmx attrs) | ⚠️ Spec-precision gap: the test checks the attribute, no browser run |
| FEED-16 first new article focus | `fragment_view_test.go:69`; `page_view_test.go:120` | ✅ |
| FEED-17 web never builds cursor | `viewmodel_test.go:131`; `model_test.go:115` | ✅ |
| FEED-18 401 → session.Unauthorized | `handler_test.go:348` | ✅ |
| FEED-19 invalid_cursor → `/` | `handler_test.go:365`, `handler_test.go:386` | ✅ |
| FEED-20 503 page | `handler_test.go:444`; `tests/app/feed_wiring_test.go:110` | ✅ |
| FEED-21 retry alert, 200 | `handler_test.go:467`; `more_view_test.go:89` | ✅ |
| FEED-22 DefaultTimeout + client IP | `tests/app/feed_wiring_test.go:88`; `handler_test.go:179` | ✅ |
| FEED-23 Protect wraps route | `tests/app/feed_wiring_test.go:125` | ✅ |
| FEED-24 aria-label Feed, tab order | `page_view_test.go:67`, `page_view_test.go:183` | ✅ |
| FEED-25 aria-hidden avatar and icon | `post_view_test.go:51`, `post_view_test.go:63` | ✅ |
| FEED-26 title | `page_view_test.go:57` | ✅ |
| FEED-27 texts from catalog | `page_view_test.go:238`; `more_view_test.go:47` | ✅ |
| FEED-28 htmx from `/static/`, no inline | `tests/assets/assets_test.go:66`; `tests/app/feed_wiring_test.go:246` | ✅ |

**Status**: 27/28 ✅, 1 spec-precision gap (FEED-15, behavior only provable in a browser).

## Discrimination Sensor

Scratch: temporary git worktree, removed after the run. `git status --porcelain` matched the baseline.

| # | File | Mutation | Killed? |
|---|------|----------|---------|
| 1 | `src/modules/feed/handler.go` isLoadMore | dropped the `HX-Request == "true"` check | ✅ `TestHandler_OnlyExactTrueHXRequestAnswersTheFragment` |
| 2 | `src/modules/feed/handler.go` fail | invalid_cursor redirects to `/login` | ✅ `TestHandler_InvalidCursorGoesBackToTheFirstPage` |
| 3 | `src/modules/feed/handler.go` fail | 503 changed to 502 | ✅ `TestHandler_FailuresAnswerThe503PageForPlainRequests` |
| 4 | `src/modules/feed/handler.go` fail | 401 check changed to 403 | ✅ `TestHandler_API401EndsTheSession` |

**Depth**: lightweight. **Result**: 4/4 killed.

## Gate Check

- **Command**: `make check` (templ generate, gofmt, go vet, go build, go test ./..., `ui/` untouched)
- Tests: exit 0, 261 passed, 0 failed, 0 skipped
- `ui/` unchanged (`git diff --quiet HEAD -- ui`).

## Code Quality

Only feed, layout, i18n and app wiring touched. Tests live under `tests/`. Every test maps to a FEED-NN or an edge case. Guidelines: none documented, strong defaults applied. ✅

## Summary

**Overall**: ✅ Ready. **Gate**: 261 passed. **Sensor**: 4/4 killed. **Gap**: FEED-15 needs a manual browser check.

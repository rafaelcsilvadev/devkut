# web-posts Validation

**Date**: 2026-12-16
**Spec**: `front-end/.specs/features/web-posts/spec.md`
**Diff range**: `main..HEAD` on `feat/web-posts` (HEAD `881d73e`; first pass at `70eb014`, fixes in `0eb059d` and `881d73e`)
**Verifier**: independent sub-agent (author != verifier)
**Verdict**: PASS (re-verification 2 of 3; iteration 1 was FAIL on POST-04)

---

## Gate

`go tool templ generate && go test ./...` from `front-end/`: 540 passed, 0 failed, 28 packages. `git status --porcelain` clean before and after.

## Task Completion

T1 to T12 have commits on the branch. Bookkeeping gap: the spec Requirement Traceability table still shows POST-01, POST-04, POST-06, POST-20 as Pending, POST-07 as In progress, and "0 mapped to tasks" (stale).

## Spec-Anchored Acceptance Criteria

| AC | Spec-defined outcome | `file:line` + assertion | Result |
| -- | -------------------- | ----------------------- | ------ |
| POST-01 | GET / renders composer form id=composer, labelled textarea name=text, counter, button, catalog text | `tests/app/posts_wiring_test.go:125` `Contains id="composer", hx-post, name="text"`; `tests/modules/feed/composer_view_test.go:82-121` label/placeholder/counter; `page_view_test.go:183` composer before feed | PASS |
| POST-02 | API call with `{"text":<trimmed>}` and Bearer | `tests/modules/feed/handler_create_test.go:66,69` body `{"text":"hello world"}` from `"  hello world \n"`, `Bearer tok-9`; `tests/app/posts_wiring_test.go:109` | PASS |
| POST-03 | 200, first element `<article>`, author, `agora`, text, likes 0 | `handler_create_test.go:49,56` (200, prefix `<article`); `created_view_test.go:271-299` (author `rafa`, time `agora`, like `0`) | PASS |
| POST-04 | Fragment also carries OOB composer reset (counter 280) and `#feed-empty` delete | `tests/modules/feed/handler_create_test.go:87-98` (composer `hx-swap-oob=outerHTML`, counter `280`, `#feed-empty` `hx-swap-oob=delete` on the real handler answer); view level `created_view_test.go:301-342` | PASS |
| POST-05 | 303 to `/` without HX-Request (and non-`true` values) | `handler_create_test.go:77,80`; `:85-97`; `posts_wiring_test.go:100` | PASS |
| POST-06 | form carries hx-post, hx-target `#feed`, hx-swap afterbegin, hx-disabled-elt, method/action | `composer_view_test.go:48-72` exact map + disabled-elt `#`+button id | PASS |
| POST-07 | every POST /posts answer has `Cache-Control: no-store` | `handler_create_test.go:99-112` success fragment and 303 only. Error answers (422, 200 retarget, 413, 503, 401) not asserted; production sets it twice (handler and `httpx.Render`), so M2 and M5 are equivalent mutants | PASS: success `handler_create_test.go:99-112`; error answers `handler_create_test.go:159` (422, 200 retarget, 413) `Cache-Control == no-store`. 401/503 paths not asserted directly (covered by shared `httpx.Render`) |
| POST-08 | empty text: no API call, `post.error.empty` | `handler_create_invalid_test.go:45-59` (0 POST calls), `:64` error text `Escreva algo antes de publicar.` | PASS |
| POST-09 | >280 runes: no API call, `post.error.too_long` | `handler_create_invalid_test.go:49,65` | PASS |
| POST-10 | exactly 280 code points accepted | `handler_create_invalid_test.go:166-182` 280 emoji, body sent equals text; `validate_test.go:27,47` | PASS |
| POST-11 | htmx invalid: 200, composer fragment, HX-Retarget `#composer`, HX-Reswap `outerHTML`, text kept | `handler_create_invalid_test.go:71-89` | PASS |
| POST-12 | plain invalid: 422, full feed page, error and typed text | `handler_create_invalid_test.go:101-108`, `:121-125`, 503 when feed fails `:132` | PASS |
| POST-13 | non-form body or no `text`: empty error | `handler_create_invalid_test.go:140-164` | PASS |
| POST-14 | `data-error-for="text"`, `aria-describedby` link, typed text escaped | `composer_view_test.go:123-157,178-197`; `handler_create_invalid_test.go:84,90` | PASS |
| POST-15 | 401: cookie cleared, 303 `/login`; htmx 200 `HX-Redirect: /login` | `handler_create_failure_test.go:43-46,50-53` | PASS |
| POST-16 | htmx failure: 200, composer, alert, typed text, retarget/reswap headers (422, 5xx, 429, 400, network, timeout) | `handler_create_failure_test.go:63-84` | PASS |
| POST-17 | plain failure: 503 page | `handler_create_failure_test.go:93-104` | PASS |
| POST-18 | API 422 message not shown | `handler_create_failure_test.go:117` | PASS |
| POST-19 | body >64 KiB: 413 page, no API call; exactly 64 KiB accepted | `handler_create_test.go:122,125,128`; `:141-146` | PASS |
| POST-20 | no or empty cookie: 303 `/login`, no API call | `tests/app/posts_wiring_test.go:78,81` | PASS |

**Status**: 20 of 20 ACs PASS.

---

## Discrimination Sensor (re-run)

Scratch: temporary git worktree at HEAD `881d73e`, removed after the run. Real tree `git status --porcelain` showed only the untracked `validation.md` before and after.

| Mutation | Description | Killed? |
| -------- | ----------- | ------- |
| M1 | `handler_create.go:38` answer `PostCard` instead of `CreatedFragment` | Killed (`TestHandler_CreateWithHTMXResetsTheComposerAndDeletesTheEmptyMessage`) |
| M12 | `created.templ` remove OOB composer | Killed |
| M13 | `created.templ` remove `#feed-empty` delete | Killed |
| M3 | `validate.go:14` `>` to `>=` | Killed |
| M4 | remove `HX-Retarget` on failure | Killed |
| M6 | ignore API 401 | Killed |
| M7b | send untrimmed text | Killed |
| M8 | body cap 64 to 128 KiB | Killed |
| M9 | drop `sessions.Protect` | Killed |
| M10 | `HX-Reswap` to `innerHTML` | Killed |
| M11 | `303` to `302` | Killed |
| M2, M5 | drop handler-level `Cache-Control` | Equivalent (`httpx.Render` also sets it); not re-run |

**Sensor depth**: expanded. **Result**: 11/11 non-equivalent killed - PASS.

## Remaining notes

- 401 and 503 answers have no direct `no-store` assertion (low risk, inherited from `httpx.Render`).
- Earlier FAIL (iteration 1): M1 survived, POST-04 had no handler-level test. Fixed in `0eb059d`.

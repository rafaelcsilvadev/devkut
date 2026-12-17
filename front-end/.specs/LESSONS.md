# LESSONS - auto-maintained by scripts/lessons.py

> Machine-owned. Do NOT hand-edit. Changes are overwritten on the next `lessons.py` write.
> Canonical state lives in `.specs/lessons.json`. Edit lessons only via the script.
> promote_threshold=2 distinct features · window_days=45 · quarantine_threshold=2

## Confirmed (load these at Specify/Design)

Corroborated across multiple features. Safe to apply as guidance.

### L-006 - Write keyboard and visual-order criteria as outcomes a test can check, matching native browser behavior
- signal: `spec_precision_gap` · recurrence: 2 feature(s) · scope: `a11y` · harmful: 0
- features: web-foundation, web-auth
- evidence: FND-17, FND-15 (a11y) (+1 more)
- last seen: 2026-12-16T00:05:51Z

### L-012 - For an exact-match rule, include negative cases that share a prefix or suffix with the accepted value
- signal: `surviving_mutant` · recurrence: 2 feature(s) · scope: `handlers` · harmful: 0
- features: web-auth, web-wrap-up
- evidence: mutant M30 src/modules/auth/handler_login.go:17 (AUTH-15) (handlers) (+1 more)
- last seen: 2026-12-17T21:38:04Z

## Candidates (under observation - do NOT load as guidance yet)

Seen once or not yet corroborated. Tracked, not trusted.

### L-001 - When an additive stylesheet must guarantee a focus ring, test every focus rule in all loaded sheets, including higher-specificity :focus rules that set outline none
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `css-a11y` · harmful: 0
- features: web-foundation
- evidence: FND-16 ui/css/styles.css:105, mutant M17 (css-a11y)
- last seen: 2026-12-15T22:14:01Z

### L-002 - Assert the rendered error page body and layout on every error path, not only the status code and the absence of leaked text
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `routes` · harmful: 0
- features: web-foundation
- evidence: FND-08 mutant M5 src/app/router.go:42 (routes)
- last seen: 2026-12-15T22:14:01Z

### L-003 - When a spec lists several triggers for one behavior, test each trigger, not just one
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `cmd-e2e` · harmful: 0
- features: web-foundation
- evidence: FND-04 mutant M9 src/cmd/web/main.go:26 (cmd-e2e)
- last seen: 2026-12-15T22:14:01Z

### L-004 - Test the exact boundary value of every threshold the spec states, such as status 400 for a status >= 400 rule
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `apiclient` · harmful: 0
- features: web-foundation
- evidence: FND-21 mutant M12 src/shared/apiclient/client.go:62 (apiclient)
- last seen: 2026-12-15T22:14:01Z

### L-005 - Pin every numeric budget the spec states in a production constant and assert it, instead of leaving the value to a caller parameter
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `apiclient` · harmful: 0
- features: web-foundation
- evidence: FND-23 src/shared/apiclient/client.go:21 (apiclient)
- last seen: 2026-12-15T22:14:01Z

### L-007 - Test partial versions of a required response shape, such as an error object without its code, not only wholly different bodies
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `apiclient` · harmful: 0
- features: web-foundation
- evidence: FND-22 mutant N10 src/shared/apiclient/errors.go:43 (apiclient)
- last seen: 2026-12-15T22:27:30Z

### L-008 - A spec-stated budget is pinned only when the production code path that enforces it uses the value, not by an unused constant
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `apiclient` · harmful: 0
- features: web-foundation
- evidence: FND-23 src/shared/apiclient/client.go:21 DefaultTimeout unused in production (apiclient)
- last seen: 2026-12-15T22:27:30Z

### L-009 - Write a test for every edge case the spec lists, including malformed input types such as a non-form Content-Type
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `handlers` · harmful: 0
- features: web-auth
- evidence: mutant M29 src/modules/auth/handler.go:44 (non-form Content-Type edge case) (handlers)
- last seen: 2026-12-16T00:05:51Z

### L-010 - When a spec fixes behavior for one query-parameter value, state and test the outcome for every other value
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `handlers` · harmful: 0
- features: web-auth
- evidence: AUTH-15 mutant M13 src/modules/auth/handler_login.go:17 (handlers)
- last seen: 2026-12-16T00:05:51Z

### L-011 - State and test the exact value sent downstream for padded input: which fields are trimmed and which pass through unchanged
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `handlers` · harmful: 0
- features: web-auth
- evidence: AUTH-02, AUTH-10; mutants M32-M35 src/modules/auth/handler.go:76,78 handler_login.go:26 viewmodel.go:55 (handlers)
- last seen: 2026-12-16T00:16:47Z

### L-013 - Assert the full handler answer, not only the view: out-of-band swaps and companion elements need a test on the real route response.
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `feed` · harmful: 0
- features: web-posts
- evidence: M1 handler_create.go:38 (feed)
- last seen: 2026-12-16T20:58:31Z

### L-014 - Assert the property a config requirement names, such as the effective runtime user, not only one setting that usually implies it
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: M6 front-end/tests/ops/dockerfile_test.go:34 (OPS-02) (ops)
- last seen: 2026-12-17T21:12:47Z

### L-015 - Scope text assertions to the section or block the requirement names, since the same value can appear elsewhere in the file
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: M18 front-end/tests/ops/readme_test.go:10 (OPS-10) (ops)
- last seen: 2026-12-17T21:12:47Z

### L-016 - In a multi-stage Dockerfile, assert runtime properties on the last FROM stage, since earlier stages do not ship
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md N6 (front-end/tests/ops/dockerfile_test.go:34) (ops)
- last seen: 2026-12-17T21:26:54Z

### L-017 - Skip comment lines when a text test checks that a config instruction or value is present or ordered
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md mutants G4, G5, C3, R8 (ops)
- last seen: 2026-12-17T21:46:46Z

### L-018 - Match a build step by its parsed command in the stage that ships, not by text found anywhere in a RUN line
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md iteration 6: H1-H5 (tests/ops/dockerfile_test.go:27,:47) (ops)
- last seen: 2026-12-17T22:01:47Z

### L-019 - Tie each config value to its parent key and indent level, so a renamed key, a block scalar or a trailing top-level key does not match
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md iteration 6: C12, H7-H10 (tests/ops/compose_test.go:11) (ops)
- last seen: 2026-12-17T22:01:47Z

### L-020 - For ignore files, also assert that no later negation pattern re-includes a listed path
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md iteration 6: H13, H14 (tests/ops/dockerfile_test.go:193) (ops)
- last seen: 2026-12-17T22:01:47Z

### L-021 - Strip multi-line comments, not only single-line ones, before checking that documentation shows a value
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md iteration 6: H15-H17, H21 (tests/ops/readme_test.go) (ops)
- last seen: 2026-12-17T22:01:47Z

### L-022 - Assert a required warning by its exact qualifying clause, not by keywords that an inverted sentence also contains
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md iteration 6: OPS-09 H18, H19 (tests/ops/readme_test.go:46,:54) (ops)
- last seen: 2026-12-17T22:01:47Z

### L-023 - Anchor a documented command at the start of its labeled line instead of accepting it anywhere in the line
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: validation.md iteration 6: H20 (tests/ops/readme_test.go:36) (ops)
- last seen: 2026-12-17T22:01:47Z

### L-024 - Assert that the output path of a build step equals the path a later instruction copies or runs, not only that each instruction exists
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: J2 front-end/Dockerfile:7 (OPS-01) (ops)
- last seen: 2026-12-17T22:23:30Z

### L-025 - When a spec names a command and its working directory, assert both, not only the command text
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `ops` · harmful: 0
- features: web-wrap-up
- evidence: L1 README.md:18 (OPS-11) (ops)
- last seen: 2026-12-17T22:23:30Z

## Quarantined (failed when applied - ignore)

A confirmed lesson that recurred alongside failure. Kept for the maintainer to review.

_none_

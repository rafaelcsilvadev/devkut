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

### L-012 - For an exact-match rule, include negative cases that share a prefix or suffix with the accepted value
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `handlers` · harmful: 0
- features: web-auth
- evidence: mutant M30 src/modules/auth/handler_login.go:17 (AUTH-15) (handlers)
- last seen: 2026-12-16T00:16:47Z

### L-013 - Assert the full handler answer, not only the view: out-of-band swaps and companion elements need a test on the real route response.
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `feed` · harmful: 0
- features: web-posts
- evidence: M1 handler_create.go:38 (feed)
- last seen: 2026-12-16T20:58:31Z

## Quarantined (failed when applied - ignore)

A confirmed lesson that recurred alongside failure. Kept for the maintainer to review.

_none_

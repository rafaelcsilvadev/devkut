# LESSONS - auto-maintained by scripts/lessons.py

> Machine-owned. Do NOT hand-edit. Changes are overwritten on the next `lessons.py` write.
> Canonical state lives in `.specs/lessons.json`. Edit lessons only via the script.
> promote_threshold=2 distinct features · window_days=45 · quarantine_threshold=2

## Confirmed (load these at Specify/Design)

Corroborated across multiple features. Safe to apply as guidance.

_none_

## Candidates (under observation - do NOT load as guidance yet)

Seen once or not yet corroborated. Tracked, not trusted.

### L-001 - When a test double replaces a security component in unit tests, add an integration test that asserts the real component is wired in the composed app
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `app-wiring` · harmful: 0
- features: auth
- evidence: validation.md M10 (src/app/app.go:43) (app-wiring)
- last seen: 2026-12-12T00:49:43Z

### L-002 - Test a length limit with accepted and rejected inputs on both sides of the exact boundary, not far above it
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `validation` · harmful: 0
- features: input-hardening
- evidence: validation.md mutant M6 cursor.go maxCursorLength 256->258 (validation)
- last seen: 2026-12-14T20:58:38Z

### L-003 - When a server setting is tested on a constructor, also assert through the composed app that the setting is applied
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `app-wiring` · harmful: 0
- features: http-hardening
- evidence: validation.md M7 (src/app/app.go:90) (app-wiring)
- last seen: 2026-12-14T22:19:41Z

### L-004 - With a frozen clock, assert the exact computed header value, not just a lower bound
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `routes` · harmful: 0
- features: http-hardening
- evidence: validation.md M13 (src/modules/auth/controller/auth.go:70) (routes)
- last seen: 2026-12-14T22:19:41Z

### L-005 - When the spec defines a computed response value, the test must assert that value exactly
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `routes` · harmful: 0
- features: http-hardening
- evidence: HTTP-03/HTTP-04 Retry-After value (routes)
- last seen: 2026-12-14T22:19:41Z

## Quarantined (failed when applied - ignore)

A confirmed lesson that recurred alongside failure. Kept for the maintainer to review.

_none_

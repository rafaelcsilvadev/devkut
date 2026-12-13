# Operability Specification

Lives in `back-end/`.

## Problem Statement

Reviewers must run and observe the service quickly: health check, migrations on start, structured request logs.

## Goals

- [x] Every acceptance criterion below passes through the HTTP API.

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Metrics, tracing, rate limiting | Time budget |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Startup order | Migrate, then listen | Never serve on an old schema | y |

**Open questions:** none - all resolved or logged above.

---

## User Stories

### P2: Operability

**User Story**: As the maintainer, I want a runnable, observable service so that reviewers can try it fast.

**Why P2**: Helps the portfolio demo; not needed for behavior.

**Acceptance Criteria**:

1. WHEN GET /healthz is called THEN the system SHALL respond 200 with `{"status":"ok"}` without authentication.
2. WHEN the process starts THEN the system SHALL apply pending SQL migrations before serving requests.
3. WHEN a request completes THEN the system SHALL log one structured line with method, path, status and duration.
4. IF the database is unreachable at startup THEN the system SHALL exit with a non-zero code and a log line naming the cause.

**Independent Test**: `docker compose up`, then `curl /healthz`.

---

## Edge Cases

- IF a migration fails THEN the system SHALL exit with a non-zero code and a log line naming the cause.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| OPS-01 | P2: Operability | Phase 1-2 (T2, T4) | Verified |
| OPS-02 | P2: Operability | Phase 2 (T3) | Verified |
| OPS-03 | P2: Operability | Phase 1-2 (T1, T4) | Verified |
| OPS-04 | P2: Operability | Phase 2 (T3) | Verified |

**Coverage:** 4 total, 4 mapped to tasks, 0 unmapped ✅

---

## Success Criteria

- [x] All 4 requirements verified by tests.

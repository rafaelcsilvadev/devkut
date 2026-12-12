# Authentication Specification

Lives in `back-end/`.

## Problem Statement

Users must register and log in to use the network. Every other back-end feature depends on a verified identity carried by a JWT.

## Goals

- [ ] Every acceptance criterion below passes through the HTTP API.

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Refresh tokens, password reset, email verification, OAuth | Time budget of a few hours |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Password rules | Minimum 8 characters, maximum 72 bytes, bcrypt hashed | Simple and standard; bcrypt rejects input over 72 bytes, so the limit is a 422, not a 500 | y |
| Email handling | Lowercased and trimmed before storage and lookup | Avoids duplicate accounts by case | y |
| Display name | Required `username`, 3 to 30 chars, `[a-zA-Z0-9_]`, unique case-insensitively | Needed to show authors | y |
| JWT | HS256, 24h expiry, secret from env `JWT_SECRET` | Simple, no refresh flow | y |
| Error body | JSON `{"error": {"code": "<snake_case>", "message": "<text>"}}` | One predictable shape | y |
| Protected routes | Only POST /auth/register, POST /auth/login and GET /healthz are public; every other route requires a valid token | Simple rule, new routes are safe by default | y |

**Open questions:** none - all resolved or logged above.

---

## User Stories

### P1: Register and log in ⭐ MVP

**User Story**: As a visitor, I want to create an account and log in so that I can use the network.

**Why P1**: Every other action needs an identity.

**Acceptance Criteria**:

1. WHEN a visitor sends POST /auth/register with a valid username, email and password THEN the system SHALL create the user and respond 201 with `id`, `username` and `email` and no password data.
2. IF the email or the username is already registered THEN the system SHALL respond 409 with error code `already_exists`.
3. IF the username, email or password is missing, empty or violates the assumed rules THEN the system SHALL respond 422 with error code `validation_failed`.
4. WHEN a user sends POST /auth/login with correct email and password THEN the system SHALL respond 200 with a JWT `token` valid for 24 hours.
5. IF the email is unknown or the password is wrong THEN the system SHALL respond 401 with error code `invalid_credentials`, identical in both cases.
6. The system SHALL store passwords only as bcrypt hashes.
7. IF a request to any route other than POST /auth/register, POST /auth/login and GET /healthz has a missing, malformed or expired token THEN the system SHALL respond 401 with error code `unauthorized`.

**Independent Test**: Register, log in, call GET /feed with the token (200) and without it (401).

---

## Edge Cases

- IF the token is valid but the user no longer exists THEN the system SHALL respond 401 with error code `unauthorized`.
- IF the JSON body is not valid JSON THEN the system SHALL respond 400 with error code `bad_request`.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| AUTH-01 | P1: Register and log in ⭐ MVP | Phases 1, 3, 4 (T1, T2, T7, T9, T12) | Verified |
| AUTH-02 | P1: Register and log in ⭐ MVP | Phases 1-4 (T1, T3, T4, T7, T9, T12) | Verified |
| AUTH-03 | P1: Register and log in ⭐ MVP | Phases 3, 4 (T7, T9) | Verified |
| AUTH-04 | P1: Register and log in ⭐ MVP | Phases 2-4 (T5, T8, T9, T12) | Verified |
| AUTH-05 | P1: Register and log in ⭐ MVP | Phases 3, 4 (T8, T9) | Verified |
| AUTH-06 | P1: Register and log in ⭐ MVP | Phases 2, 3, 4 (T6, T7, T12, Fix 1) | Verified |
| AUTH-07 | P1: Register and log in ⭐ MVP | Phases 2, 4 (T4, T5, T10, T11, T12) | Verified |

**Coverage:** 7 total, 7 mapped to tasks, 0 unmapped; 7 verified

---

## Success Criteria

- [ ] All 7 requirements verified by tests.

# Token and Secret Hardening Specification

Lives in `back-end/`.

## Problem Statement

`JWT_SECRET` is only checked for length (32 bytes). The dev secret in `docker-compose.yml` is 44 bytes, so it passes: if the compose file is copied to production, anyone who reads the repo can forge a token for any user. Tokens also carry no issuer or audience, so a token minted by another service sharing the secret would be accepted.

## Goals

- [ ] The API refuses to start in production with a known dev secret.
- [ ] Tokens are bound to this API (issuer) and this client (audience).

## Out of Scope

| Feature | Reason |
| ------- | ------ |
| Token revocation, `token_version`, logout | No logout, password change or password reset exists, so there is no event that would revoke a token; the token lives 24 h and sits in an HttpOnly cookie (AD-004). Revisit when one of those features exists |
| Refresh tokens, key rotation (`kid`) | Out of scope in `auth`; no rotation need for one secret |
| Secret entropy estimation | A denylist of known dev markers covers the realistic mistake; true entropy checks give false confidence |
| Account enumeration through `409` on register | Accepted trade-off: hiding it needs email delivery, which does not exist; the login path already hides it. Revisit with email verification |

---

## Assumptions & Open Questions

| Assumption / decision | Chosen default | Rationale | Confirmed? |
| --------------------- | -------------- | --------- | ---------- |
| Environment switch | `APP_ENV` env var with values `production` or `development`; unset means `production` | Safe default: forgetting the variable must not weaken checks | y |
| Dev-secret detection | `JWT_SECRET`, compared case-insensitively, containing `dev-only` or `change-me` is a known dev secret | Matches the compose secret and the common placeholder; cheap, no false sense of entropy | y |
| Compose change | `docker-compose.yml` sets `APP_ENV: development` | Local run keeps working with the dev secret | y |
| Token issuer | `iss` is `devkurt-api` | Names this API | y |
| Token audience | `aud` is `["devkurt-web"]` | Names the only client, the server-rendered front-end | y |
| Existing tokens | Tokens issued before this change fail with 401 after deploy | Portfolio app; users log in again | y |
| Expiry and algorithm | Unchanged: HS256, 24 h, expiration required | Already correct | y |

**Open questions:** none - all resolved or logged above. All rows confirmed by the maintainer on 2026-12-13.

---

## User Stories

### P1: No dev secret in production ⭐ MVP

**User Story**: As the maintainer, I want startup to fail when production uses a dev secret, so that a copied compose file cannot ship forgeable tokens.

**Why P1**: A forgeable token is full account takeover.

**Acceptance Criteria**:

1. WHERE `APP_ENV` is `production` or unset, IF `JWT_SECRET` contains `dev-only` or `change-me` in any letter case THEN the system SHALL fail config loading with an error naming `JWT_SECRET` and SHALL exit non-zero.
2. WHERE `APP_ENV` is `development` the system SHALL accept a `JWT_SECRET` containing `dev-only` or `change-me`.
3. IF `APP_ENV` is set to any value other than `production` or `development` THEN the system SHALL fail config loading with an error naming `APP_ENV`.
4. The system SHALL keep the existing 32-byte minimum on `JWT_SECRET` in every environment.
5. The system SHALL NOT include the secret value in any error or log line.

**Independent Test**: `Load` with `APP_ENV` unset and the compose secret returns an error; with `APP_ENV=development` it loads.

---

### P2: Issuer and audience binding

**User Story**: As the maintainer, I want tokens bound to this API and client, so that a token from another context is rejected.

**Why P2**: Defense in depth; matters only if the secret is ever shared.

**Acceptance Criteria**:

1. WHEN the system issues a token THEN the system SHALL set `iss` to `devkurt-api` and `aud` to `["devkurt-web"]`.
2. IF a presented token has a missing or different `iss` THEN the system SHALL respond 401 with error code `unauthorized`.
3. IF a presented token has a missing `aud` or one that does not contain `devkurt-web` THEN the system SHALL respond 401 with error code `unauthorized`.
4. WHEN a token has the right `iss`, `aud`, signature and expiry THEN the system SHALL accept it as before.

**Independent Test**: Sign a token with the real secret but `iss: other`; GET `/feed` returns 401.

---

## Edge Cases

- IF `JWT_SECRET` is shorter than 32 bytes and also contains `dev-only` THEN the system SHALL fail with the length error or the dev-secret error, never start.
- IF `APP_ENV` has different letter case such as `Production` THEN the system SHALL fail with the `APP_ENV` error, not treat it as a match.

---

## Requirement Traceability

| Requirement ID | Story | Phase | Status |
| -------------- | ----- | ----- | ------ |
| TOK-01 | P1: No dev secret in production (AC 1-3) | Phase 1 (T1, T2) | Verified |
| TOK-02 | P1: No dev secret in production (AC 4-5) | Phase 1 (T2) | Verified |
| TOK-03 | P2: Issuer and audience (AC 1, 4) | Phase 2 (T3) | Verified |
| TOK-04 | P2: Issuer and audience (AC 2-3) | Phase 2 (T3) | Verified |

**Coverage:** 4 total, 4 mapped to tasks, 0 unmapped ✅

---

## Success Criteria

- [ ] The compose secret fails in production mode and loads in development mode, each proven by a test.
- [ ] A token with the wrong issuer or audience is rejected by the full router, not only by the verifier unit.

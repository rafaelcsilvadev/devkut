# Auth Design

**Spec**: `.specs/features/auth/spec.md`
**Foundation**: `.specs/features/foundation/design.md` (layers, apperr, httpx, router)
**Status**: Draft

---

## Architecture Overview

```mermaid
graph TD
    R[POST /auth/register, /auth/login] --> AC[AuthController]
    AC --> AS[AuthService]
    AS --> UR[UserRepository]
    AS --> H[security.Hasher bcrypt]
    AS --> TI[token.Issuer]
    ALL[Any other route] --> MW[Auth middleware]
    MW --> TV[token.Verifier]
    MW --> UR
```

## Components

### AuthService (`src/modules/auth/service/auth.go`)

- `Register(ctx, RegisterInput{Username, Email, Password}) (model.User, error)`: normalizes email (trim + lowercase) and username (trim), validates (`AUTH-03`), hashes, stores. Duplicate -> `ErrAlreadyExists` (`AUTH-02`).
- `Login(ctx, email, password) (string, error)`: unknown email and wrong password both return `ErrInvalidCredentials` (`AUTH-05`). To keep timing similar, a dummy hash is compared when the user is not found.
- Rules: username 3-30 of `[a-zA-Z0-9_]`; email must contain one `@` with non-empty parts (parsed by `net/mail`); password >= 8 characters.
- **Dependencies**: `UserRepository`, `security.Hasher`, `token.Issuer`, `Clock` (for tests).

### UserRepository (`src/modules/auth/repository/user.go`)

- `Create(ctx, model.User) error` returns `ErrAlreadyExists` on unique violation (Postgres `23505`)
- `GetByEmail(ctx, email) (model.User, error)`; `GetByID(ctx, id) (model.User, error)`; both return `ErrNotFound`-style `apperr` (`NotFound`, code `user_not_found`) that the service translates.

### token (`src/modules/auth/token/jwt.go`)

- `Issuer.Issue(userID uuid.UUID) (string, error)` and `Verifier.Verify(token string) (uuid.UUID, error)`; HS256 only (reject other `alg`, including `none`), `exp` = issue time + 24h, `sub` = user id, injectable clock.

### Auth middleware (`src/modules/auth/middleware/auth.go`)

- Reads `Authorization: Bearer <token>`, verifies, then `UserRepository.GetByID` so a deleted user gets 401 (`AUTH-07` edge). Puts the user id in the request context: `httpx.UserID(ctx) uuid.UUID`.
- Public allowlist is set in the router, not in the middleware.

### AuthController (`src/modules/auth/controller/auth.go`)

- `Register(w, r)`: 201 `{id, username, email}`; `Login(w, r)`: 200 `{token}`.

## Data Models

```sql
CREATE TABLE users (
  id            uuid PRIMARY KEY,
  username      text        NOT NULL,
  email         text        NOT NULL UNIQUE,
  password_hash text        NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_username_lower_key ON users (lower(username));
```

`model.User{ID, Username, Email, PasswordHash, CreatedAt}`; `PasswordHash` is tagged `json:"-"` and never serialized.

## Error Handling Strategy

| Scenario | Handling | Client sees |
| -------- | -------- | ----------- |
| Missing/invalid field | `Validation(msg)` | 422 `validation_failed` |
| Duplicate email or username | `Conflict` | 409 `already_exists` |
| Unknown email or wrong password | same error, same body | 401 `invalid_credentials` |
| Missing/bad/expired token, unknown user | middleware | 401 `unauthorized` |

## Risks & Concerns

| Concern | Location | Impact | Mitigation |
| ------- | -------- | ------ | ---------- |
| User enumeration through register 409 | `AuthService.Register` | Attacker learns which emails exist | Accepted trade-off, logged in the spec assumptions |
| Login timing leaks existence | `AuthService.Login` | Same as above | Dummy bcrypt compare on unknown email |
| bcrypt slow in tests | `security.Hasher` | Slow test run | Hasher interface; tests use bcrypt `MinCost` |
| Extra DB read per request in middleware | `httpx/auth.go` | One query per call | Accepted; needed for the deleted-user edge case |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| JWT lib | `github.com/golang-jwt/jwt/v5` | De facto standard |
| Hash | `golang.org/x/crypto/bcrypt` default cost | Spec: bcrypt (`AUTH-06`) |
| Unique username | functional index `lower(username)` | Case-insensitive uniqueness in the database |

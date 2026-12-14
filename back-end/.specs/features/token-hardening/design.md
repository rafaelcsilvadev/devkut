# Token and Secret Hardening Design

**Spec**: `.specs/features/token-hardening/spec.md`
**Status**: Approved (spec approved 2026-12-13; design inline, no architectural fork)

---

## Architecture Overview

Two independent changes, no new package. Configuration loading learns an environment and refuses dev secrets in production. The token package binds tokens to an issuer and an audience, and the existing middleware keeps returning 401 for any verification failure.

```mermaid
graph TD
    ENV[APP_ENV, JWT_SECRET] --> CL[config.Load]
    CL -->|production + dev secret| FAIL[error naming JWT_SECRET, exit 1]
    CL -->|ok| RUN[app.Run]
    RUN --> ISS[token.Issuer: iss, aud]
    RUN --> VER[token.Verifier: WithIssuer, WithAudience]
    VER -->|any failure| U[401 unauthorized]
```

## Code Reuse Analysis

### Existing Components to Leverage

| Component | Location | How to Use |
| --------- | -------- | ---------- |
| `config.Load` and `minSecretLen` | `src/shared/config/config.go:20-50` | Add `APP_ENV` and the dev-secret rule next to the length rule |
| `token.Issuer.Issue` | `src/modules/auth/token/jwt.go:28` | Set `Issuer` and `Audience` in `jwt.RegisteredClaims` |
| `token.Verifier.Verify` | `src/modules/auth/token/jwt.go:54` | Add `jwt.WithIssuer` and `jwt.WithAudience` parser options (present in jwt v5.3.1) |
| `middleware.Auth` | `src/modules/auth/middleware/auth.go` | Unchanged; already maps every `Verify` error to 401 |
| `tests/app` | `tests/app/*_test.go` | Real-router wiring test |

### Integration Points

| System | Integration Method |
| ------ | ------------------ |
| `docker-compose.yml` | Sets `APP_ENV: development` so the dev secret keeps working locally |
| Front-end | Holds the token in a cookie and forwards it; tokens issued before deploy return 401 once |

---

## Components

### Config (`src/shared/config/config.go`)

- **Interfaces**: `Config.AppEnv string`. `Load` reads `APP_ENV`: empty means `production`; `production` and `development` are valid, anything else (case-sensitive) is `config: APP_ENV must be "production" or "development"`. After the length check, when the environment is production and `strings.ToLower(secret)` contains `dev-only` or `change-me`, `Load` returns `config: JWT_SECRET looks like a development secret; set a real one or APP_ENV=development`. No error ever contains the secret value.
- **Reuses**: the existing `errors.New` and `fmt.Errorf` style.

### Compose (`docker-compose.yml`)

- Adds `APP_ENV: development` to the `api` environment next to the dev-only comment.

### Token (`src/modules/auth/token/jwt.go`)

- **Constants**: `issuerName = "devkurt-api"`, `audienceName = "devkurt-web"`.
- **Issue**: claims gain `Issuer: issuerName` and `Audience: jwt.ClaimStrings{audienceName}`.
- **Verify**: parser options add `jwt.WithIssuer(issuerName)` and `jwt.WithAudience(audienceName)`. A token missing either claim, or carrying a different issuer, or an audience list without `devkurt-web`, fails with `apperr.ErrUnauthorized` through the existing error path.

## Data Models

None.

## Error Handling Strategy

| Error Scenario | Handling | User Impact |
| -------------- | -------- | ----------- |
| Production with a dev secret | `config.Load` error, `main` logs and exits 1 | Service refuses to start |
| Unknown `APP_ENV` | `config.Load` error naming `APP_ENV` | Service refuses to start |
| Token with wrong or missing `iss` or `aud` | `Verify` returns `ErrUnauthorized` | 401 `unauthorized` |

## Risks & Concerns

| Concern | Location (file:line) | Impact | Mitigation |
| ------- | -------------------- | ------ | ---------- |
| Denylist catches only known markers, not weak secrets | `src/shared/config/config.go` (new) | A different weak secret still passes | Accepted and documented in the spec; length minimum stays |
| Existing tests hand-sign tokens without `iss` and `aud` | `tests/modules/auth/controller/middleware_test.go`, `tests/app/*` | Would fail after T3 | T3 updates them to use the real `Issuer` or add the claims; none are deleted or weakened |
| Default `APP_ENV` is production, so a local `go run` with the compose secret now fails | `src/cmd/api/main.go` | Developer friction | Error message names the fix (`APP_ENV=development`); compose already sets it |
| Verifier unit tests could pass while the real router keeps a stale verifier | `src/app/app.go:55` | Silent regression | T3 adds a test through the real app (lesson L-001) |

## Tech Decisions

| Decision | Choice | Rationale |
| -------- | ------ | --------- |
| Library options over manual claim checks | `jwt.WithIssuer`, `jwt.WithAudience` | Library validates, fewer lines, same 401 path |
| Environment default | `production` when unset | Forgetting the variable must not weaken checks (AD-009) |
| Secret check | Denylist of two markers | Matches the real mistake; entropy scoring gives false confidence |

# Back-end Roadmap

Go REST API in `back-end/`. Each feature follows Design -> Tasks -> Execute -> Verifier, one commit per task.
Estimate: ~4h.

| # | Phase | Delivers | Specs | Time |
|---|-------|----------|-------|------|
| 0 | Foundation | `go.mod`, `shared/` kernel + `modules/` layout (Controller/Service/Repository/Model inside each module), `docker-compose` with Postgres, migrations applied on start, router, standard JSON error, env config | `OPS-02` | ~45min |
| 1 | auth | Register, login, bcrypt, JWT, auth middleware | `AUTH-01..07` | ~1h |
| 2 | posts | Create post, global feed with cursor, 280-char validation | `POST-01..07` | ~1h |
| 3 | likes | Idempotent PUT/DELETE like, unique constraint, `like_count` and `liked_by_me` | `LIKE-01..06` | ~45min |
| 4 | ops | `/healthz`, structured logs, exit on DB failure | `OPS-01`, `OPS-03`, `OPS-04` | ~30min |
| 5 | input-hardening | Reject NUL, control and bidi chars in posts; bounded cursor and email; uniform long-password login | `INP-01..07` | ~45min |
| 6 | http-hardening | Body size limit, server timeouts, login/register throttle, security headers, localhost CORS, request id, audit log | `HTTP-01..11` | ~1h30 |
| 7 | token-hardening | Refuse dev `JWT_SECRET` in production, `iss`/`aud` on tokens | `TOK-01..04` | ~30min |

## Rules for each phase

- Each phase is one module under `src/modules/<name>` (see AD-007); modules never import each other.
- Service tested with a fake repository, no database.
- Repository tested against a real PostgreSQL.
- Controller tested with `httptest`.
- Before a feature closes: `validate_tasks.py` and `validate_state.py` must pass.

## Dependencies

`0 -> 1 -> 2 -> 3`. Phase 4 can run in parallel with 3. The front-end starts only after phase 4 closes (or 3, if `ops` is cut).

## Hardening phases (5-7)

Born from the security edge-case review of 2026-12-13. Phases 5-7 are independent of each other and only need phases 1-4 closed. Suggested order: 5 (red tests may expose real 500s), then 6, then 7. Phase 6 throttle and request id touch `app/router.go` and `httpx`, so it runs alone. Each spec lists unconfirmed defaults in its Assumptions table; the maintainer signs them off before Design.

## Cut line if time runs short

Drop last: `ops` (except `/healthz`) and the concurrency test for `LIKE-05`.

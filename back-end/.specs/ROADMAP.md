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

## Rules for each phase

- Each phase is one module under `src/modules/<name>` (see AD-007); modules never import each other.
- Service tested with a fake repository, no database.
- Repository tested against a real PostgreSQL.
- Controller tested with `httptest`.
- Before a feature closes: `validate_tasks.py` and `validate_state.py` must pass.

## Dependencies

`0 -> 1 -> 2 -> 3`. Phase 4 can run in parallel with 3. The front-end starts only after phase 4 closes (or 3, if `ops` is cut).

## Cut line if time runs short

Drop last: `ops` (except `/healthz`) and the concurrency test for `LIKE-05`.

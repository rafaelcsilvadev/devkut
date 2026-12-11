# Front-end Roadmap

Go server-rendered web in `front-end/` (html/template + htmx, MVVM). Consumes the back-end HTTP API only.
Starts after the back-end is complete. Estimate: ~2h30.

| # | Phase | Delivers | Specs | Time |
|---|-------|----------|-------|------|
| 1 | Spec | Specify + Design MVVM (View/ViewModel/Model) | `WEB-*` | ~30min |
| 2 | Implementation | Login/register, feed, post form, htmx likes, HttpOnly cookie | `WEB-*` | ~1h30 |
| 3 | Wrap-up | Root README (how to run), root `docker-compose` for both services, `go.work`, Verifier fixes | - | ~30min |

## Rules

- ViewModels tested without HTTP; the API client tested against `httptest` servers.
- Before a feature closes: `validate_tasks.py` and `validate_state.py` must pass.

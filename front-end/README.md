# DevKurt front-end

Server-rendered web in Go with [templ](https://templ.guide). It talks to the back-end API over HTTP.

## Run

```bash
make run
```

Then open <http://localhost:3000>.

## Environment variables

| Variable  | Default                 | Meaning                                                        |
|-----------|-------------------------|----------------------------------------------------------------|
| `PORT`    | `3000`                  | Port the web listens on.                                       |
| `API_URL` | `http://localhost:8080` | Base URL of the back-end API. Must be an absolute http(s) URL. |

An invalid `API_URL` makes the web exit with status 1 and a message naming `API_URL`.

## Make targets

| Target     | What it does                                                                                 |
|------------|----------------------------------------------------------------------------------------------|
| `generate` | Runs `go tool templ generate`. The `*_templ.go` files are git-ignored.                       |
| `test`     | Runs `generate`, then `go test ./...`. Exits non-zero when a test fails.                     |
| `build`    | Runs `generate`, then builds the binary to `bin/web`.                                        |
| `run`      | Runs `generate`, then starts the server with `go run`.                                       |
| `check`    | Build gate: `generate`, `gofmt`, `go vet`, `go build`, `go test` and a clean `ui/` check.    |

## Tests

```bash
make test
```

Tests live in `tests/`, apart from the code in `src/`.

## Why `ui/` is untouched

`ui/` is the static mock and the visual base. The web copies its markup and CSS classes into templ components and never edits it, so the design stays the source of truth. `make check` fails if anything under `ui/` differs from `HEAD`.

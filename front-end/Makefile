.PHONY: generate test build run check

BIN := bin/web

# Render templ components into *_templ.go (git-ignored).
generate:
	go tool templ generate

# Generate, then run every test; exits non-zero when any test fails.
test: generate
	go test ./...

# Generate, then compile the web binary into bin/web.
build: generate
	go build -o $(BIN) ./src/cmd/web

# Generate, then start the server (PORT and API_URL come from the environment).
run: generate
	go run ./src/cmd/web

# Build gate: format, vet, build, Go tests, script tests (when node exists) and an untouched ui/ directory.
check: generate
	@test -z "$$(gofmt -l .)" || { echo "gofmt: unformatted files:"; gofmt -l .; exit 1; }
	go vet ./...
	go build ./...
	go test ./...
	@if command -v node >/dev/null 2>&1; then \
		node --test tests/static/*.test.js; \
	else \
		echo "node not found: skipping script tests (tests/static/*.test.js)"; \
	fi
	git diff --quiet HEAD -- ui

package app_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// syncBuffer is a goroutine-safe log sink: the server logs from its own goroutines.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// captureLogs routes the default slog logger to a buffer for the test.
func captureLogs(t *testing.T) *syncBuffer {
	t.Helper()
	sink := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(sink, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return sink
}

// OPS-01: GET /healthz answers 200 {"status":"ok"} without authentication.
func TestHealthzIsPublicAndReturnsOK(t *testing.T) {
	base := startApp(t)

	status, body := do(t, http.MethodGet, base+"/healthz", "", "")

	if status != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", status)
	}
	if got := strings.TrimSpace(string(body)); got != `{"status":"ok"}` {
		t.Fatalf("GET /healthz body = %s, want {\"status\":\"ok\"}", got)
	}
}

// OPS-03: a request rejected by the auth middleware is still logged, with its status.
func TestUnauthorizedRequestIsLoggedWithStatus401(t *testing.T) {
	sink := captureLogs(t)
	base := startApp(t)

	status, _ := do(t, http.MethodGet, base+"/feed", "", "")
	if status != http.StatusUnauthorized {
		t.Fatalf("GET /feed without token status = %d, want 401", status)
	}

	for _, line := range strings.Split(sink.String(), "\n") {
		var rec map[string]any
		if json.Unmarshal([]byte(line), &rec) != nil {
			continue
		}
		if rec["path"] == "/feed" && rec["method"] == "GET" {
			if rec["status"] != float64(http.StatusUnauthorized) {
				t.Fatalf("logged status = %v, want 401", rec["status"])
			}
			if _, ok := rec["duration_ms"]; !ok {
				t.Fatalf("log line has no duration_ms: %s", line)
			}
			return
		}
	}
	t.Fatalf("no request log line for GET /feed in:\n%s", sink.String())
}

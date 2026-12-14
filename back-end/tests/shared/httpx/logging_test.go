package httpx_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"devkurt/back-end/src/shared/httpx"
)

func runLogged(t *testing.T, method, path string, h http.HandlerFunc) []map[string]any {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	handler := httpx.Logging(logger)(h)

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, path, nil))

	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if raw == "" {
			continue
		}
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("log line is not JSON: %v (%q)", err, raw)
		}
		lines = append(lines, line)
	}
	return lines
}

func TestLoggingWritesOneStructuredLinePerRequest(t *testing.T) {
	lines := runLogged(t, http.MethodPost, "/posts", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	if len(lines) != 1 {
		t.Fatalf("log lines = %d, want 1", len(lines))
	}
	line := lines[0]
	if line["method"] != "POST" {
		t.Errorf("method = %v, want POST", line["method"])
	}
	if line["path"] != "/posts" {
		t.Errorf("path = %v, want /posts", line["path"])
	}
	if line["status"] != float64(201) {
		t.Errorf("status = %v, want 201", line["status"])
	}
	if d, ok := line["duration_ms"].(float64); !ok || d < 0 {
		t.Errorf("duration_ms = %v, want a non-negative number", line["duration_ms"])
	}
}

func TestLoggingCapturesStatus(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusInternalServerError, http.StatusUnauthorized} {
		lines := runLogged(t, http.MethodGet, "/x", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		})
		if len(lines) != 1 || lines[0]["status"] != float64(status) {
			t.Errorf("status %d: lines = %v", status, lines)
		}
	}
}

func TestLoggingDefaultsStatusTo200WhenHandlerNeverWritesHeader(t *testing.T) {
	lines := runLogged(t, http.MethodGet, "/x", func(http.ResponseWriter, *http.Request) {})
	if len(lines) != 1 || lines[0]["status"] != float64(200) {
		t.Errorf("lines = %v, want one line with status 200", lines)
	}
}

func TestLoggingDefaultsStatusTo200WhenHandlerOnlyWritesBody(t *testing.T) {
	lines := runLogged(t, http.MethodGet, "/x", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hi"))
	})
	if len(lines) != 1 || lines[0]["status"] != float64(200) {
		t.Errorf("lines = %v, want one line with status 200", lines)
	}
}

func TestLoggingIncludesRequestIDMatchingResponseHeader(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	handler := httpx.RequestID()(httpx.Logging(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))

	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &line); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	header := rec.Header().Get("X-Request-Id")
	if header == "" {
		t.Fatal("response has no X-Request-Id")
	}
	if line["request_id"] != header {
		t.Errorf("request_id = %v, want %q", line["request_id"], header)
	}
}

func TestLoggingWritesEmptyRequestIDWithoutMiddleware(t *testing.T) {
	lines := runLogged(t, http.MethodGet, "/x", func(http.ResponseWriter, *http.Request) {})
	if len(lines) != 1 {
		t.Fatalf("log lines = %d, want 1", len(lines))
	}
	if id, ok := lines[0]["request_id"]; !ok || id != "" {
		t.Errorf("request_id = %v (present=%v), want empty string", id, ok)
	}
}

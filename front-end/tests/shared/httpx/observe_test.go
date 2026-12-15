package httpx_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"devkurt/front-end/src/shared/httpx"
)

func newJSONLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buf, nil))
}

func logLine(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	if len(lines) != 1 || len(lines[0]) == 0 {
		t.Fatalf("want exactly one log line, got %d: %q", len(lines), buf.String())
	}
	var m map[string]any
	if err := json.Unmarshal(lines[0], &m); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	return m
}

func TestRequestID_SetsUniqueHexHeaderPerRequest(t *testing.T) {
	h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	hex32 := regexp.MustCompile(`^[0-9a-f]{32}$`)

	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/", nil))
	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/", nil))

	id1 := first.Header().Get("X-Request-Id")
	id2 := second.Header().Get("X-Request-Id")
	if !hex32.MatchString(id1) {
		t.Errorf("X-Request-Id = %q, want 32 hex chars", id1)
	}
	if id1 == id2 {
		t.Errorf("X-Request-Id repeated across requests: %q", id1)
	}
}

func TestRequestID_StoresIDInContext(t *testing.T) {
	var fromCtx string
	h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fromCtx = httpx.RequestIDFrom(r.Context())
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if got := rec.Header().Get("X-Request-Id"); fromCtx != got {
		t.Errorf("RequestIDFrom(ctx) = %q, want header value %q", fromCtx, got)
	}
}

func TestLogger_LogsOneLineWithAllFieldsAnd200(t *testing.T) {
	var buf bytes.Buffer
	chain := httpx.RequestID(httpx.Logger(newJSONLogger(&buf))(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	))

	rec := httptest.NewRecorder()
	chain.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	line := logLine(t, &buf)
	if line["method"] != "GET" {
		t.Errorf("method = %v, want GET", line["method"])
	}
	if line["path"] != "/healthz" {
		t.Errorf("path = %v, want /healthz", line["path"])
	}
	if line["status"] != float64(200) {
		t.Errorf("status = %v, want 200", line["status"])
	}
	if _, ok := line["duration_ms"].(float64); !ok {
		t.Errorf("duration_ms = %v, want a number", line["duration_ms"])
	}
	if want := rec.Header().Get("X-Request-Id"); line["request_id"] != want || want == "" {
		t.Errorf("request_id = %v, want %q", line["request_id"], want)
	}
}

func TestLogger_LogsRealStatusOn404(t *testing.T) {
	var buf bytes.Buffer
	h := httpx.Logger(newJSONLogger(&buf))(http.NotFoundHandler())

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/nope", nil))

	if got := logLine(t, &buf)["status"]; got != float64(404) {
		t.Errorf("status = %v, want 404", got)
	}
}

func TestLogger_LogsStatus200WhenHandlerWritesNoStatus(t *testing.T) {
	var buf bytes.Buffer
	h := httpx.Logger(newJSONLogger(&buf))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	if got := logLine(t, &buf)["status"]; got != float64(200) {
		t.Errorf("status = %v, want 200", got)
	}
}

func TestLogger_StatusRecorderUnwrapsToTheOriginalWriter(t *testing.T) {
	rec := httptest.NewRecorder()
	var flushErr error
	var buf bytes.Buffer
	h := httpx.Logger(newJSONLogger(&buf))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flushErr = http.NewResponseController(w).Flush()
	}))

	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if flushErr != nil {
		t.Errorf("ResponseController.Flush through the logger = %v, want nil", flushErr)
	}
	if !rec.Flushed {
		t.Error("the original writer was not flushed, Unwrap is missing")
	}
}

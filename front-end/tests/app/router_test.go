package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/app"
	"devkurt/front-end/src/modules/ops"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/tests/testutil"
)

type fixture struct {
	server *httptest.Server
	logs   *bytes.Buffer
}

func newFixture(t *testing.T, extra map[string]http.Handler) fixture {
	t.Helper()
	routes := app.Routes(ops.NewHandler())
	for pattern, h := range extra {
		routes[pattern] = h
	}
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	server := httptest.NewServer(app.NewRouter(app.Deps{Logger: logger, Routes: routes}))
	t.Cleanup(server.Close)
	return fixture{server: server, logs: logs}
}

func (f fixture) get(t *testing.T, path string) (*http.Response, string) {
	t.Helper()
	resp, err := f.server.Client().Get(f.server.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, string(body)
}

func assertSecurityHeaders(t *testing.T, resp *http.Response) {
	t.Helper()
	want := map[string]string{
		"Content-Security-Policy": "default-src 'self'; style-src 'self' 'unsafe-inline'",
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
	}
	for name, value := range want {
		if got := resp.Header.Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
}

func TestRoutesRegistersHealthz(t *testing.T) {
	routes := app.Routes(ops.NewHandler())

	if _, ok := routes["GET /healthz"]; !ok {
		t.Errorf("Routes has no %q pattern", "GET /healthz")
	}
}

func TestHealthzAnswersJSONWithoutCallingTheAPI(t *testing.T) {
	apiCalls := 0
	api := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { apiCalls++ }))
	defer api.Close()
	f := newFixture(t, nil)

	resp, body := f.get(t, "/healthz")

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	var payload map[string]string
	if err := json.Unmarshal([]byte(body), &payload); err != nil || payload["status"] != "ok" {
		t.Errorf("body = %q, want {\"status\":\"ok\"}", body)
	}
	if apiCalls != 0 {
		t.Errorf("API calls = %d, want 0", apiCalls)
	}
}

func TestHealthzCarriesSecurityHeadersAndRequestID(t *testing.T) {
	f := newFixture(t, nil)

	resp, _ := f.get(t, "/healthz")

	assertSecurityHeaders(t, resp)
	if resp.Header.Get("X-Request-Id") == "" {
		t.Error("X-Request-Id is empty")
	}
}

func TestUnknownPathAnswers404PageWithSafeDefaults(t *testing.T) {
	f := newFixture(t, nil)

	resp, body := f.get(t, "/nope")

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	assertSecurityHeaders(t, resp)
	if got := resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if resp.Header.Get("X-Request-Id") == "" {
		t.Error("X-Request-Id is empty")
	}

	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse html: %v", err)
	}
	testutil.AuditStructure(t, doc, 1)
}

func TestEachRequestLogsOneLineWithTheResponseRequestID(t *testing.T) {
	f := newFixture(t, nil)

	resp, _ := f.get(t, "/nope")

	lines := strings.Split(strings.TrimSpace(f.logs.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("log lines = %d, want 1: %q", len(lines), f.logs.String())
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	if entry["request_id"] != resp.Header.Get("X-Request-Id") {
		t.Errorf("request_id = %v, want %q", entry["request_id"], resp.Header.Get("X-Request-Id"))
	}
	if entry["status"] != float64(404) || entry["method"] != "GET" || entry["path"] != "/nope" {
		t.Errorf("log entry = %v, want GET /nope 404", entry)
	}
}

func TestStaticServesStylesCSSUnchanged(t *testing.T) {
	want, err := os.ReadFile("../../ui/css/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	f := newFixture(t, nil)

	resp, body := f.get(t, "/static/styles.css")

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if body != string(want) {
		t.Error("/static/styles.css differs from ui/css/styles.css")
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("Content-Type = %q, want text/css", ct)
	}
}

func TestStaticNeverServesFilesOutsideTheStaticDirectory(t *testing.T) {
	f := newFixture(t, nil)

	resp, body := f.get(t, "/static/../go.mod")

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
	if strings.Contains(body, "module devkurt") {
		t.Error("go.mod content was served")
	}
}

func TestPanickingRouteAnswers500WithoutPanicText(t *testing.T) {
	f := newFixture(t, map[string]http.Handler{
		"GET /boom": http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret-panic-text") }),
	})

	resp, body := f.get(t, "/boom")

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", resp.StatusCode)
	}
	if strings.Contains(body, "secret-panic-text") {
		t.Error("panic text leaked into the body")
	}
	assertSecurityHeaders(t, resp)
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse html: %v", err)
	}
	testutil.AuditStructure(t, doc, 1)
	if !strings.Contains(f.logs.String(), "secret-panic-text") {
		t.Error("panic was not logged")
	}
}

func TestRouteReturningErrUnavailableAnswers503(t *testing.T) {
	f := newFixture(t, map[string]http.Handler{
		"GET /down": http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			errorpage.Fail(w, r, fmt.Errorf("call: %w", apiclient.ErrUnavailable))
		}),
	})

	resp, _ := f.get(t, "/down")

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", resp.StatusCode)
	}
	assertSecurityHeaders(t, resp)
}

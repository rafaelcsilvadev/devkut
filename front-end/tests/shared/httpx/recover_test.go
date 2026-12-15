package httpx_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"devkurt/front-end/src/shared/httpx"
)

func serveRecovered(t *testing.T, panicWith any) (calls int, logs string, rec *httptest.ResponseRecorder) {
	t.Helper()
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	onPanic := func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusInternalServerError)
	}
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		if panicWith != nil {
			panic(panicWith)
		}
	})
	rec = httptest.NewRecorder()
	httpx.Recover(log, onPanic)(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	return calls, buf.String(), rec
}

func TestRecoverStringPanic(t *testing.T) {
	calls, logs, rec := serveRecovered(t, "boom")

	if calls != 1 {
		t.Fatalf("onPanic calls = %d, want 1", calls)
	}
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if n := strings.Count(logs, "\n"); n != 1 {
		t.Errorf("log lines = %d, want 1: %q", n, logs)
	}
	if !strings.Contains(logs, "boom") {
		t.Errorf("log missing panic value: %q", logs)
	}
	if !strings.Contains(logs, "recover_test.go") {
		t.Errorf("log missing stack trace: %q", logs)
	}
}

func TestRecoverErrorPanic(t *testing.T) {
	calls, logs, _ := serveRecovered(t, errors.New("db exploded"))

	if calls != 1 {
		t.Fatalf("onPanic calls = %d, want 1", calls)
	}
	if n := strings.Count(logs, "\n"); n != 1 {
		t.Errorf("log lines = %d, want 1: %q", n, logs)
	}
	if !strings.Contains(logs, "db exploded") {
		t.Errorf("log missing panic error: %q", logs)
	}
}

func TestRecoverNoPanic(t *testing.T) {
	calls, logs, rec := serveRecovered(t, nil)

	if calls != 0 {
		t.Errorf("onPanic calls = %d, want 0", calls)
	}
	if logs != "" {
		t.Errorf("logs = %q, want none", logs)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestRecoverRepanicsErrAbortHandler(t *testing.T) {
	var buf bytes.Buffer
	calls := 0
	onPanic := func(http.ResponseWriter, *http.Request) { calls++ }
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	})
	h := httpx.Recover(slog.New(slog.NewTextHandler(&buf, nil)), onPanic)(next)

	defer func() {
		got := recover()
		if got != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", got)
		}
		if calls != 0 {
			t.Errorf("onPanic calls = %d, want 0", calls)
		}
		if buf.Len() != 0 {
			t.Errorf("logs = %q, want none", buf.String())
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

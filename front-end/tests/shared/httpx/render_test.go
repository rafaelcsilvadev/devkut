package httpx_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"devkurt/front-end/src/shared/httpx"
)

func TestRenderWritesHeadersStatusAndBody(t *testing.T) {
	rec := httptest.NewRecorder()
	c := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<p>oi</p>")
		return err
	})

	httpx.Render(rec, httptest.NewRequest(http.MethodGet, "/", nil), http.StatusNotFound, c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want %q", got, "text/html; charset=utf-8")
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want %q", got, "no-store")
	}
	if got := rec.Body.String(); got != "<p>oi</p>" {
		t.Errorf("body = %q, want %q", got, "<p>oi</p>")
	}
}

func TestRenderFailureAnswersPlain500WithoutPartialBody(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	rec := httptest.NewRecorder()
	c := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, "<p>partial")
		return errors.New("boom")
	})

	httpx.Render(rec, httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, c)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "partial") {
		t.Errorf("body leaked partial output: %q", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Errorf("body leaked the error text: %q", rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q, want a text/plain type", got)
	}
}

func TestRenderFailureLogsTheError(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	c := templ.ComponentFunc(func(context.Context, io.Writer) error {
		return errors.New("boom")
	})

	httpx.Render(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil), http.StatusOK, c)

	if !strings.Contains(logs.String(), "boom") {
		t.Errorf("log %q does not contain the render error", logs.String())
	}
}

package assets_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	frontend "devkurt/front-end"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	frontend.Static().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestStaticServesStylesCSSByteForByte(t *testing.T) {
	want, err := os.ReadFile("../../ui/css/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	rec := get(t, "/styles.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !bytes.Equal(rec.Body.Bytes(), want) {
		t.Error("/styles.css body differs from ui/css/styles.css")
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("content type = %q, want text/css", ct)
	}
}

func TestStaticServesA11yCSS(t *testing.T) {
	want, err := os.ReadFile("../../static/a11y.css")
	if err != nil {
		t.Fatal(err)
	}
	rec := get(t, "/a11y.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !bytes.Equal(rec.Body.Bytes(), want) {
		t.Error("/a11y.css body differs from static/a11y.css")
	}
}

func TestStaticUnknownFileIs404(t *testing.T) {
	if rec := get(t, "/nope.css"); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestStaticDoesNotExposeUIJavaScript(t *testing.T) {
	for _, p := range []string{"/ui/js/app.js", "/js/app.js", "/app.js"} {
		if rec := get(t, p); rec.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want 404", p, rec.Code)
		}
	}
}

func TestStaticServesHTMXAsJavaScript(t *testing.T) {
	rec := get(t, "/htmx.min.js")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("content type = %q, want a JavaScript type", ct)
	}
	if !strings.Contains(rec.Body.String(), "htmx") {
		t.Error("body does not contain the htmx global")
	}
}

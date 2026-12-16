package errorpage_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/errorpage"
	"devkurt/front-end/tests/testutil"
)

func request() *http.Request {
	ctx := testutil.SentinelContext(context.Background())
	return httptest.NewRequest(http.MethodGet, "/x", nil).WithContext(ctx)
}

func parse(t *testing.T, body string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse html: %v", err)
	}
	return doc
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

func TestWriteRendersLocalizedPageInTheBaseLayout(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusRequestEntityTooLarge, http.StatusInternalServerError, http.StatusServiceUnavailable} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			rec := httptest.NewRecorder()

			errorpage.Write(rec, request(), status)

			if rec.Code != status {
				t.Fatalf("status = %d, want %d", rec.Code, status)
			}
			doc := parse(t, rec.Body.String())

			testutil.AuditStructure(t, doc, 1)
			testutil.AssertSentinel(t, doc)

			key := fmt.Sprintf("error.%d.", status)
			h1 := testutil.Find(doc, testutil.Tag("h1"))
			if got := testutil.AccessibleName(h1); !strings.Contains(got, key+"title") {
				t.Errorf("h1 = %q, want the %stitle text", got, key)
			}
			if !strings.Contains(rec.Body.String(), key+"message") {
				t.Errorf("body has no %smessage text", key)
			}

			main := testutil.Find(doc, testutil.Tag("main"))
			home := testutil.Find(main, func(n *html.Node) bool {
				href, _ := testutil.Attr(n, "href")
				return n.Data == "a" && href == "/"
			})
			if home == nil {
				t.Fatal("no link to / inside main")
			}
			if got := testutil.AccessibleName(home); !strings.Contains(got, "error.back_home") {
				t.Errorf("home link = %q, want the error.back_home text", got)
			}
		})
	}
}

func TestWriteRendersAnyOtherStatusAs500(t *testing.T) {
	rec := httptest.NewRecorder()

	errorpage.Write(rec, request(), http.StatusTeapot)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if !strings.Contains(rec.Body.String(), "error.500.title") {
		t.Error("body is not the 500 page")
	}
}

func TestFailMapsUnavailableTo503(t *testing.T) {
	for name, err := range map[string]error{
		"direct":  apiclient.ErrUnavailable,
		"wrapped": fmt.Errorf("load feed: %w", apiclient.ErrUnavailable),
	} {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			errorpage.Fail(rec, request(), err)

			if rec.Code != http.StatusServiceUnavailable {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
			}
			if !strings.Contains(rec.Body.String(), "error.503.title") {
				t.Error("body is not the 503 page")
			}
		})
	}
}

func TestFailMapsOtherErrorsTo500WithoutLeakingTheError(t *testing.T) {
	logs := captureLog(t)
	rec := httptest.NewRecorder()

	errorpage.Fail(rec, request(), errors.New("secret db password"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "secret db password") {
		t.Error("error text leaked into the body")
	}
	if !strings.Contains(logs.String(), "secret db password") {
		t.Errorf("error was not logged: %q", logs.String())
	}
}

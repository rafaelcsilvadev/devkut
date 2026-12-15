package apiclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"devkurt/front-end/src/shared/apiclient"
)

const testTimeout = 2 * time.Second

func TestDoSendsBearerTokenWhenSet(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
	}))
	defer srv.Close()

	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodGet, "/x", "abc", nil, nil)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if got != "Bearer abc" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer abc")
	}
}

func TestDoOmitsAuthorizationWithoutToken(t *testing.T) {
	var present bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, present = r.Header["Authorization"]
	}))
	defer srv.Close()

	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodGet, "/x", "", nil, nil)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if present {
		t.Error("Authorization header sent without a token")
	}
}

func TestDoSendsJSONBodyAndContentType(t *testing.T) {
	var contentType, method, path string
	var body map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType, method, path = r.Header.Get("Content-Type"), r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
	}))
	defer srv.Close()

	in := map[string]string{"email": "a@b.co"}
	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodPost, "/users", "", in, nil)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
	if method != http.MethodPost || path != "/users" {
		t.Errorf("request = %s %s, want POST /users", method, path)
	}
	if body["email"] != "a@b.co" {
		t.Errorf("body email = %q, want a@b.co", body["email"])
	}
}

func TestDoWithoutBodyOmitsContentType(t *testing.T) {
	var present bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, present = r.Header["Content-Type"]
	}))
	defer srv.Close()

	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodGet, "/x", "", nil, nil)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if present {
		t.Error("Content-Type sent without a body")
	}
}

func TestDoDecodesSuccessIntoOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"name":"kurt"}`)
	}))
	defer srv.Close()

	var out struct{ Name string }
	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodGet, "/me", "", nil, &out)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if out.Name != "kurt" {
		t.Errorf("out.Name = %q, want kurt", out.Name)
	}
}

func TestDoAccepts204WithNilOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodDelete, "/x", "t", nil, nil)
	if err != nil {
		t.Errorf("Do() error = %v, want nil", err)
	}
}

func TestDoMapsErrorStatusesToAPIError(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		retryAfter string
		wantCode   string
		wantRetry  int
	}{
		{"400 boundary", 400, `{"error":{"code":"bad_request","message":"bad"}}`, "", "bad_request", 0},
		{"422 error shape", 422, `{"error":{"code":"validation_failed","message":"bad"}}`, "", "validation_failed", 0},
		{"429 retry after", 429, `{"error":{"code":"rate_limited","message":"slow"}}`, "30", "rate_limited", 30},
		{"500 plain text", 500, "boom", "", "unknown", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.retryAfter != "" {
					w.Header().Set("Retry-After", tt.retryAfter)
				}
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer srv.Close()

			err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodGet, "/x", "", nil, nil)

			var apiErr *apiclient.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want *APIError", err)
			}
			if apiErr.Status != tt.status || apiErr.Code != tt.wantCode || apiErr.RetryAfter != tt.wantRetry {
				t.Errorf("APIError = {%d %q retry %d}, want {%d %q retry %d}",
					apiErr.Status, apiErr.Code, apiErr.RetryAfter, tt.status, tt.wantCode, tt.wantRetry)
			}
		})
	}
}

func TestDoReturnsErrUnavailableWhenServerIsClosed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	err := apiclient.New(url, testTimeout).Do(context.Background(), http.MethodGet, "/x", "", nil, nil)
	if !errors.Is(err, apiclient.ErrUnavailable) {
		t.Errorf("error = %v, want ErrUnavailable", err)
	}
}

func TestDoReturnsErrUnavailableOnTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	err := apiclient.New(srv.URL, 50*time.Millisecond).Do(context.Background(), http.MethodGet, "/slow", "", nil, nil)
	if !errors.Is(err, apiclient.ErrUnavailable) {
		t.Errorf("error = %v, want ErrUnavailable", err)
	}
}

func TestDoReturnsContextCanceledWhenCallerCancels(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)

	err := apiclient.New(srv.URL, testTimeout).Do(ctx, http.MethodGet, "/slow", "", nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	if errors.Is(err, apiclient.ErrUnavailable) {
		t.Error("cancelled context must not map to ErrUnavailable")
	}
}

func TestDefaultTimeoutIsFiveSeconds(t *testing.T) {
	if apiclient.DefaultTimeout != 5*time.Second {
		t.Errorf("DefaultTimeout = %v, want 5s", apiclient.DefaultTimeout)
	}
}

func TestDoForwardsContextClientIP(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Forwarded-For")
	}))
	defer srv.Close()

	ctx := apiclient.WithClientIP(context.Background(), "203.0.113.7")
	err := apiclient.New(srv.URL, testTimeout).Do(ctx, http.MethodGet, "/x", "", nil, nil)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if got != "203.0.113.7" {
		t.Errorf("X-Forwarded-For = %q, want %q", got, "203.0.113.7")
	}
}

func TestDoOmitsForwardedForWithoutContextIP(t *testing.T) {
	var present bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, present = r.Header["X-Forwarded-For"]
	}))
	defer srv.Close()

	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodGet, "/x", "", nil, nil)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if present {
		t.Error("X-Forwarded-For sent although the context has no IP")
	}
}

func TestDoWithTokenAndBodyOnlyOmitsForwardedFor(t *testing.T) {
	var present bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, present = r.Header["X-Forwarded-For"]
	}))
	defer srv.Close()

	in := map[string]string{"email": "a@b.co"}
	err := apiclient.New(srv.URL, testTimeout).Do(context.Background(), http.MethodPost, "/users", "abc", in, nil)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if present {
		t.Error("X-Forwarded-For sent for a caller that passed only a token and body")
	}
}

package httpx_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/src/shared/httpx"
)

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not valid JSON: %v (%q)", err, rec.Body.String())
	}
	return body
}

func TestWriteErrorMapsEveryKind(t *testing.T) {
	tests := []struct {
		name       string
		err        *apperr.Error
		wantStatus int
	}{
		{"validation", apperr.Validation("bad field"), http.StatusUnprocessableEntity},
		{"conflict", apperr.ErrAlreadyExists, http.StatusConflict},
		{"unauthorized", apperr.ErrUnauthorized, http.StatusUnauthorized},
		{"not found", apperr.ErrPostNotFound, http.StatusNotFound},
		{"bad request", apperr.ErrBadRequest, http.StatusBadRequest},
		{"payload too large", apperr.ErrPayloadTooLarge, http.StatusRequestEntityTooLarge},
		{"rate limited", apperr.ErrRateLimited, http.StatusTooManyRequests},
		{"unsupported media type", apperr.ErrUnsupportedMediaType, http.StatusUnsupportedMediaType},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			httpx.WriteError(rec, tc.err)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			body := decodeBody(t, rec)
			if body.Error.Code != tc.err.Code {
				t.Errorf("error.code = %q, want %q", body.Error.Code, tc.err.Code)
			}
			if body.Error.Message != tc.err.Message {
				t.Errorf("error.message = %q, want %q", body.Error.Message, tc.err.Message)
			}
		})
	}
}

func TestWriteErrorUnwrapsWrappedAppError(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, fmt.Errorf("service: %w", apperr.ErrPostNotFound))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := decodeBody(t, rec).Error.Code; got != "post_not_found" {
		t.Errorf("error.code = %q, want %q", got, "post_not_found")
	}
}

func TestWriteErrorHidesUnknownErrorDetails(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, errors.New("pq: password authentication failed for user admin"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	body := decodeBody(t, rec)
	if body.Error.Code != "internal_error" {
		t.Errorf("error.code = %q, want %q", body.Error.Code, "internal_error")
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("body leaks error text: %q", rec.Body.String())
	}
	if body.Error.Message == "" {
		t.Error("error.message is empty, want a generic message")
	}
}

func TestWriteJSONWritesStatusHeaderAndBody(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteJSON(rec, http.StatusCreated, map[string]string{"id": "abc"})

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body is not valid JSON: %v", err)
	}
	if got["id"] != "abc" {
		t.Errorf("body id = %q, want %q", got["id"], "abc")
	}
}

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	t.Run("valid body fills the value", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ana"}`))
		r.Header.Set("Content-Type", "application/json")
		var p payload

		if err := httpx.DecodeJSON(r, &p); err != nil {
			t.Fatalf("DecodeJSON error = %v, want nil", err)
		}
		if p.Name != "ana" {
			t.Errorf("Name = %q, want %q", p.Name, "ana")
		}
	})

	rejected := map[string]string{
		"malformed JSON":   `{"name":`,
		"trailing garbage": `{"name":"ana"} garbage`,
		"second document":  `{"name":"ana"}{"name":"bob"}`,
	}
	for name, body := range rejected {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			var p payload

			err := httpx.DecodeJSON(r, &p)

			if !errors.Is(err, apperr.ErrBadRequest) {
				t.Errorf("DecodeJSON error = %v, want ErrBadRequest", err)
			}
		})
	}
}

func decodeThroughMaxBody(t *testing.T, body string) error {
	t.Helper()
	type payload struct {
		Name string `json:"name"`
	}
	var got error
	handler := httpx.MaxBody(httpx.MaxBodyBytes)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var p payload
		got = httpx.DecodeJSON(r, &p)
	}))
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

func TestDecodeJSONWithBodyLimit(t *testing.T) {
	over := strings.Repeat("a", 2<<20)

	t.Run("valid JSON of 2 MiB is payload too large", func(t *testing.T) {
		err := decodeThroughMaxBody(t, `{"name":"`+over+`"}`)
		if !errors.Is(err, apperr.ErrPayloadTooLarge) {
			t.Errorf("error = %v, want ErrPayloadTooLarge", err)
		}
	})

	t.Run("invalid JSON followed by more than 1 MiB is payload too large", func(t *testing.T) {
		err := decodeThroughMaxBody(t, `{"name":`+" "+over)
		if !errors.Is(err, apperr.ErrPayloadTooLarge) {
			t.Errorf("error = %v, want ErrPayloadTooLarge", err)
		}
	})

	t.Run("invalid small JSON is still bad request", func(t *testing.T) {
		err := decodeThroughMaxBody(t, `{"name":`)
		if !errors.Is(err, apperr.ErrBadRequest) {
			t.Errorf("error = %v, want ErrBadRequest", err)
		}
	})

	t.Run("valid body of exactly the limit still decodes", func(t *testing.T) {
		prefix, suffix := `{"name":"`, `"}`
		body := prefix + strings.Repeat("a", httpx.MaxBodyBytes-len(prefix)-len(suffix)) + suffix
		if len(body) != httpx.MaxBodyBytes {
			t.Fatalf("test body is %d bytes, want %d", len(body), httpx.MaxBodyBytes)
		}
		if err := decodeThroughMaxBody(t, body); err != nil {
			t.Errorf("error = %v, want nil", err)
		}
	})
}

// QAH-03: the body is only read when Content-Type is application/json.
func TestDecodeJSONContentType(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	const body = `{"name":"ana"}`

	rejected := map[string]string{
		"text/plain":                        "text/plain",
		"application/x-www-form-urlencoded": "application/x-www-form-urlencoded",
		"missing header":                    "",
		"malformed value":                   "application/json; charset",
		"not a media type":                  "///",
	}
	for name, contentType := range rejected {
		t.Run("rejects "+name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			if contentType != "" {
				r.Header.Set("Content-Type", contentType)
			}
			p := payload{Name: "untouched"}

			err := httpx.DecodeJSON(r, &p)

			if !errors.Is(err, apperr.ErrUnsupportedMediaType) {
				t.Errorf("error = %v, want ErrUnsupportedMediaType", err)
			}
			if p.Name != "untouched" {
				t.Errorf("Name = %q, want the target left untouched", p.Name)
			}
		})
	}

	accepted := map[string]string{
		"mixed case":   "Application/JSON",
		"with charset": "application/json; charset=utf-8",
		"exact":        "application/json",
	}
	for name, contentType := range accepted {
		t.Run("accepts "+name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			r.Header.Set("Content-Type", contentType)
			var p payload

			if err := httpx.DecodeJSON(r, &p); err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
			if p.Name != "ana" {
				t.Errorf("Name = %q, want %q", p.Name, "ana")
			}
		})
	}

	t.Run("wrong type with a body over the limit is payload too large", func(t *testing.T) {
		var got error
		handler := httpx.MaxBody(httpx.MaxBodyBytes)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			var p payload
			got = httpx.DecodeJSON(r, &p)
		}))
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("a", 2<<20)))
		req.Header.Set("Content-Type", "text/plain")

		handler.ServeHTTP(httptest.NewRecorder(), req)

		if !errors.Is(got, apperr.ErrPayloadTooLarge) {
			t.Errorf("error = %v, want ErrPayloadTooLarge", got)
		}
	})
}

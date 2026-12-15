package apiclient_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"devkurt/front-end/src/shared/apiclient"
)

func response(status int, body string, headers map[string]string) *http.Response {
	h := http.Header{}
	for k, v := range headers {
		h.Set(k, v)
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestNewAPIErrorDecodesErrorShape(t *testing.T) {
	body := `{"error":{"code":"validation_failed","message":"email is invalid"}}`
	got := apiclient.NewAPIError(response(422, body, nil))

	if got.Status != 422 {
		t.Errorf("Status = %d, want 422", got.Status)
	}
	if got.Code != "validation_failed" {
		t.Errorf("Code = %q, want validation_failed", got.Code)
	}
	if got.Message != "email is invalid" {
		t.Errorf("Message = %q, want %q", got.Message, "email is invalid")
	}
	if got.RetryAfter != 0 {
		t.Errorf("RetryAfter = %d, want 0", got.RetryAfter)
	}
}

func TestNewAPIErrorPlainTextBodyIsUnknown(t *testing.T) {
	got := apiclient.NewAPIError(response(500, "boom", nil))

	if got.Status != 500 || got.Code != "unknown" {
		t.Errorf("got status %d code %q, want 500 unknown", got.Status, got.Code)
	}
}

func TestNewAPIErrorEmptyBodyIsUnknown(t *testing.T) {
	got := apiclient.NewAPIError(response(502, "", nil))

	if got.Status != 502 || got.Code != "unknown" {
		t.Errorf("got status %d code %q, want 502 unknown", got.Status, got.Code)
	}
}

func TestNewAPIErrorOtherJSONShapeIsUnknown(t *testing.T) {
	got := apiclient.NewAPIError(response(400, `{"message":"nope"}`, nil))

	if got.Status != 400 || got.Code != "unknown" {
		t.Errorf("got status %d code %q, want 400 unknown", got.Status, got.Code)
	}
}

func TestNewAPIErrorPartialErrorShapeIsUnknown(t *testing.T) {
	for name, body := range map[string]string{
		"message only": `{"error":{"message":"x"}}`,
		"empty object": `{"error":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			got := apiclient.NewAPIError(response(400, body, nil))

			if got.Status != 400 || got.Code != "unknown" {
				t.Errorf("got status %d code %q, want 400 unknown", got.Status, got.Code)
			}
		})
	}
}

func TestNewAPIErrorReadsRetryAfterSeconds(t *testing.T) {
	body := `{"error":{"code":"rate_limited","message":"slow down"}}`
	got := apiclient.NewAPIError(response(429, body, map[string]string{"Retry-After": "30"}))

	if got.Status != 429 || got.Code != "rate_limited" {
		t.Errorf("got status %d code %q, want 429 rate_limited", got.Status, got.Code)
	}
	if got.RetryAfter != 30 {
		t.Errorf("RetryAfter = %d, want 30", got.RetryAfter)
	}
}

func TestNewAPIErrorDateRetryAfterIsZero(t *testing.T) {
	got := apiclient.NewAPIError(response(429, "", map[string]string{
		"Retry-After": "Wed, 21 Oct 2026 07:28:00 GMT",
	}))

	if got.Status != 429 {
		t.Errorf("Status = %d, want 429", got.Status)
	}
	if got.RetryAfter != 0 {
		t.Errorf("RetryAfter = %d, want 0", got.RetryAfter)
	}
}

func TestAPIErrorErrorMentionsStatusAndCode(t *testing.T) {
	err := &apiclient.APIError{Status: 422, Code: "validation_failed", Message: "email is invalid"}

	msg := err.Error()
	for _, want := range []string{"422", "validation_failed"} {
		if !strings.Contains(msg, want) {
			t.Errorf("Error() = %q, want it to contain %q", msg, want)
		}
	}
}

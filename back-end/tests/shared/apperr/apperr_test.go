package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"devkurt/back-end/src/shared/apperr"
)

func TestNewSetsFields(t *testing.T) {
	err := apperr.New(apperr.KindConflict, "some_code", "some message")

	if err.Kind != apperr.KindConflict {
		t.Errorf("Kind = %v, want %v", err.Kind, apperr.KindConflict)
	}
	if err.Code != "some_code" {
		t.Errorf("Code = %q, want %q", err.Code, "some_code")
	}
	if err.Message != "some message" {
		t.Errorf("Message = %q, want %q", err.Message, "some message")
	}
	if err.Error() != "some message" {
		t.Errorf("Error() = %q, want %q", err.Error(), "some message")
	}
}

func TestErrorsAsFindsWrappedError(t *testing.T) {
	wrapped := fmt.Errorf("service: %w", apperr.ErrPostNotFound)

	var got *apperr.Error
	if !errors.As(wrapped, &got) {
		t.Fatal("errors.As did not find *apperr.Error in wrapped error")
	}
	if got.Code != "post_not_found" {
		t.Errorf("Code = %q, want %q", got.Code, "post_not_found")
	}
	if !errors.Is(wrapped, apperr.ErrPostNotFound) {
		t.Error("errors.Is did not match the sentinel through wrapping")
	}
}

func TestSentinels(t *testing.T) {
	tests := []struct {
		name string
		err  *apperr.Error
		kind apperr.Kind
		code string
	}{
		{"ErrAlreadyExists", apperr.ErrAlreadyExists, apperr.KindConflict, "already_exists"},
		{"ErrInvalidCredentials", apperr.ErrInvalidCredentials, apperr.KindUnauthorized, "invalid_credentials"},
		{"ErrUnauthorized", apperr.ErrUnauthorized, apperr.KindUnauthorized, "unauthorized"},
		{"ErrPostNotFound", apperr.ErrPostNotFound, apperr.KindNotFound, "post_not_found"},
		{"ErrInvalidCursor", apperr.ErrInvalidCursor, apperr.KindBadRequest, "invalid_cursor"},
		{"ErrBadRequest", apperr.ErrBadRequest, apperr.KindBadRequest, "bad_request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Kind != tt.kind {
				t.Errorf("Kind = %v, want %v", tt.err.Kind, tt.kind)
			}
			if tt.err.Code != tt.code {
				t.Errorf("Code = %q, want %q", tt.err.Code, tt.code)
			}
			if tt.err.Message == "" {
				t.Error("Message is empty")
			}
		})
	}
}

func TestValidation(t *testing.T) {
	err := apperr.Validation("email is required")

	if err.Kind != apperr.KindValidation {
		t.Errorf("Kind = %v, want %v", err.Kind, apperr.KindValidation)
	}
	if err.Code != "validation_failed" {
		t.Errorf("Code = %q, want %q", err.Code, "validation_failed")
	}
	if err.Message != "email is required" {
		t.Errorf("Message = %q, want %q", err.Message, "email is required")
	}
}

func TestHTTPHardeningSentinels(t *testing.T) {
	tests := []struct {
		name    string
		err     *apperr.Error
		kind    apperr.Kind
		code    string
		message string
	}{
		{"ErrPayloadTooLarge", apperr.ErrPayloadTooLarge, apperr.KindPayloadTooLarge, "payload_too_large", "request body too large"},
		{"ErrRateLimited", apperr.ErrRateLimited, apperr.KindTooManyRequests, "rate_limited", "too many requests"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Kind != tt.kind {
				t.Errorf("Kind = %v, want %v", tt.err.Kind, tt.kind)
			}
			if tt.err.Code != tt.code {
				t.Errorf("Code = %q, want %q", tt.err.Code, tt.code)
			}
			if tt.err.Message != tt.message {
				t.Errorf("Message = %q, want %q", tt.err.Message, tt.message)
			}
		})
	}

	if apperr.KindPayloadTooLarge == apperr.KindTooManyRequests {
		t.Error("KindPayloadTooLarge and KindTooManyRequests must be distinct")
	}
}

func TestErrUnsupportedMediaTypeFields(t *testing.T) {
	err := apperr.ErrUnsupportedMediaType

	if err.Kind != apperr.KindUnsupportedMediaType {
		t.Errorf("Kind = %v, want %v", err.Kind, apperr.KindUnsupportedMediaType)
	}
	if err.Code != "unsupported_media_type" {
		t.Errorf("Code = %q, want %q", err.Code, "unsupported_media_type")
	}
	if err.Message != "content type must be application/json" {
		t.Errorf("Message = %q, want %q", err.Message, "content type must be application/json")
	}
}

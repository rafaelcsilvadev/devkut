package auth_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/src/shared/apiclient"
	"devkurt/front-end/src/shared/i18n"
)

func apiErr(status int, code string) *apiclient.APIError {
	return &apiclient.APIError{Status: status, Code: code, Message: "SECRET API MESSAGE"}
}

func TestAlertForError_FormErrors(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"409 already_exists", apiErr(409, "already_exists"), 409},
		{"422 validation_failed", apiErr(422, "validation_failed"), 422},
		{"401 invalid_credentials", apiErr(401, "invalid_credentials"), 401},
		{"429", &apiclient.APIError{Status: 429, Code: "rate_limited", RetryAfter: 30}, 429},
		{"wrapped", fmt.Errorf("login: %w", apiErr(409, "already_exists")), 409},
	}
	keys := map[string]string{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			alert, handled := auth.AlertForError(c.err)
			if !handled {
				t.Fatal("handled = false, want true")
			}
			if alert.Status != c.wantStatus {
				t.Errorf("Status = %d, want %d", alert.Status, c.wantStatus)
			}
			if _, ok := i18n.Default()[alert.Key]; !ok {
				t.Errorf("Key %q is not in pt-BR.json", alert.Key)
			}
			if strings.Contains(fmt.Sprint(alert), "SECRET API MESSAGE") {
				t.Errorf("API message leaked into %+v", alert)
			}
			if prev, dup := keys[alert.Key]; dup && c.name != "wrapped" {
				t.Errorf("Key %q reused by %q", alert.Key, prev)
			}
			keys[alert.Key] = c.name
		})
	}
}

func TestAlertForError_RetryAfterIsCarried(t *testing.T) {
	alert, handled := auth.AlertForError(&apiclient.APIError{Status: 429, Code: "rate_limited", RetryAfter: 30})
	if !handled || alert.RetryAfter != 30 {
		t.Errorf("got %+v handled=%v, want RetryAfter 30", alert, handled)
	}
}

func TestAlertForError_RetryAfterZeroUsesNoSecondsKey(t *testing.T) {
	withSecs, _ := auth.AlertForError(&apiclient.APIError{Status: 429, Code: "rate_limited", RetryAfter: 30})
	noSecs, handled := auth.AlertForError(&apiclient.APIError{Status: 429, Code: "rate_limited"})
	if !handled || noSecs.Status != 429 || noSecs.RetryAfter != 0 {
		t.Fatalf("got %+v handled=%v", noSecs, handled)
	}
	if noSecs.Key == withSecs.Key {
		t.Errorf("no-seconds alert reuses key %q", noSecs.Key)
	}
	if _, ok := i18n.Default()[noSecs.Key]; !ok {
		t.Errorf("Key %q is not in pt-BR.json", noSecs.Key)
	}
}

func TestAlertForError_NotHandled(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"unavailable", apiclient.ErrUnavailable},
		{"wrapped unavailable", fmt.Errorf("x: %w", apiclient.ErrUnavailable)},
		{"500", apiErr(500, "internal")},
		{"409 other code", apiErr(409, "conflict")},
		{"401 unauthorized", apiErr(401, "unauthorized")},
		{"plain error", errors.New("boom")},
		{"unknown code (partial shape)", &apiclient.APIError{Status: 409, Code: "unknown"}},
		{"nil", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if alert, handled := auth.AlertForError(c.err); handled {
				t.Errorf("handled = true with %+v, want false", alert)
			}
		})
	}
}

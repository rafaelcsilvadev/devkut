package auth

import (
	"errors"
	"net/http"

	"devkurt/front-end/src/shared/apiclient"
)

// Form-level alert catalog keys.
const (
	AlertKeyTaken                = "auth.alert.taken"
	AlertKeyInvalid              = "auth.alert.invalid"
	AlertKeyCredentials          = "auth.alert.credentials"
	AlertKeyRateLimited          = "auth.alert.rate_limited"
	AlertKeyRateLimitedNoSeconds = "auth.alert.rate_limited_no_seconds"
)

// Alert is a form-level alert: the catalog key to show, the HTTP status to
// answer and, for rate limits, the Retry-After seconds. It never carries the
// API message.
type Alert struct {
	Key        string
	Status     int
	RetryAfter int
}

// AlertForError maps an API error to a form alert. handled is false when the
// error is not a form error and the caller must answer with an error page.
func AlertForError(err error) (alert Alert, handled bool) {
	var apiErr *apiclient.APIError
	if !errors.As(err, &apiErr) {
		return Alert{}, false
	}
	switch {
	case apiErr.Status == http.StatusConflict && apiErr.Code == "already_exists":
		return Alert{Key: AlertKeyTaken, Status: http.StatusConflict}, true
	case apiErr.Status == http.StatusUnprocessableEntity && apiErr.Code == "validation_failed":
		return Alert{Key: AlertKeyInvalid, Status: http.StatusUnprocessableEntity}, true
	case apiErr.Status == http.StatusUnauthorized && apiErr.Code == "invalid_credentials":
		return Alert{Key: AlertKeyCredentials, Status: http.StatusUnauthorized}, true
	case apiErr.Status == http.StatusTooManyRequests:
		key := AlertKeyRateLimited
		if apiErr.RetryAfter == 0 {
			key = AlertKeyRateLimitedNoSeconds
		}
		return Alert{Key: key, Status: http.StatusTooManyRequests, RetryAfter: apiErr.RetryAfter}, true
	}
	return Alert{}, false
}

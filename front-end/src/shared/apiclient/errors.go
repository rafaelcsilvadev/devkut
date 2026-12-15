package apiclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// ErrUnavailable means the API could not be reached or did not answer in time.
var ErrUnavailable = errors.New("api unavailable")

const unknownCode = "unknown"

// APIError is an API answer with status >= 400. Code is "unknown" when the
// body is not the documented error shape. RetryAfter is in seconds and is 0
// when the header is absent or not a number of seconds.
type APIError struct {
	Status     int
	Code       string
	Message    string
	RetryAfter int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api error %d %s: %s", e.Status, e.Code, e.Message)
}

// NewAPIError builds an APIError from an error response. It reads the body but
// does not close it.
func NewAPIError(resp *http.Response) *APIError {
	e := &APIError{Status: resp.StatusCode, Code: unknownCode}

	if body, err := io.ReadAll(resp.Body); err == nil {
		var payload struct {
			Error *struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &payload) == nil && payload.Error != nil && payload.Error.Code != "" {
			e.Code = payload.Error.Code
			e.Message = payload.Error.Message
		}
	}

	if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && secs > 0 {
		e.RetryAfter = secs
	}
	return e
}

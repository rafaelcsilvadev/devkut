// Package httpx holds the JSON and error helpers shared by controllers.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"devkurt/back-end/src/shared/apperr"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

var statusByKind = map[apperr.Kind]int{
	apperr.KindValidation:   http.StatusUnprocessableEntity,
	apperr.KindConflict:     http.StatusConflict,
	apperr.KindUnauthorized: http.StatusUnauthorized,
	apperr.KindNotFound:     http.StatusNotFound,
	apperr.KindBadRequest:   http.StatusBadRequest,
}

// WriteJSON writes v as a JSON response with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write json response", "error", err)
	}
}

// DecodeJSON reads exactly one JSON value from the request body into v.
// Malformed JSON or trailing data returns apperr.ErrBadRequest.
func DecodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		return apperr.ErrBadRequest
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return apperr.ErrBadRequest
	}
	return nil
}

// WriteError maps err to the standard error body. Errors that are not
// *apperr.Error become a generic 500; their detail is only logged.
func WriteError(w http.ResponseWriter, err error) {
	var appErr *apperr.Error
	status, ok := http.StatusInternalServerError, false
	if errors.As(err, &appErr) {
		status, ok = statusByKind[appErr.Kind]
	}
	if !ok {
		slog.Error("unexpected error", "error", err)
		WriteJSON(w, http.StatusInternalServerError, errorBody{errorDetail{
			Code:    "internal_error",
			Message: "internal server error",
		}})
		return
	}
	WriteJSON(w, status, errorBody{errorDetail{Code: appErr.Code, Message: appErr.Message}})
}

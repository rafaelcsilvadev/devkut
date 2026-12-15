// Package apperr defines the application error shared by all layers.
package apperr

// Kind classifies an error so the HTTP layer can map it to a status.
type Kind int

const (
	KindValidation Kind = iota + 1
	KindConflict
	KindUnauthorized
	KindNotFound
	KindBadRequest
	KindInternal
	KindPayloadTooLarge
	KindTooManyRequests
	KindUnsupportedMediaType
)

// Error is an application error with a stable machine-readable Code.
type Error struct {
	Kind    Kind
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// New builds an Error.
func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

// Validation builds a rule-violation error with a caller-provided message.
func Validation(msg string) *Error {
	return New(KindValidation, "validation_failed", msg)
}

var (
	ErrAlreadyExists        = New(KindConflict, "already_exists", "resource already exists")
	ErrInvalidCredentials   = New(KindUnauthorized, "invalid_credentials", "invalid email or password")
	ErrUnauthorized         = New(KindUnauthorized, "unauthorized", "missing or invalid token")
	ErrUserNotFound         = New(KindNotFound, "user_not_found", "user not found")
	ErrPostNotFound         = New(KindNotFound, "post_not_found", "post not found")
	ErrInvalidCursor        = New(KindBadRequest, "invalid_cursor", "invalid cursor")
	ErrBadRequest           = New(KindBadRequest, "bad_request", "malformed request body")
	ErrPayloadTooLarge      = New(KindPayloadTooLarge, "payload_too_large", "request body too large")
	ErrRateLimited          = New(KindTooManyRequests, "rate_limited", "too many requests")
	ErrUnsupportedMediaType = New(KindUnsupportedMediaType, "unsupported_media_type", "content type must be application/json")
)

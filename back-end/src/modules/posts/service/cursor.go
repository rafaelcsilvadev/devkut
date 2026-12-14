// Package service holds the posts business rules.
package service

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/shared/apperr"
)

const (
	cursorSeparator = "|"
	maxCursorLength = 256
)

// EncodeCursor returns the opaque base64url form of "<created_at RFC3339Nano UTC>|<post id>".
func EncodeCursor(c model.FeedCursor) string {
	raw := c.CreatedAt.UTC().Format(time.RFC3339Nano) + cursorSeparator + c.ID.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor parses a cursor built by EncodeCursor. Any malformed input
// returns apperr.ErrInvalidCursor.
func DecodeCursor(s string) (model.FeedCursor, error) {
	if len(s) > maxCursorLength {
		return model.FeedCursor{}, apperr.ErrInvalidCursor
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return model.FeedCursor{}, apperr.ErrInvalidCursor
	}
	ts, id, ok := strings.Cut(string(raw), cursorSeparator)
	if !ok {
		return model.FeedCursor{}, apperr.ErrInvalidCursor
	}
	createdAt, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil || createdAt.UTC().Year() < 1 {
		return model.FeedCursor{}, apperr.ErrInvalidCursor
	}
	postID, err := uuid.Parse(id)
	if err != nil {
		return model.FeedCursor{}, apperr.ErrInvalidCursor
	}
	return model.FeedCursor{CreatedAt: createdAt.UTC(), ID: postID}, nil
}

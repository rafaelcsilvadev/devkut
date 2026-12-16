package feed

import (
	"strings"
	"unicode/utf8"
)

const maxPostRunes = 280

// ValidatePost trims the text and checks the 1 to 280 code point rule.
// It returns the trimmed text and the catalog key of the error, or "" when valid.
func ValidatePost(text string) (string, string) {
	trimmed := strings.TrimSpace(text)
	switch n := utf8.RuneCountInString(trimmed); {
	case n == 0:
		return trimmed, "post.error.empty"
	case n > maxPostRunes:
		return trimmed, "post.error.too_long"
	}
	return trimmed, ""
}

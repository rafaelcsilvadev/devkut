package feed

import "unicode/utf8"

// ComposerVM is the post composer ready to render. Text is the typed text
// verbatim (the view escapes it). ErrorKey and AlertKey are catalog keys, or
// "" when there is nothing to show. Remaining is maxPostRunes minus the code
// points typed, and goes negative past the limit.
type ComposerVM struct {
	Text      string
	ErrorKey  string
	AlertKey  string
	Remaining int
}

// NewComposerVM builds the composer ViewModel from the typed text and the
// catalog keys of the field error and the alert.
func NewComposerVM(text, errorKey, alertKey string) ComposerVM {
	return ComposerVM{
		Text:      text,
		ErrorKey:  errorKey,
		AlertKey:  alertKey,
		Remaining: maxPostRunes - utf8.RuneCountInString(text),
	}
}

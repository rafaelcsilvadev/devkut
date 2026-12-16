package feed_test

import (
	"strings"
	"testing"

	"devkurt/front-end/src/modules/feed"
)

func TestValidatePost_EmptyAndBlankReturnEmptyError(t *testing.T) {
	for name, in := range map[string]string{
		"empty":    "",
		"spaces":   "   ",
		"tabs":     "\t\t",
		"newlines": "\n\r\n",
		"mixed":    " \t\n ",
	} {
		t.Run(name, func(t *testing.T) {
			_, errKey := feed.ValidatePost(in)
			if errKey != "post.error.empty" {
				t.Fatalf("ValidatePost(%q) error = %q, want post.error.empty", in, errKey)
			}
		})
	}
}

func TestValidatePost_BoundariesCountCodePoints(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantErr string
	}{
		{"1 code point passes", "a", ""},
		{"280 code points pass", strings.Repeat("a", 280), ""},
		{"281 code points fail", strings.Repeat("a", 281), "post.error.too_long"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, errKey := feed.ValidatePost(c.in)
			if errKey != c.wantErr {
				t.Fatalf("error = %q, want %q", errKey, c.wantErr)
			}
		})
	}
}

func TestValidatePost_CountsRunesNotBytes(t *testing.T) {
	in := strings.Repeat("é👍", 140) // 280 runes, 840 bytes
	got, errKey := feed.ValidatePost(in)
	if errKey != "" {
		t.Fatalf("280-rune text error = %q, want none", errKey)
	}
	if got != in {
		t.Fatalf("trimmed text changed a text without outer whitespace")
	}

	_, errKey = feed.ValidatePost(in + "👍")
	if errKey != "post.error.too_long" {
		t.Fatalf("281-rune text error = %q, want post.error.too_long", errKey)
	}
}

func TestValidatePost_ReturnsTrimmedText(t *testing.T) {
	got, errKey := feed.ValidatePost("  \n hello \t ")
	if errKey != "" {
		t.Fatalf("error = %q, want none", errKey)
	}
	if got != "hello" {
		t.Fatalf("trimmed = %q, want %q", got, "hello")
	}
}

func TestValidatePost_KeepsInnerLineBreaksAndTabs(t *testing.T) {
	got, errKey := feed.ValidatePost(" line1\n\tline2 ")
	if errKey != "" {
		t.Fatalf("error = %q, want none", errKey)
	}
	if got != "line1\n\tline2" {
		t.Fatalf("trimmed = %q, want %q", got, "line1\n\tline2")
	}
}

func TestValidatePost_CountIsAfterTrim(t *testing.T) {
	in := strings.Repeat("a", 280) + "   \n"
	got, errKey := feed.ValidatePost(in)
	if errKey != "" {
		t.Fatalf("280 code points plus trailing spaces error = %q, want none", errKey)
	}
	if got != strings.Repeat("a", 280) {
		t.Fatalf("trimmed length = %d, want 280", len(got))
	}
}

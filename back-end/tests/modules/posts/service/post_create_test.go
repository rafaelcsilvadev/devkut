package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/posts/service"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/tests/modules/posts/fakes"
)

var postNow = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

func newPostService(t *testing.T) (*service.PostService, *fakes.PostRepository, uuid.UUID) {
	t.Helper()
	repo := fakes.NewPostRepository()
	author := uuid.New()
	repo.SeedUser(author, "alice")
	return service.NewPostService(repo, func() time.Time { return postNow }), repo, author
}

func assertValidationFailed(t *testing.T, err error) {
	t.Helper()
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindValidation || appErr.Code != "validation_failed" {
		t.Fatalf("want validation_failed, got %v", err)
	}
}

func assertNothingCreated(t *testing.T, repo *fakes.PostRepository, viewer uuid.UUID) {
	t.Helper()
	posts, err := repo.Feed(context.Background(), viewer, nil, 10)
	if err != nil {
		t.Fatalf("feed: %v", err)
	}
	if len(posts) != 0 {
		t.Fatalf("want no posts stored, got %d", len(posts))
	}
}

// POST-01
func TestCreateReturnsViewWithZeroLikes(t *testing.T) {
	svc, repo, author := newPostService(t)

	view, err := svc.Create(context.Background(), author, "hello")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if view.ID == uuid.Nil || view.ID.Version() != 7 {
		t.Fatalf("want a UUIDv7 id, got %s", view.ID)
	}
	if view.Text != "hello" {
		t.Fatalf("text = %q", view.Text)
	}
	if view.Author.ID != author || view.Author.Username != "alice" {
		t.Fatalf("author = %+v", view.Author)
	}
	if !view.CreatedAt.Equal(postNow) {
		t.Fatalf("created_at = %v, want %v", view.CreatedAt, postNow)
	}
	if view.LikeCount != 0 || view.LikedByMe {
		t.Fatalf("like data = %d/%v, want 0/false", view.LikeCount, view.LikedByMe)
	}
	stored, err := repo.GetView(context.Background(), view.ID, author)
	if err != nil || stored.Text != "hello" {
		t.Fatalf("post not stored: %+v, %v", stored, err)
	}
}

// POST-01
func TestCreateAcceptsBoundaryLengths(t *testing.T) {
	for name, text := range map[string]string{
		"one char":    "a",
		"280 chars":   strings.Repeat("a", 280),
		"280 emoji":   strings.Repeat("😀", 280),
		"280 accents": strings.Repeat("é", 280),
	} {
		t.Run(name, func(t *testing.T) {
			svc, _, author := newPostService(t)
			view, err := svc.Create(context.Background(), author, text)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if view.Text != text {
				t.Fatalf("text changed")
			}
		})
	}
}

// POST-01
func TestCreateTrimsSurroundingWhitespace(t *testing.T) {
	svc, _, author := newPostService(t)
	view, err := svc.Create(context.Background(), author, "  \n hello world \t ")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if view.Text != "hello world" {
		t.Fatalf("text = %q, want trimmed", view.Text)
	}
}

// POST-01: the limit applies after trimming.
func TestCreateCountsLengthAfterTrimming(t *testing.T) {
	svc, _, author := newPostService(t)
	text := "  " + strings.Repeat("a", 280) + "  "
	if _, err := svc.Create(context.Background(), author, text); err != nil {
		t.Fatalf("280 chars plus padding must pass: %v", err)
	}
}

// POST-02
func TestCreateRejectsInvalidText(t *testing.T) {
	for name, text := range map[string]string{
		"empty":           "",
		"whitespace only": " \n\t  ",
		"281 chars":       strings.Repeat("a", 281),
		"281 emoji":       strings.Repeat("😀", 281),
	} {
		t.Run(name, func(t *testing.T) {
			svc, repo, author := newPostService(t)
			_, err := svc.Create(context.Background(), author, text)
			assertValidationFailed(t, err)
			assertNothingCreated(t, repo, author)
		})
	}
}

// INP-01, INP-02: text the database cannot store or that spoofs
// display is a 422 and nothing is stored.
func TestCreateRejectsUnsafeCharacters(t *testing.T) {
	cases := map[string]string{
		"NUL":                 "a\x00b",
		"U+0001":              "a\u0001b",
		"U+007F":              "a\u007fb",
		"U+0085":              "a\u0085b",
		"whitespace plus NUL": "  \x00  ",
		"U+202A":              "a‪b",
		"U+202B":              "a‫b",
		"U+202C":              "a‬b",
		"U+202D":              "a‭b",
		"U+202E":              "a‮b",
		"U+2066":              "a⁦b",
		"U+2067":              "a⁧b",
		"U+2068":              "a⁨b",
		"U+2069":              "a⁩b",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			svc, repo, author := newPostService(t)

			_, err := svc.Create(context.Background(), author, text)

			assertValidationFailed(t, err)
			assertNothingCreated(t, repo, author)
		})
	}
}

// INP-03: tab, LF and CRLF are the only controls allowed, stored unchanged.
func TestCreateAcceptsTabAndNewlines(t *testing.T) {
	svc, _, author := newPostService(t)
	text := "line1\tcol\nline2\r\nline3"

	view, err := svc.Create(context.Background(), author, text)

	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if view.Text != text {
		t.Fatalf("text = %q, want %q", view.Text, text)
	}
}

// INP-02: ZWJ and variation selectors are never inspected, so emoji pass.
func TestCreateAcceptsEmojiSequences(t *testing.T) {
	svc, _, author := newPostService(t)
	text := "👨‍👩‍👧 ❤️"

	view, err := svc.Create(context.Background(), author, text)

	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if view.Text != text {
		t.Fatalf("text = %q, want %q", view.Text, text)
	}
}

func assertValidationMessage(t *testing.T, err error, want string) {
	t.Helper()
	assertValidationFailed(t, err)
	var appErr *apperr.Error
	errors.As(err, &appErr)
	if appErr.Message != want {
		t.Fatalf("message = %q, want %q", appErr.Message, want)
	}
}

// QAH-05: U+FFFD (what bad UTF-8 decodes to) is refused, nothing stored.
func TestCreateRejectsReplacementCharacter(t *testing.T) {
	cases := map[string]string{
		"alone":            "\uFFFD",
		"among letters":    "ab\uFFFDcd",
		"from bad byte":    string([]rune{0xFFFD}),
		"from raw invalid": string([]rune(string([]byte{'a', 0xff, 'b'}))),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			svc, repo, author := newPostService(t)

			_, err := svc.Create(context.Background(), author, text)

			assertValidationMessage(t, err, "text contains invalid characters")
			assertNothingCreated(t, repo, author)
		})
	}
}

// QAH-06: text with no visible rune is refused, nothing stored.
func TestCreateRejectsTextWithoutVisibleCharacter(t *testing.T) {
	cases := map[string]string{
		"zero width spaces": "\u200b\u200b",
		"BOM":               "\ufeff",
		"ZWJ only":          "\u200d",
		"mixed format":      " \u200b\u200d\ufeff ",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			svc, repo, author := newPostService(t)

			_, err := svc.Create(context.Background(), author, text)

			assertValidationMessage(t, err, "text must contain a visible character")
			assertNothingCreated(t, repo, author)
		})
	}
}

// QAH-06: one visible rune is enough, even among format characters.
func TestCreateAcceptsVisibleCharacterWithFormatCharacters(t *testing.T) {
	cases := map[string]string{
		"emoji ZWJ sequence":    "👨\u200d👩\u200d👧",
		"letter then ZWSP":      "a\u200b",
		"visible then 279 ZWSP": "a" + strings.Repeat("\u200b", 279),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			svc, _, author := newPostService(t)

			view, err := svc.Create(context.Background(), author, text)

			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if view.Text != text {
				t.Fatalf("text changed")
			}
		})
	}
}

// QAH-06: 281 visible characters keep the existing length message.
func TestCreateKeepsLengthMessageFor281VisibleCharacters(t *testing.T) {
	svc, _, author := newPostService(t)

	_, err := svc.Create(context.Background(), author, strings.Repeat("a", 281))

	assertValidationMessage(t, err, "text must have 1 to 280 characters")
}

// QAH-06: empty and control-only text keep their old messages.
func TestCreateKeepsOldMessagesForEmptyAndControlText(t *testing.T) {
	svc, _, author := newPostService(t)

	_, err := svc.Create(context.Background(), author, "   ")
	assertValidationMessage(t, err, "text must have 1 to 280 characters")

	_, err = svc.Create(context.Background(), author, "a\x00b")
	assertValidationMessage(t, err, "text contains invalid characters")
}

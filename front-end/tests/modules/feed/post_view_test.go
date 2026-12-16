package feed_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/tests/testutil"
)

func samplePost() feed.PostVM {
	return feed.PostVM{
		Initial:   "R",
		Username:  "rafa",
		Text:      "hello",
		DateTime:  "2026-12-16T11:57:00Z",
		TimeKey:   "feed.time.minutes",
		TimeN:     3,
		LikeCount: 7,
	}
}

func renderPost(t *testing.T, ctx context.Context, vm feed.PostVM) *html.Node {
	t.Helper()
	return testutil.RenderDoc(t, ctx, feed.PostCard(vm))
}

func TestPost_StructureMatchesTheMock(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	articles := testutil.FindAll(doc, testutil.Tag("article"))
	if len(articles) != 1 {
		t.Fatalf("article count = %d, want 1", len(articles))
	}
	article := articles[0]
	for _, class := range []string{"card", "post"} {
		if !testutil.HasClass(article, class) {
			t.Errorf("article lost class %q", class)
		}
	}
	for _, class := range []string{"avatar", "post__head", "post__author", "post__time", "post__text", "like"} {
		if testutil.Find(article, testutil.Class(class)) == nil {
			t.Errorf("no element with class %q inside the article", class)
		}
	}
}

func TestPost_AvatarShowsTheInitialAndIsHiddenFromAssistiveTech(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	avatar := testutil.Find(doc, testutil.Class("avatar"))
	if hidden, _ := testutil.Attr(avatar, "aria-hidden"); hidden != "true" {
		t.Errorf("avatar aria-hidden = %q, want true", hidden)
	}
	if got := strings.TrimSpace(testutil.TextContent(avatar)); got != "R" {
		t.Errorf("avatar text = %q, want R", got)
	}
}

func TestPost_HeartIconIsHiddenFromAssistiveTech(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	svgs := testutil.FindAll(doc, testutil.Tag("svg"))
	if len(svgs) == 0 {
		t.Fatal("no svg heart icon")
	}
	for _, svg := range svgs {
		if hidden, _ := testutil.Attr(svg, "aria-hidden"); hidden != "true" {
			t.Errorf("svg aria-hidden = %q, want true", hidden)
		}
	}
}

func TestPost_AuthorShowsTheUsername(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	author := testutil.Find(doc, testutil.Class("post__author"))
	if got := testutil.TextContent(author); got != "rafa" {
		t.Errorf("author text = %q, want rafa", got)
	}
}

func TestPost_TimeCarriesTheOriginalTimestampAndTheRelativeText(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*feed.PostVM)
		want string
	}{
		{"now", func(p *feed.PostVM) { p.TimeKey, p.TimeN = "feed.time.now", 0 }, "agora"},
		{"minutes", func(p *feed.PostVM) {}, "há 3 min"},
		{"hours", func(p *feed.PostVM) { p.TimeKey, p.TimeN = "feed.time.hours", 23 }, "há 23 h"},
		{"date", func(p *feed.PostVM) { p.TimeKey, p.TimeN, p.TimeDate = "", 0, "16/12/2026" }, "16/12/2026"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vm := samplePost()
			tc.mut(&vm)
			doc := renderPost(t, context.Background(), vm)

			tm := testutil.Find(doc, testutil.Tag("time"))
			if tm == nil {
				t.Fatal("no <time> element")
			}
			if dt, _ := testutil.Attr(tm, "datetime"); dt != "2026-12-16T11:57:00Z" {
				t.Errorf("datetime = %q, want the original timestamp", dt)
			}
			if got := testutil.TextContent(tm); got != tc.want {
				t.Errorf("time text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPost_LikeCountIsReadOnlyTextWithAHiddenCatalogLabel(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	doc := renderPost(t, ctx, samplePost())

	like := testutil.Find(doc, testutil.Class("like"))
	count := testutil.Find(like, testutil.Class("like__count"))
	if got := testutil.TextContent(count); got != "7" {
		t.Errorf("like count text = %q, want 7", got)
	}
	label := testutil.Find(like, testutil.Class("sr-only"))
	if label == nil {
		t.Fatal("no visually hidden like label")
	}
	if got := testutil.TextContent(label); got != testutil.Sentinel+"feed.likes_label"+testutil.Sentinel {
		t.Errorf("like label = %q, want the feed.likes_label catalog text", got)
	}
}

func TestPost_HasNoLikeControl(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	for _, tag := range []string{"button", "form", "input"} {
		if n := len(testutil.FindAll(doc, testutil.Tag(tag))); n != 0 {
			t.Errorf("<%s> count = %d, want 0", tag, n)
		}
	}
	pressed := testutil.Find(doc, func(n *html.Node) bool {
		_, ok := testutil.Attr(n, "aria-pressed")
		return ok
	})
	if pressed != nil {
		t.Error("aria-pressed is present, want none")
	}
}

func TestPost_EscapesUsernameAndText(t *testing.T) {
	vm := samplePost()
	vm.Username = "<script>alert(1)</script>"
	vm.Text = "<b>bold</b> & more"
	doc := renderPost(t, context.Background(), vm)

	if n := len(testutil.FindAll(doc, testutil.Tag("script"))); n != 0 {
		t.Errorf("script count = %d, want 0", n)
	}
	if n := len(testutil.FindAll(doc, testutil.Tag("b"))); n != 0 {
		t.Errorf("<b> count = %d, want 0", n)
	}
	author := testutil.Find(doc, testutil.Class("post__author"))
	if got := testutil.TextContent(author); got != vm.Username {
		t.Errorf("author text = %q, want %q", got, vm.Username)
	}
	text := testutil.Find(doc, testutil.Class("post__text"))
	if got := testutil.TextContent(text); got != vm.Text {
		t.Errorf("post text = %q, want %q", got, vm.Text)
	}
}

func TestPost_KeepsLineBreaksInTheText(t *testing.T) {
	vm := samplePost()
	vm.Text = "line one\nline two"
	doc := renderPost(t, context.Background(), vm)

	text := testutil.Find(doc, testutil.Class("post__text"))
	if got := testutil.TextContent(text); got != "line one\nline two" {
		t.Errorf("post text = %q, want the newline kept", got)
	}
}

package feed_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/tests/testutil"
)

const samplePostID = "7b0c1c52-0000-4000-8000-000000000001"

func samplePost() feed.PostVM {
	return feed.PostVM{
		ID:       samplePostID,
		Like:     likes.NewButtonVM(samplePostID, false, 7),
		Initial:  "R",
		Username: "rafa",
		Text:     "hello",
		DateTime: "2026-12-16T11:57:00Z",
		TimeKey:  "feed.time.minutes",
		TimeN:    3,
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

func TestPost_ArticleCarriesThePostAnchor(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	article := testutil.Find(doc, testutil.Tag("article"))
	if got, _ := testutil.Attr(article, "id"); got != "post-"+samplePostID {
		t.Errorf("article id = %q, want post-%s", got, samplePostID)
	}
}

func TestPost_HoldsTheLikeFormWithTheCountAndAnEmptyAlert(t *testing.T) {
	doc := renderPost(t, testutil.SentinelContext(context.Background()), samplePost())

	article := testutil.Find(doc, testutil.Tag("article"))
	form := testutil.Find(article, testutil.Tag("form"))
	if form == nil {
		t.Fatal("no like form inside the article")
	}
	if got, _ := testutil.Attr(form, "id"); got != "like-"+samplePostID {
		t.Errorf("form id = %q, want like-%s", got, samplePostID)
	}
	if got, _ := testutil.Attr(form, "action"); got != "/posts/"+samplePostID+"/like" {
		t.Errorf("form action = %q, want the like path", got)
	}
	btn := testutil.Find(form, testutil.Tag("button"))
	if !testutil.HasClass(btn, "like") {
		t.Error("button lost class like")
	}
	if got, _ := testutil.Attr(btn, "aria-pressed"); got != "false" {
		t.Errorf("aria-pressed = %q, want false", got)
	}
	if got := testutil.TextContent(testutil.Find(btn, testutil.Class("like__count"))); got != "7" {
		t.Errorf("like count text = %q, want 7", got)
	}
	alert := testutil.Find(form, func(n *html.Node) bool {
		role, _ := testutil.Attr(n, "role")
		return role == "alert"
	})
	if alert == nil || strings.TrimSpace(testutil.TextContent(alert)) != "" {
		t.Errorf("alert slot = %v, want an empty role=alert element", alert)
	}
}

func TestPost_LikedPostPostsToUnlikeAndIsPressed(t *testing.T) {
	vm := samplePost()
	vm.Like = likes.NewButtonVM(samplePostID, true, 8)
	doc := renderPost(t, context.Background(), vm)

	form := testutil.Find(doc, testutil.Tag("form"))
	if got, _ := testutil.Attr(form, "action"); got != "/posts/"+samplePostID+"/unlike" {
		t.Errorf("form action = %q, want the unlike path", got)
	}
	btn := testutil.Find(form, testutil.Tag("button"))
	if got, _ := testutil.Attr(btn, "aria-pressed"); got != "true" {
		t.Errorf("aria-pressed = %q, want true", got)
	}
	if got := testutil.TextContent(testutil.Find(btn, testutil.Class("like__count"))); got != "8" {
		t.Errorf("like count text = %q, want 8", got)
	}
}

func TestPost_NoReadOnlyLikeSpanRemains(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	for _, n := range testutil.FindAll(doc, testutil.Class("like")) {
		if n.Data == "span" {
			t.Error("read-only span.like is still rendered")
		}
	}
	if n := len(testutil.FindAll(doc, testutil.Class("like__count"))); n != 1 {
		t.Errorf("like__count count = %d, want 1", n)
	}
}

func TestPost_IDWithMarkupIsNotInterpretedAsHTML(t *testing.T) {
	vm := samplePost()
	vm.ID = `x"><script>alert(1)</script>`
	vm.Like = likes.NewButtonVM(vm.ID, false, 1)
	doc := renderPost(t, context.Background(), vm)

	if n := len(testutil.FindAll(doc, testutil.Tag("script"))); n != 0 {
		t.Errorf("script count = %d, want 0", n)
	}
	article := testutil.Find(doc, testutil.Tag("article"))
	if got, _ := testutil.Attr(article, "id"); got != "post-"+vm.ID {
		t.Errorf("article id = %q, want the id kept as text", got)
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

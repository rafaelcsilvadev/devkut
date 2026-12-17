package feed_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/tests/testutil"
)

func newlyPublished() feed.PostVM {
	return feed.PostVM{
		ID:       "created-1",
		Like:     likes.NewButtonVM("created-1", false, 0),
		Initial:  "R",
		Username: "rafa",
		Text:     "first post",
		DateTime: "2026-12-16T12:00:00Z",
		TimeKey:  "feed.time.now",
	}
}

// bodyChildren returns the top-level elements of the rendered fragment, in
// document order.
func bodyChildren(t *testing.T, post feed.PostVM) []*html.Node {
	t.Helper()
	doc := testutil.RenderDoc(t, context.Background(), feed.CreatedFragment(post))
	body := testutil.Find(doc, testutil.Tag("body"))
	var out []*html.Node
	for c := body.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			out = append(out, c)
		}
	}
	return out
}

func TestCreatedFragment_FirstElementIsTheNewPostCard(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.CreatedFragment(newlyPublished()))
	kids := bodyChildren(t, newlyPublished())

	if len(kids) == 0 || kids[0].Data != "article" {
		t.Fatalf("first element = %v, want article", kids)
	}
	article := kids[0]
	if got := testutil.TextContent(testutil.Find(article, testutil.Class("avatar"))); got != "R" {
		t.Errorf("avatar = %q, want R", got)
	}
	if got := testutil.TextContent(testutil.Find(article, testutil.Class("post__author"))); got != "rafa" {
		t.Errorf("username = %q, want rafa", got)
	}
	if got := testutil.TextContent(testutil.Find(article, testutil.Class("post__time"))); got != "agora" {
		t.Errorf("time = %q, want agora", got)
	}
	if got := testutil.TextContent(testutil.Find(article, testutil.Class("post__text"))); got != "first post" {
		t.Errorf("text = %q, want first post", got)
	}
	if got := testutil.TextContent(testutil.Find(article, testutil.Class("like__count"))); got != "0" {
		t.Errorf("like count = %q, want 0", got)
	}
	if got, _ := testutil.Attr(article, "id"); got != "post-created-1" {
		t.Errorf("article id = %q, want post-created-1", got)
	}
	form := testutil.Find(article, testutil.Tag("form"))
	if form == nil {
		t.Fatal("created card has no like form")
	}
	if got, _ := testutil.Attr(form, "action"); got != "/posts/created-1/like" {
		t.Errorf("form action = %q, want /posts/created-1/like", got)
	}
	if got, _ := testutil.Attr(testutil.Find(form, testutil.Tag("button")), "aria-pressed"); got != "false" {
		t.Errorf("aria-pressed = %q, want false", got)
	}
	for _, banned := range []string{"html", "head", "main", "title"} {
		if testutil.Find(testutil.Find(doc, testutil.Tag("body")), testutil.Tag(banned)) != nil {
			t.Errorf("fragment contains <%s>", banned)
		}
	}
}

func TestCreatedFragment_ResetsTheComposerOutOfBand(t *testing.T) {
	kids := bodyChildren(t, newlyPublished())

	if len(kids) < 2 {
		t.Fatalf("elements = %d, want at least 2", len(kids))
	}
	composer := kids[1]
	if id, _ := testutil.Attr(composer, "id"); id != "composer" {
		t.Fatalf("second element id = %q, want composer", id)
	}
	if oob, _ := testutil.Attr(composer, "hx-swap-oob"); oob != "outerHTML" {
		t.Errorf("composer hx-swap-oob = %q, want outerHTML", oob)
	}
	textarea := testutil.Find(composer, testutil.Tag("textarea"))
	if got := testutil.TextContent(textarea); got != "" {
		t.Errorf("textarea text = %q, want empty", got)
	}
	if _, invalid := testutil.Attr(textarea, "aria-invalid"); invalid {
		t.Error("textarea is aria-invalid, want no error")
	}
	if got := testutil.TextContent(testutil.Find(composer, testutil.Class("counter"))); got != "280" {
		t.Errorf("counter = %q, want 280", got)
	}
	if testutil.Find(composer, func(n *html.Node) bool { r, _ := testutil.Attr(n, "role"); return r == "alert" }) != nil {
		t.Error("composer holds an alert, want none")
	}
}

func TestCreatedFragment_DeletesTheEmptyMessageOutOfBand(t *testing.T) {
	kids := bodyChildren(t, newlyPublished())

	if len(kids) < 3 {
		t.Fatalf("elements = %d, want at least 3", len(kids))
	}
	empty := kids[2]
	if id, _ := testutil.Attr(empty, "id"); id != "feed-empty" {
		t.Errorf("third element id = %q, want feed-empty", id)
	}
	if oob, _ := testutil.Attr(empty, "hx-swap-oob"); oob != "delete" {
		t.Errorf("feed-empty hx-swap-oob = %q, want delete", oob)
	}
}

func TestCreatedFragment_EscapesTheTextAndKeepsLineBreaks(t *testing.T) {
	post := newlyPublished()
	post.Text = "<script>alert(1)</script>\nsecond line"
	var buf bytes.Buffer
	if err := feed.CreatedFragment(post).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	raw := buf.String()

	if strings.Contains(raw, "<script") {
		t.Errorf("fragment holds a raw <script>: %s", raw)
	}
	if !strings.Contains(raw, "&lt;script&gt;alert(1)&lt;/script&gt;\nsecond line") {
		t.Errorf("escaped text with its line break not found: %s", raw)
	}
	article := bodyChildren(t, post)[0]
	if got := testutil.TextContent(testutil.Find(article, testutil.Class("post__text"))); got != post.Text {
		t.Errorf("post text = %q, want %q", got, post.Text)
	}
}

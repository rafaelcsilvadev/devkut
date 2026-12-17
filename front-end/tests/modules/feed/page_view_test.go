package feed_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/tests/testutil"
)

func pageVM(names ...string) feed.ViewModel {
	return feed.ViewModel{Posts: fragmentPosts(names...), LoadMoreHref: moreHref}
}

func renderPage(t *testing.T, ctx context.Context, vm feed.ViewModel) *html.Node {
	t.Helper()
	return testutil.RenderDoc(t, ctx, feed.FeedPage(vm))
}

func listOf(t *testing.T, doc *html.Node) *html.Node {
	t.Helper()
	list := testutil.Find(doc, func(n *html.Node) bool {
		_, ok := testutil.Attr(n, "aria-label")
		return ok && len(testutil.FindAll(n, testutil.Tag("article"))) > 0
	})
	if list == nil {
		t.Fatal("no labelled element holds the articles")
	}
	return list
}

func TestPage_TopbarHoldsOneLogoutForm(t *testing.T) {
	doc := renderPage(t, context.Background(), pageVM("ana"))

	topbar := testutil.Find(doc, testutil.Class("topbar"))
	if topbar == nil {
		t.Fatal("no topbar: page is not in the signed-in layout")
	}
	forms := testutil.FindAll(topbar, testutil.Tag("form"))
	if len(forms) != 1 {
		t.Fatalf("topbar form count = %d, want 1", len(forms))
	}
	if method, _ := testutil.Attr(forms[0], "method"); method != "post" {
		t.Errorf("logout form method = %q, want post", method)
	}
	if action, _ := testutil.Attr(forms[0], "action"); action != "/logout" {
		t.Errorf("logout form action = %q, want /logout", action)
	}
	if n := len(testutil.FindAll(doc, testutil.Tag("form"))); n != 3 {
		t.Errorf("page form count = %d, want 3 (the logout form, the composer and the like form of the one post)", n)
	}
}

func TestPage_TitleIsTheCatalogTitlePlusTheBrand(t *testing.T) {
	doc := renderPage(t, testutil.SentinelContext(context.Background()), pageVM("ana"))

	title := testutil.TextContent(testutil.Find(doc, testutil.Tag("title")))
	want := testutil.Sentinel + "feed.title" + testutil.Sentinel + " · " + testutil.Brand
	if title != want {
		t.Errorf("title = %q, want %q", title, want)
	}
}

func TestPage_PostsSitInOneLabelledElementInApiOrder(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	doc := renderPage(t, ctx, pageVM("ana", "bia", "caio"))

	list := listOf(t, doc)
	if label, _ := testutil.Attr(list, "aria-label"); label != testutil.Sentinel+"feed.list_label"+testutil.Sentinel {
		t.Errorf("list aria-label = %q, want the feed.list_label catalog text", label)
	}
	if got := len(testutil.FindAll(doc, testutil.Tag("article"))); got != 3 {
		t.Fatalf("page article count = %d, want 3", got)
	}
	articles := testutil.FindAll(list, testutil.Tag("article"))
	if len(articles) != 3 {
		t.Fatalf("articles inside the list = %d, want 3", len(articles))
	}
	for i, want := range []string{"ana", "bia", "caio"} {
		author := testutil.Find(articles[i], testutil.Class("post__author"))
		if got := testutil.TextContent(author); got != want {
			t.Errorf("article %d author = %q, want %q", i, got, want)
		}
	}
}

func TestPage_LoadMoreComesAfterTheList(t *testing.T) {
	doc := renderPage(t, context.Background(), pageVM("ana", "bia"))

	list := listOf(t, doc)
	more := testutil.Find(doc, func(n *html.Node) bool {
		id, _ := testutil.Attr(n, "id")
		return id == "load-more"
	})
	if more == nil {
		t.Fatal("no load-more control")
	}
	for p := more.Parent; p != nil; p = p.Parent {
		if p == list {
			t.Fatal("load-more control sits inside the list element")
		}
	}
	var order []string
	testutil.Walk(doc, func(n *html.Node) {
		if n == list {
			order = append(order, "list")
		}
		if n == more {
			order = append(order, "more")
		}
	})
	if strings.Join(order, ",") != "list,more" {
		t.Errorf("document order = %v, want list then more", order)
	}
}

func TestPage_FirstPageCardsDoNotTakeFocus(t *testing.T) {
	doc := renderPage(t, context.Background(), pageVM("ana", "bia"))

	for i, a := range testutil.FindAll(doc, testutil.Tag("article")) {
		if _, ok := testutil.Attr(a, "autofocus"); ok {
			t.Errorf("article %d has autofocus on the full page", i)
		}
		if _, ok := testutil.Attr(a, "tabindex"); ok {
			t.Errorf("article %d has tabindex on the full page", i)
		}
	}
}

func TestPage_EmptyStateShowsTheMessageInsideFeedAndNoControl(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	doc := renderPage(t, ctx, feed.ViewModel{Empty: true})

	section := byID(doc, "feed")
	if section == nil || section.Data != "section" {
		t.Fatal("empty feed page has no <section id=\"feed\">")
	}
	empty := byID(section, "feed-empty")
	if empty == nil || empty.Data != "p" {
		t.Fatal("<section id=\"feed\"> holds no <p id=\"feed-empty\">")
	}
	if got := testutil.TextContent(empty); got != testutil.Sentinel+"feed.empty"+testutil.Sentinel {
		t.Errorf("feed-empty text = %q, want the feed.empty catalog message", got)
	}
	if n := len(testutil.FindAll(doc, testutil.Tag("article"))); n != 0 {
		t.Errorf("article count = %d, want 0", n)
	}
	if byID(doc, "load-more") != nil {
		t.Error("empty state renders the load-more control")
	}
}

func TestPage_NonEmptyFeedHoldsTheCardsAndNoEmptyElement(t *testing.T) {
	doc := renderPage(t, context.Background(), pageVM("ana", "bia"))

	section := byID(doc, "feed")
	if section == nil {
		t.Fatal("no element with id feed")
	}
	if got := len(testutil.FindAll(section, testutil.Tag("article"))); got != 2 {
		t.Errorf("articles inside #feed = %d, want 2", got)
	}
	if byID(doc, "feed-empty") != nil {
		t.Error("non-empty feed renders #feed-empty")
	}
}

func TestPage_ZeroPostsWithACursorStillHasAnEmptyFeedSection(t *testing.T) {
	doc := renderPage(t, context.Background(), feed.ViewModel{LoadMoreHref: moreHref})

	section := byID(doc, "feed")
	if section == nil {
		t.Fatal("zero posts with a cursor lost #feed")
	}
	if byID(section, "feed-empty") != nil {
		t.Error("zero posts with a cursor renders #feed-empty")
	}
}

func TestPage_ComposerSitsBeforeTheFeed(t *testing.T) {
	doc := renderPage(t, context.Background(), pageVM("ana"))

	composer := byID(doc, "composer")
	if composer == nil {
		t.Fatal("feed page has no composer")
	}
	if composer.Data != "form" {
		t.Errorf("composer element = <%s>, want <form>", composer.Data)
	}
	feedSection := byID(doc, "feed")
	var order []string
	testutil.Walk(doc, func(n *html.Node) {
		if n == composer {
			order = append(order, "composer")
		}
		if n == feedSection {
			order = append(order, "feed")
		}
	})
	if strings.Join(order, ",") != "composer,feed" {
		t.Errorf("document order = %v, want composer then feed", order)
	}
	for p := feedSection.Parent; p != nil; p = p.Parent {
		if p == composer {
			t.Fatal("#feed sits inside the composer")
		}
	}
}

func byID(root *html.Node, id string) *html.Node {
	return testutil.Find(root, func(n *html.Node) bool {
		got, _ := testutil.Attr(n, "id")
		return got == id
	})
}

func TestPage_NonEmptyStateHasNoEmptyMessage(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	doc := renderPage(t, ctx, pageVM("ana"))

	if strings.Contains(testutil.TextContent(doc), "feed.empty") {
		t.Error("non-empty page renders the empty message")
	}
}

func TestPage_ZeroPostsWithACursorIsNotTheEmptyState(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	doc := renderPage(t, ctx, feed.ViewModel{LoadMoreHref: moreHref})

	if strings.Contains(testutil.TextContent(doc), "feed.empty") {
		t.Error("zero posts with a cursor renders the empty message")
	}
	if load := testutil.Find(doc, func(n *html.Node) bool {
		id, _ := testutil.Attr(n, "id")
		return id == "load-more"
	}); load == nil {
		t.Error("zero posts with a cursor lost the load-more control")
	}
}

func TestPage_TabOrderIsSkipLinkThenLogoutThenComposerThenLoadMore(t *testing.T) {
	doc := renderPage(t, context.Background(), pageVM("ana", "bia"))

	focusable := testutil.FindAll(doc, func(n *html.Node) bool {
		switch n.Data {
		case "a":
			_, ok := testutil.Attr(n, "href")
			return ok
		case "button", "input", "select", "textarea", "summary":
			return true
		}
		_, ok := testutil.Attr(n, "tabindex")
		return ok
	})

	var got []string
	for _, n := range focusable {
		switch {
		case n.Data == "a" && attrIs(n, "href", "#main"):
			got = append(got, "skip")
		case n.Data == "a" && testutil.HasClass(n, "logo"):
			got = append(got, "logo")
		case n.Data == "textarea":
			got = append(got, "textarea")
		case n.Data == "button" && attrIs(n, "id", "post-submit"):
			got = append(got, "publish")
		case n.Data == "button" && testutil.HasClass(n, "like"):
			got = append(got, "like")
		case n.Data == "button":
			got = append(got, "logout")
		case n.Data == "a" && attrIs(n, "href", moreHref):
			got = append(got, "more")
		case n.Data == "main":
			// main#main is focusable by script only (tabindex -1).
		default:
			got = append(got, "other:"+n.Data)
		}
	}
	want := "skip,logo,logout,textarea,publish,like,like,more"
	if strings.Join(got, ",") != want {
		t.Errorf("focus order = %v, want %s (each post holds one like button tab stop)", got, want)
	}
}

func attrIs(n *html.Node, key, want string) bool {
	got, _ := testutil.Attr(n, key)
	return got == want
}

func TestPage_StructureAuditPassesWithOneHiddenHeading(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	doc := renderPage(t, ctx, pageVM("ana"))

	testutil.AuditStructure(t, doc, 1)

	h1 := testutil.Find(doc, testutil.Tag("h1"))
	if got := testutil.TextContent(h1); got != testutil.Sentinel+"feed.title"+testutil.Sentinel {
		t.Errorf("h1 text = %q, want the feed.title catalog text", got)
	}
}

func TestPage_EveryVisibleTextComesFromTheCatalog(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	for name, vm := range map[string]feed.ViewModel{
		"posts": pageVM("ana"),
		"empty": {Empty: true},
	} {
		t.Run(name, func(t *testing.T) {
			doc := renderPage(t, ctx, vm)
			// Post usernames and text are user data, not catalog text.
			for _, a := range testutil.FindAll(doc, testutil.Tag("article")) {
				a.Parent.RemoveChild(a)
			}
			// The counter is a number, not catalog text.
			if counter := byID(doc, "post-counter"); counter != nil {
				counter.Parent.RemoveChild(counter)
			}
			testutil.AssertSentinel(t, doc)
		})
	}
}

func TestPage_EveryCardHasItsAnchorAndLikeForm(t *testing.T) {
	doc := renderPage(t, context.Background(), pageVM("ana", "bia"))

	articles := testutil.FindAll(listOf(t, doc), testutil.Tag("article"))
	if len(articles) != 2 {
		t.Fatalf("article count = %d, want 2", len(articles))
	}
	for i, name := range []string{"ana", "bia"} {
		if got, _ := testutil.Attr(articles[i], "id"); got != "post-id-"+name {
			t.Errorf("card %d id = %q, want post-id-%s", i, got, name)
		}
		if testutil.Find(articles[i], testutil.Tag("form")) == nil {
			t.Errorf("card %d has no like form", i)
		}
	}
}

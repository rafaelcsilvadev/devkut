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
	if n := len(testutil.FindAll(doc, testutil.Tag("form"))); n != 1 {
		t.Errorf("page form count = %d, want 1 (the logout form only)", n)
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

func TestPage_EmptyStateShowsTheMessageAndNoListOrControl(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	doc := renderPage(t, ctx, feed.ViewModel{Empty: true})

	text := testutil.TextContent(doc)
	if !strings.Contains(text, testutil.Sentinel+"feed.empty"+testutil.Sentinel) {
		t.Error("empty state lacks the feed.empty catalog message")
	}
	if n := len(testutil.FindAll(doc, testutil.Tag("article"))); n != 0 {
		t.Errorf("article count = %d, want 0", n)
	}
	labelled := testutil.FindAll(doc, func(n *html.Node) bool {
		label, _ := testutil.Attr(n, "aria-label")
		return strings.Contains(label, "feed.list_label")
	})
	if len(labelled) != 0 {
		t.Errorf("empty state still renders the list element (%d)", len(labelled))
	}
	if load := testutil.Find(doc, func(n *html.Node) bool {
		id, _ := testutil.Attr(n, "id")
		return id == "load-more"
	}); load != nil {
		t.Error("empty state renders the load-more control")
	}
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

func TestPage_TabOrderIsSkipLinkThenLogoutThenLoadMore(t *testing.T) {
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
	want := "skip,logo,logout,more"
	if strings.Join(got, ",") != want {
		t.Errorf("focus order = %v, want %s (posts hold no tab stops)", got, want)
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
			testutil.AssertSentinel(t, doc)
		})
	}
}

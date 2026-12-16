package feed_test

import (
	"golang.org/x/net/html"

	"context"
	"strings"
	"testing"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/shared/i18n"
	"devkurt/front-end/tests/testutil"
)

const moreHref = "/?cursor=a%2Bb%2Fc%3D%26x"

func TestMore_LinkCarriesTheHrefAndHtmxAttributes(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.LoadMore(moreHref))

	links := testutil.FindAll(doc, testutil.Tag("a"))
	if len(links) != 1 {
		t.Fatalf("link count = %d, want 1", len(links))
	}
	link := links[0]
	for _, class := range []string{"btn", "btn--ghost"} {
		if !testutil.HasClass(link, class) {
			t.Errorf("link lost class %q", class)
		}
	}
	if got, _ := testutil.Attr(link, "href"); got != moreHref {
		t.Errorf("href = %q, want %q", got, moreHref)
	}
	if got, _ := testutil.Attr(link, "hx-get"); got != moreHref {
		t.Errorf("hx-get = %q, want %q", got, moreHref)
	}
	if got, _ := testutil.Attr(link, "hx-swap"); got != "outerHTML" {
		t.Errorf("hx-swap = %q, want outerHTML", got)
	}
	if got, _ := testutil.Attr(link, "hx-disabled-elt"); got != "this" {
		t.Errorf("hx-disabled-elt = %q, want this", got)
	}
	if got, ok := testutil.Attr(link, "hx-push-url"); ok && got != "false" {
		t.Errorf("hx-push-url = %q, want absent or false", got)
	}
}

func TestMore_LinkTextComesFromTheCatalog(t *testing.T) {
	ctx := context.Background()
	doc := testutil.RenderDoc(t, ctx, feed.LoadMore(moreHref))

	link := testutil.Find(doc, testutil.Tag("a"))
	want := i18n.T(ctx, "feed.load_more")
	if want == "feed.load_more" || want == "" {
		t.Fatalf("catalog key feed.load_more missing, got %q", want)
	}
	if got := strings.TrimSpace(testutil.TextContent(link)); got != want {
		t.Errorf("link text = %q, want %q", got, want)
	}
}

func TestMore_SwapTargetIsTheWrapperThatHoldsTheLink(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.LoadMore(moreHref))

	link := testutil.Find(doc, testutil.Tag("a"))
	target, _ := testutil.Attr(link, "hx-target")
	if target != "this" {
		id := strings.TrimPrefix(target, "#")
		wrapper := testutil.Find(doc, func(n *html.Node) bool {
			v, _ := testutil.Attr(n, "id")
			return v == id && id != ""
		})
		if wrapper == nil || testutil.Find(wrapper, testutil.Tag("a")) != link {
			t.Fatalf("hx-target %q does not point at an element wrapping the link", target)
		}
	}
}

func TestMore_WithoutLinkRendersNothing(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.LoadMore(""))

	if testutil.Find(doc, testutil.Tag("a")) != nil {
		t.Error("link rendered for an empty href")
	}
	if got := strings.TrimSpace(testutil.TextContent(doc)); got != "" {
		t.Errorf("text rendered for an empty href: %q", got)
	}
}

func TestMore_FailureShowsACatalogAlertAboveTheSameLink(t *testing.T) {
	ctx := context.Background()
	doc := testutil.RenderDoc(t, ctx, feed.LoadMoreFailed(moreHref))

	alert := testutil.Find(doc, func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "role")
		return v == "alert"
	})
	if alert == nil {
		t.Fatal("no role=alert element")
	}
	want := i18n.T(ctx, "feed.error.load_more")
	if want == "feed.error.load_more" || want == "" {
		t.Fatalf("catalog key feed.error.load_more missing, got %q", want)
	}
	if got := strings.TrimSpace(testutil.TextContent(alert)); got != want {
		t.Errorf("alert text = %q, want %q", got, want)
	}
	link := testutil.Find(doc, testutil.Tag("a"))
	if link == nil {
		t.Fatal("failure variant lost the link")
	}
	if got, _ := testutil.Attr(link, "hx-get"); got != moreHref {
		t.Errorf("hx-get = %q, want %q", got, moreHref)
	}
	if got, _ := testutil.Attr(link, "href"); got != moreHref {
		t.Errorf("href = %q, want %q", got, moreHref)
	}
}

func TestMore_AlertAppearsBeforeTheLinkInDocumentOrder(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.LoadMoreFailed(moreHref))

	var order []string
	testutil.Walk(doc, func(n *html.Node) {
		if role, _ := testutil.Attr(n, "role"); role == "alert" {
			order = append(order, "alert")
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			order = append(order, "link")
		}
	})
	if strings.Join(order, ",") != "alert,link" {
		t.Errorf("document order = %v, want alert then link", order)
	}
}

func TestMore_PlainVariantHasNoAlert(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.LoadMore(moreHref))

	if testutil.Find(doc, func(n *html.Node) bool {
		v, _ := testutil.Attr(n, "role")
		return v == "alert"
	}) != nil {
		t.Error("plain control rendered an alert")
	}
}

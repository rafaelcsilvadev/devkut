package likes_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"golang.org/x/net/html"

	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/src/shared/layout"
	"devkurt/front-end/tests/testutil"
)

func renderButton(t *testing.T, vm likes.ButtonVM) *html.Node {
	t.Helper()
	return testutil.RenderDoc(t, testutil.SentinelContext(context.Background()), likes.Button(vm))
}

func sentinel(key string) string { return testutil.Sentinel + key + testutil.Sentinel }

func formOf(t *testing.T, doc *html.Node) *html.Node {
	t.Helper()
	form := testutil.Find(doc, testutil.Tag("form"))
	if form == nil {
		t.Fatal("no form rendered")
	}
	return form
}

func buttonOf(t *testing.T, doc *html.Node) *html.Node {
	t.Helper()
	btn := testutil.Find(doc, testutil.Tag("button"))
	if btn == nil {
		t.Fatal("no button rendered")
	}
	return btn
}

func attrEq(t *testing.T, n *html.Node, key, want string) {
	t.Helper()
	got, ok := testutil.Attr(n, key)
	if !ok || got != want {
		t.Errorf("<%s> %s = %q (present %v), want %q", n.Data, key, got, ok, want)
	}
}

func TestButton_FormCarriesIdMethodActionAndHtmxAttributes(t *testing.T) {
	form := formOf(t, renderButton(t, likes.NewButtonVM(postID, false, 3)))

	attrEq(t, form, "id", "like-"+postID)
	attrEq(t, form, "method", "post")
	attrEq(t, form, "action", "/posts/"+postID+"/like")
	attrEq(t, form, "hx-post", "/posts/"+postID+"/like")
	attrEq(t, form, "hx-swap", "none")
	attrEq(t, form, "hx-disabled-elt", "#like-btn-"+postID)
}

func TestButton_LikedPostPointsTheFormAtUnlike(t *testing.T) {
	form := formOf(t, renderButton(t, likes.NewButtonVM(postID, true, 3)))

	attrEq(t, form, "action", "/posts/"+postID+"/unlike")
	attrEq(t, form, "hx-post", "/posts/"+postID+"/unlike")
}

func TestButton_FormCarriesTheDataContractForTheScript(t *testing.T) {
	form := formOf(t, renderButton(t, likes.NewButtonVM(postID, false, 3)))

	if _, ok := testutil.Attr(form, "data-like"); !ok {
		t.Error("form has no data-like attribute")
	}
	attrEq(t, form, "data-like-url", "/posts/"+postID+"/like")
	attrEq(t, form, "data-unlike-url", "/posts/"+postID+"/unlike")
	attrEq(t, form, "data-label-add", sentinel("like.add"))
	attrEq(t, form, "data-label-remove", sentinel("like.remove"))
	attrEq(t, form, "data-failed", sentinel("like.alert.failed"))
}

func TestButton_ButtonHasIdTypeClassAndPressedState(t *testing.T) {
	for name, tc := range map[string]struct {
		liked   bool
		pressed string
	}{
		"not liked": {false, "false"},
		"liked":     {true, "true"},
	} {
		t.Run(name, func(t *testing.T) {
			btn := buttonOf(t, renderButton(t, likes.NewButtonVM(postID, tc.liked, 3)))

			attrEq(t, btn, "id", "like-btn-"+postID)
			attrEq(t, btn, "type", "submit")
			if !testutil.HasClass(btn, "like") {
				t.Error("button lacks class like")
			}
			attrEq(t, btn, "aria-pressed", tc.pressed)
		})
	}
}

func TestButton_CountIsRenderedInTheCountSpan(t *testing.T) {
	for count, want := range map[int]string{0: "0", 1: "1", 42: "42"} {
		doc := renderButton(t, likes.NewButtonVM(postID, false, count))
		span := testutil.Find(doc, testutil.Class("like__count"))
		if span == nil {
			t.Fatal("no .like__count")
		}
		if got := testutil.TextContent(span); got != want {
			t.Errorf("count text for %d = %q, want %q", count, got, want)
		}
	}
}

func TestButton_LabelSpanHoldsTheActionText(t *testing.T) {
	for name, tc := range map[string]struct {
		liked bool
		key   string
	}{
		"not liked": {false, "like.add"},
		"liked":     {true, "like.remove"},
	} {
		t.Run(name, func(t *testing.T) {
			doc := renderButton(t, likes.NewButtonVM(postID, tc.liked, 3))
			label := testutil.Find(doc, func(n *html.Node) bool {
				_, ok := testutil.Attr(n, "data-like-label")
				return ok
			})
			if label == nil {
				t.Fatal("no element with data-like-label")
			}
			if got := testutil.TextContent(label); got != sentinel(tc.key) {
				t.Errorf("label text = %q, want %q", got, sentinel(tc.key))
			}
		})
	}
}

func TestButton_AlertSlotIsEmptyWithRoleAlert(t *testing.T) {
	form := formOf(t, renderButton(t, likes.NewButtonVM(postID, false, 3)))
	slot := testutil.Find(form, func(n *html.Node) bool {
		_, ok := testutil.Attr(n, "data-like-alert")
		return ok
	})
	if slot == nil {
		t.Fatal("no alert slot with data-like-alert inside the form")
	}
	attrEq(t, slot, "role", "alert")
	if got := strings.TrimSpace(testutil.TextContent(slot)); got != "" {
		t.Errorf("alert slot text = %q, want empty", got)
	}
}

func TestButton_AccessibleNameReadsTheActionAndTheCount(t *testing.T) {
	btn := buttonOf(t, renderButton(t, likes.NewButtonVM(postID, false, 7)))

	name := testutil.AccessibleName(btn)
	if !strings.Contains(name, sentinel("like.add")) || !strings.Contains(name, "7") {
		t.Errorf("accessible name = %q, want the like.add text and the count 7", name)
	}
}

func TestButton_NoLiteralTextReachesThePage(t *testing.T) {
	doc := renderButton(t, likes.NewButtonVM(postID, true, 3))
	count := testutil.Find(doc, testutil.Class("like__count"))
	testutil.Walk(doc, func(n *html.Node) {
		if n.Type != html.TextNode || strings.TrimSpace(n.Data) == "" || n.Parent == count {
			return
		}
		if !strings.Contains(n.Data, testutil.Sentinel) {
			t.Errorf("literal text %q in <%s>", n.Data, n.Parent.Data)
		}
	})
}

func TestButton_StructureAuditPassesOnAPageHoldingTheForm(t *testing.T) {
	ctx := testutil.SentinelContext(context.Background())
	ctx = templ.WithChildren(ctx, likes.Button(likes.NewButtonVM(postID, false, 3)))
	doc := testutil.RenderDoc(t, ctx, layout.App(layout.PageVM{TitleKey: "feed.title"}))

	testutil.AuditStructure(t, doc, 0)
}

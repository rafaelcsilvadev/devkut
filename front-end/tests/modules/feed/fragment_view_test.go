package feed_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"devkurt/front-end/src/modules/feed"
	"devkurt/front-end/src/modules/likes"
	"devkurt/front-end/tests/testutil"
)

func fragmentPosts(names ...string) []feed.PostVM {
	posts := make([]feed.PostVM, 0, len(names))
	for _, name := range names {
		vm := samplePost()
		vm.Username = name
		vm.ID = "id-" + name
		vm.Like = likes.NewButtonVM(vm.ID, name == "bia", 2)
		posts = append(posts, vm)
	}
	return posts
}

func renderRaw(t *testing.T, vm feed.ViewModel) string {
	t.Helper()
	var buf bytes.Buffer
	if err := feed.Fragment(vm).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render fragment: %v", err)
	}
	return buf.String()
}

func TestFragment_HasNoDocumentShell(t *testing.T) {
	raw := renderRaw(t, feed.ViewModel{
		Posts:        fragmentPosts("ana", "bia"),
		LoadMoreHref: moreHref,
	})

	for _, banned := range []string{"<html", "<head", "<body", "<main", "topbar", "<title"} {
		if strings.Contains(raw, banned) {
			t.Errorf("fragment contains %q", banned)
		}
	}
}

func TestFragment_ListsTheArticlesInOrderThenTheControl(t *testing.T) {
	raw := renderRaw(t, feed.ViewModel{
		Posts:        fragmentPosts("ana", "bia", "caio"),
		LoadMoreHref: moreHref,
	})

	var positions []int
	for _, marker := range []string{">ana<", ">bia<", ">caio<", `id="load-more"`} {
		i := strings.Index(raw, marker)
		if i < 0 {
			t.Fatalf("fragment lacks %q", marker)
		}
		positions = append(positions, i)
	}
	for i := 1; i < len(positions); i++ {
		if positions[i] <= positions[i-1] {
			t.Errorf("document order broken at %d: %v", i, positions)
		}
	}
	if got := strings.Count(raw, "<article"); got != 3 {
		t.Errorf("article count = %d, want 3", got)
	}
}

func TestFragment_OnlyTheFirstArticleTakesFocus(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.Fragment(feed.ViewModel{
		Posts:        fragmentPosts("ana", "bia", "caio"),
		LoadMoreHref: moreHref,
	}))

	articles := testutil.FindAll(doc, testutil.Tag("article"))
	if len(articles) != 3 {
		t.Fatalf("article count = %d, want 3", len(articles))
	}
	for i, a := range articles {
		tab, hasTab := testutil.Attr(a, "tabindex")
		_, hasFocus := testutil.Attr(a, "autofocus")
		if i == 0 {
			if !hasTab || tab != "-1" {
				t.Errorf("first article tabindex = %q (present %v), want -1", tab, hasTab)
			}
			if !hasFocus {
				t.Error("first article lacks autofocus")
			}
			continue
		}
		if hasTab || hasFocus {
			t.Errorf("article %d has tabindex=%v autofocus=%v, want neither", i, hasTab, hasFocus)
		}
	}
}

func TestFragment_ZeroPostsWithACursorRendersOnlyTheControl(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.Fragment(feed.ViewModel{
		LoadMoreHref: moreHref,
	}))

	if n := len(testutil.FindAll(doc, testutil.Tag("article"))); n != 0 {
		t.Errorf("article count = %d, want 0", n)
	}
	if n := len(testutil.FindAll(doc, testutil.Tag("a"))); n != 1 {
		t.Errorf("link count = %d, want 1", n)
	}
}

func TestFragment_ZeroPostsWithoutACursorRendersNothing(t *testing.T) {
	raw := renderRaw(t, feed.ViewModel{Empty: true})

	if strings.TrimSpace(raw) != "" {
		t.Errorf("fragment = %q, want empty", raw)
	}
}

func TestFragment_LastPageHasNoControl(t *testing.T) {
	raw := renderRaw(t, feed.ViewModel{Posts: fragmentPosts("ana")})

	if strings.Contains(raw, "load-more") || strings.Contains(raw, "<a ") {
		t.Errorf("last page fragment still has a control: %s", raw)
	}
}

func TestPostCard_DoesNotTakeFocusByDefault(t *testing.T) {
	doc := renderPost(t, context.Background(), samplePost())

	article := testutil.Find(doc, testutil.Tag("article"))
	if _, ok := testutil.Attr(article, "autofocus"); ok {
		t.Error("full-page card has autofocus")
	}
	if _, ok := testutil.Attr(article, "tabindex"); ok {
		t.Error("full-page card has tabindex")
	}
}

func TestFragment_EveryCardHasItsAnchorAndLikeForm(t *testing.T) {
	doc := testutil.RenderDoc(t, context.Background(), feed.Fragment(feed.ViewModel{
		Posts:        fragmentPosts("ana", "bia"),
		LoadMoreHref: moreHref,
	}))

	articles := testutil.FindAll(doc, testutil.Tag("article"))
	if len(articles) != 2 {
		t.Fatalf("article count = %d, want 2", len(articles))
	}
	wantAction := map[string]string{"ana": "/posts/id-ana/like", "bia": "/posts/id-bia/unlike"}
	for i, name := range []string{"ana", "bia"} {
		if got, _ := testutil.Attr(articles[i], "id"); got != "post-id-"+name {
			t.Errorf("card %d id = %q, want post-id-%s", i, got, name)
		}
		form := testutil.Find(articles[i], testutil.Tag("form"))
		if form == nil {
			t.Fatalf("card %d has no like form", i)
		}
		if got, _ := testutil.Attr(form, "action"); got != wantAction[name] {
			t.Errorf("card %d action = %q, want %q", i, got, wantAction[name])
		}
	}
}

package feed_test

import (
	"go/parser"
	"go/token"
	"net/url"
	"testing"
	"time"

	"devkurt/front-end/src/modules/feed"
)

var vmNow = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

func pageWithPost(username, text string, createdAt time.Time, likes int) feed.Page {
	return feed.Page{Posts: []feed.Post{{
		ID: "p1", Text: text, Username: username, CreatedAt: createdAt, LikeCount: likes,
	}}}
}

func TestViewModel_InitialIsUpperCasedFirstRune(t *testing.T) {
	cases := map[string]string{
		"rafa":   "R",
		"Rafa":   "R",
		"émile":  "É",
		"_x":     "_",
		"9lives": "9",
	}
	for username, want := range cases {
		vm := feed.NewViewModel(pageWithPost(username, "t", vmNow, 0), vmNow)
		if got := vm.Posts[0].Initial; got != want {
			t.Errorf("username %q: Initial = %q, want %q", username, got, want)
		}
	}
}

func TestViewModel_EmptyUsernameGivesEmptyInitial(t *testing.T) {
	vm := feed.NewViewModel(pageWithPost("", "t", vmNow, 0), vmNow)
	if got := vm.Posts[0].Initial; got != "" {
		t.Errorf("Initial = %q, want empty", got)
	}
}

func TestViewModel_CopiesUsernameTextAndLikes(t *testing.T) {
	text := "  <b>oi</b>\n\nlinha  dois  "
	vm := feed.NewViewModel(pageWithPost("rafa", text, vmNow, 7), vmNow)
	p := vm.Posts[0]
	if p.Username != "rafa" {
		t.Errorf("Username = %q, want rafa", p.Username)
	}
	if p.Text != text {
		t.Errorf("Text = %q, want it unchanged %q", p.Text, text)
	}
	if p.Like.Count != 7 {
		t.Errorf("Like.Count = %d, want 7", p.Like.Count)
	}
}

func TestViewModel_DateTimeIsOriginalCreatedAtInRFC3339(t *testing.T) {
	created := time.Date(2026, 12, 16, 11, 30, 5, 0, time.UTC)
	vm := feed.NewViewModel(pageWithPost("rafa", "t", created, 0), vmNow)
	if got, want := vm.Posts[0].DateTime, "2026-12-16T11:30:05Z"; got != want {
		t.Errorf("DateTime = %q, want %q", got, want)
	}
}

func TestViewModel_TimeFieldsComeFromRelativeTime(t *testing.T) {
	recent := feed.NewViewModel(pageWithPost("a", "t", vmNow.Add(-5*time.Minute), 0), vmNow).Posts[0]
	if recent.TimeKey != "feed.time.minutes" || recent.TimeN != 5 || recent.TimeDate != "" {
		t.Errorf("recent = key %q n %d date %q, want feed.time.minutes 5 and no date",
			recent.TimeKey, recent.TimeN, recent.TimeDate)
	}
	old := feed.NewViewModel(pageWithPost("a", "t", vmNow.Add(-48*time.Hour), 0), vmNow).Posts[0]
	if old.TimeKey != "" || old.TimeDate != "14/12/2026" {
		t.Errorf("old = key %q date %q, want no key and 14/12/2026", old.TimeKey, old.TimeDate)
	}
}

func TestViewModel_KeepsPostOrder(t *testing.T) {
	page := feed.Page{Posts: []feed.Post{
		{ID: "1", Username: "a", CreatedAt: vmNow},
		{ID: "2", Username: "b", CreatedAt: vmNow},
		{ID: "3", Username: "c", CreatedAt: vmNow},
	}}
	vm := feed.NewViewModel(page, vmNow)
	if len(vm.Posts) != 3 || vm.Posts[0].Username != "a" || vm.Posts[1].Username != "b" || vm.Posts[2].Username != "c" {
		t.Errorf("Posts = %+v, want a, b, c in order", vm.Posts)
	}
}

func TestViewModel_EmptyOnlyWithNoPostsAndNoCursor(t *testing.T) {
	if vm := feed.NewViewModel(feed.Page{}, vmNow); !vm.Empty {
		t.Error("no posts and no cursor: Empty = false, want true")
	}
	if vm := feed.NewViewModel(feed.Page{NextCursor: "c", HasMore: true}, vmNow); vm.Empty {
		t.Error("no posts with a cursor: Empty = true, want false")
	}
	if vm := feed.NewViewModel(pageWithPost("a", "t", vmNow, 0), vmNow); vm.Empty {
		t.Error("one post and no cursor: Empty = true, want false")
	}
}

func TestViewModel_LoadMoreHrefEmptyWithoutMore(t *testing.T) {
	vm := feed.NewViewModel(pageWithPost("a", "t", vmNow, 0), vmNow)
	if vm.LoadMoreHref != "" {
		t.Errorf("LoadMoreHref = %q, want empty", vm.LoadMoreHref)
	}
}

func TestViewModel_LoadMoreHrefRoundTripsSpecialCursor(t *testing.T) {
	for _, cursor := range []string{"abc", "a+b/c=d&e f%g", "+", "/", "=", "&", " ", "%"} {
		vm := feed.NewViewModel(feed.Page{NextCursor: cursor, HasMore: true}, vmNow)
		const prefix = "/?cursor="
		if len(vm.LoadMoreHref) < len(prefix) || vm.LoadMoreHref[:len(prefix)] != prefix {
			t.Fatalf("cursor %q: LoadMoreHref = %q, want prefix %q", cursor, vm.LoadMoreHref, prefix)
		}
		u, err := url.Parse(vm.LoadMoreHref)
		if err != nil {
			t.Fatalf("cursor %q: href does not parse: %v", cursor, err)
		}
		q, err := url.ParseQuery(u.RawQuery)
		if err != nil {
			t.Fatalf("cursor %q: query does not parse: %v", cursor, err)
		}
		if got := q.Get("cursor"); got != cursor || len(q) != 1 {
			t.Errorf("cursor %q: round trip gave %q (params %v)", cursor, got, q)
		}
	}
}

func TestViewModel_ImportsNoNetHTTP(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "../../../src/modules/feed/viewmodel.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse viewmodel.go: %v", err)
	}
	for _, imp := range f.Imports {
		if imp.Path.Value == `"net/http"` {
			t.Error("viewmodel.go imports net/http, want a ViewModel free of HTTP")
		}
	}
}

func TestViewModel_ComposerIsEmptyOnEveryPageShape(t *testing.T) {
	pages := map[string]feed.Page{
		"with posts": pageWithPost("rafa", "t", vmNow, 0),
		"empty":      {},
		"has more":   {NextCursor: "c", HasMore: true},
	}
	for name, page := range pages {
		got := feed.NewViewModel(page, vmNow).Composer
		if got.Remaining != 280 {
			t.Errorf("%s: Composer.Remaining = %d, want 280", name, got.Remaining)
		}
		if got.Text != "" || got.ErrorKey != "" || got.AlertKey != "" {
			t.Errorf("%s: Composer = %+v, want no text, error or alert", name, got)
		}
	}
}

func TestViewModel_ComposerMatchesEmptyComposerVM(t *testing.T) {
	got := feed.NewViewModel(feed.Page{}, vmNow).Composer
	if want := feed.NewComposerVM("", "", ""); got != want {
		t.Errorf("Composer = %+v, want %+v", got, want)
	}
}

func TestViewModel_FillsTheIDAndTheLikeButtonFromThePost(t *testing.T) {
	cases := []struct {
		liked      bool
		wantAction string
	}{
		{false, "/posts/p1/like"},
		{true, "/posts/p1/unlike"},
	}
	for _, tc := range cases {
		page := feed.Page{Posts: []feed.Post{{ID: "p1", Username: "rafa", CreatedAt: vmNow, LikeCount: 4, LikedByMe: tc.liked}}}
		p := feed.NewViewModel(page, vmNow).Posts[0]
		if p.ID != "p1" {
			t.Errorf("ID = %q, want p1", p.ID)
		}
		if p.Like.PostID != "p1" || p.Like.Liked != tc.liked || p.Like.Count != 4 || p.Like.ActionPath != tc.wantAction {
			t.Errorf("liked=%v: Like = %+v, want post p1, count 4, action %s", tc.liked, p.Like, tc.wantAction)
		}
	}
}

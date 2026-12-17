package feed

import (
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"devkurt/front-end/src/modules/likes"
)

// PostVM is one post card ready to render. Exactly one of TimeKey and
// TimeDate is set: TimeKey (with TimeN for the keys that hold a %d verb)
// for recent posts, TimeDate once the post is older than 24 hours.
type PostVM struct {
	ID       string
	Like     likes.ButtonVM
	Initial  string
	Username string
	Text     string
	DateTime string
	TimeKey  string
	TimeN    int
	TimeDate string
}

// ViewModel is the feed page ready to render. LoadMoreHref is empty when
// there is no further page. Composer is the post composer shown above the
// feed.
type ViewModel struct {
	Posts        []PostVM
	Empty        bool
	LoadMoreHref string
	Composer     ComposerVM
}

// NewViewModel builds the page ViewModel from a Page. now is the clock used
// for the relative post times.
func NewViewModel(page Page, now time.Time) ViewModel {
	vm := ViewModel{
		Posts:    make([]PostVM, 0, len(page.Posts)),
		Empty:    len(page.Posts) == 0 && !page.HasMore,
		Composer: NewComposerVM("", "", ""),
	}
	for _, p := range page.Posts {
		vm.Posts = append(vm.Posts, newPostVM(p, now))
	}
	if page.HasMore {
		vm.LoadMoreHref = "/?cursor=" + url.QueryEscape(page.NextCursor)
	}
	return vm
}

// newPostVM builds one post card ViewModel. now is the clock used for the
// relative time.
func newPostVM(p Post, now time.Time) PostVM {
	rel := RelativeTime(p.CreatedAt, now)
	return PostVM{
		ID:       p.ID,
		Like:     likes.NewButtonVM(p.ID, p.LikedByMe, p.LikeCount),
		Initial:  initialOf(p.Username),
		Username: p.Username,
		Text:     p.Text,
		DateTime: p.CreatedAt.Format(time.RFC3339),
		TimeKey:  rel.Key,
		TimeN:    rel.N,
		TimeDate: rel.Date,
	}
}

// initialOf returns the first rune of username, upper-cased, or "" when the
// username is empty.
func initialOf(username string) string {
	r, size := utf8.DecodeRuneInString(username)
	if size == 0 {
		return ""
	}
	return strings.ToUpper(string(r))
}

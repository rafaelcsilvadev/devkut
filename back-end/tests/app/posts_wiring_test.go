package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"devkurt/back-end/src/modules/posts/model"
)

// POST-01, POST-03, POST-04: register, login, create 25 posts and page through
// the feed over real HTTP and real PostgreSQL.
func TestRunServesPostsAndFeedPagination(t *testing.T) {
	base := startApp(t)

	if code, body := do(t, "POST", base+"/auth/register", registerBody("poster"), ""); code != http.StatusCreated {
		t.Fatalf("register = %d %s", code, body)
	}
	code, body := do(t, "POST", base+"/auth/login", `{"email":"poster@example.com","password":"s3cretpw1"}`, "")
	if code != http.StatusOK {
		t.Fatalf("login = %d %s", code, body)
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &login); err != nil || login.Token == "" {
		t.Fatalf("login body %s: %v", body, err)
	}

	const total = 25
	created := make([]string, 0, total)
	for i := 0; i < total; i++ {
		code, body := do(t, "POST", base+"/posts", fmt.Sprintf(`{"text":"post %d"}`, i), login.Token)
		if code != http.StatusCreated {
			t.Fatalf("create %d = %d %s", i, code, body)
		}
		var p model.PostView
		if err := json.Unmarshal(body, &p); err != nil {
			t.Fatalf("create %d body %s: %v", i, body, err)
		}
		created = append(created, p.ID.String())
	}

	var got []string
	cursor := ""
	pages := 0
	for {
		u := base + "/feed"
		if cursor != "" {
			u += "?cursor=" + url.QueryEscape(cursor)
		}
		code, body := do(t, "GET", u, "", login.Token)
		if code != http.StatusOK {
			t.Fatalf("feed = %d %s", code, body)
		}
		var page model.FeedPage
		if err := json.Unmarshal(body, &page); err != nil {
			t.Fatalf("feed body %s: %v", body, err)
		}
		pages++
		wantLen := 20
		if pages == 2 {
			wantLen = 5
		}
		if len(page.Posts) != wantLen {
			t.Fatalf("page %d has %d posts, want %d", pages, len(page.Posts), wantLen)
		}
		for _, p := range page.Posts {
			got = append(got, p.ID.String())
		}
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
		if pages > 2 {
			t.Fatal("more than 2 pages")
		}
	}

	if pages != 2 {
		t.Fatalf("pages = %d, want 2", pages)
	}
	if len(got) != total {
		t.Fatalf("got %d posts, want %d", len(got), total)
	}
	// Newest first: the feed is the creation order reversed, with no duplicates.
	for i, id := range got {
		if want := created[total-1-i]; id != want {
			t.Fatalf("feed[%d] = %s, want %s", i, id, want)
		}
	}
}

// POST-03: the feed is global, so one user sees posts created by another.
func TestRunFeedShowsPostsFromAllUsers(t *testing.T) {
	base := startApp(t)

	tokens := map[string]string{}
	for _, name := range []string{"alice", "bob"} {
		if code, body := do(t, "POST", base+"/auth/register", registerBody(name), ""); code != http.StatusCreated {
			t.Fatalf("register %s = %d %s", name, code, body)
		}
		code, body := do(t, "POST", base+"/auth/login", fmt.Sprintf(`{"email":"%s@example.com","password":"s3cretpw1"}`, name), "")
		if code != http.StatusOK {
			t.Fatalf("login %s = %d %s", name, code, body)
		}
		var login struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(body, &login); err != nil || login.Token == "" {
			t.Fatalf("login %s body %s: %v", name, body, err)
		}
		tokens[name] = login.Token
	}

	if code, body := do(t, "POST", base+"/posts", `{"text":"from alice"}`, tokens["alice"]); code != http.StatusCreated {
		t.Fatalf("alice create = %d %s", code, body)
	}

	code, body := do(t, "GET", base+"/feed", "", tokens["bob"])
	if code != http.StatusOK {
		t.Fatalf("bob feed = %d %s", code, body)
	}
	var page model.FeedPage
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatalf("feed body %s: %v", body, err)
	}
	// The database is shared across app tests, so assert on the newest post.
	if len(page.Posts) == 0 || page.Posts[0].Text != "from alice" || page.Posts[0].Author.Username != "alice" {
		t.Fatalf("bob feed = %+v, want alice's post first", page.Posts)
	}
}

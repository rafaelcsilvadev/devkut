package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"devkurt/back-end/src/modules/posts/model"
)

func registerAndLogin(t *testing.T, base, name string) string {
	t.Helper()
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
	return login.Token
}

type likeState struct {
	LikeCount int  `json:"like_count"`
	LikedByMe bool `json:"liked_by_me"`
}

func likeCall(t *testing.T, method, base, postID, token string) likeState {
	t.Helper()
	code, body := do(t, method, base+"/posts/"+postID+"/like", "", token)
	if code != http.StatusOK {
		t.Fatalf("%s like = %d %s", method, code, body)
	}
	var s likeState
	if err := json.Unmarshal(body, &s); err != nil {
		t.Fatalf("%s like body %s: %v", method, body, err)
	}
	return s
}

// LIKE-01, LIKE-03: two users like one post, one unlikes, a repeated PUT stays
// idempotent, and the feed shows the same counts and liked_by_me per viewer.
func TestRunServesLikesAndFeedReflectsThem(t *testing.T) {
	base := startApp(t)
	alice := registerAndLogin(t, base, "likealice")
	bob := registerAndLogin(t, base, "likebob")

	code, body := do(t, "POST", base+"/posts", `{"text":"likeable"}`, alice)
	if code != http.StatusCreated {
		t.Fatalf("create = %d %s", code, body)
	}
	var post model.PostView
	if err := json.Unmarshal(body, &post); err != nil {
		t.Fatalf("create body %s: %v", body, err)
	}
	id := post.ID.String()

	if got := likeCall(t, "PUT", base, id, alice); got != (likeState{1, true}) {
		t.Fatalf("alice like = %+v, want {1 true}", got)
	}
	if got := likeCall(t, "PUT", base, id, bob); got != (likeState{2, true}) {
		t.Fatalf("bob like = %+v, want {2 true}", got)
	}
	if got := likeCall(t, "DELETE", base, id, bob); got != (likeState{1, false}) {
		t.Fatalf("bob unlike = %+v, want {1 false}", got)
	}
	if got := likeCall(t, "PUT", base, id, alice); got != (likeState{1, true}) {
		t.Fatalf("alice repeated like = %+v, want {1 true}", got)
	}

	for _, v := range []struct {
		name, token string
		want        bool
	}{{"alice", alice, true}, {"bob", bob, false}} {
		code, body := do(t, "GET", base+"/feed", "", v.token)
		if code != http.StatusOK {
			t.Fatalf("%s feed = %d %s", v.name, code, body)
		}
		var page model.FeedPage
		if err := json.Unmarshal(body, &page); err != nil {
			t.Fatalf("%s feed body %s: %v", v.name, body, err)
		}
		if len(page.Posts) == 0 || page.Posts[0].ID != post.ID {
			t.Fatalf("%s feed = %+v, want the liked post first", v.name, page.Posts)
		}
		if p := page.Posts[0]; p.LikeCount != 1 || p.LikedByMe != v.want {
			t.Fatalf("%s feed post = {%d %v}, want {1 %v}", v.name, p.LikeCount, p.LikedByMe, v.want)
		}
	}
}

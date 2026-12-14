package app_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

// INP-02 (AC 4), INP-03: emoji joiners and CRLF survive PostgreSQL unchanged.
// This file sorts after posts_wiring_test.go on purpose: the database is shared
// across app tests and that test counts every post in the feed.
func TestPostWithEmojiAndCRLFRoundTripsUnchanged(t *testing.T) {
	base := startApp(t)
	token := loginToken(t, base, "roundtrip")
	text := "👨\u200d👩\u200d👧 ❤\ufe0f\r\nsecond line"
	payload, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	if code, body := do(t, "POST", base+"/posts", string(payload), token); code != http.StatusCreated {
		t.Fatalf("POST /posts = %d %s, want 201", code, body)
	}

	code, body := do(t, "GET", base+"/feed", "", token)
	if code != http.StatusOK {
		t.Fatalf("GET /feed = %d %s, want 200", code, body)
	}
	var page struct {
		Posts []struct {
			Text string `json:"text"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(body, &page); err != nil || len(page.Posts) == 0 {
		t.Fatalf("feed body %s: %v", body, err)
	}
	if page.Posts[0].Text != text {
		t.Fatalf("stored text = %q, want %q", page.Posts[0].Text, text)
	}
}

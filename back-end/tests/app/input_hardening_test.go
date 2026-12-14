package app_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
)

func loginToken(t *testing.T, base, name string) string {
	t.Helper()
	if code, body := do(t, "POST", base+"/auth/register", registerBody(name), ""); code != http.StatusCreated {
		t.Fatalf("register = %d %s", code, body)
	}
	code, body := do(t, "POST", base+"/auth/login", `{"email":"`+name+`@example.com","password":"s3cretpw1"}`, "")
	if code != http.StatusOK {
		t.Fatalf("login = %d %s", code, body)
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &login); err != nil || login.Token == "" {
		t.Fatalf("login body %s: %v", body, err)
	}
	return login.Token
}

// INP-01: a NUL in post text is a 422 validation_failed through the real app
// and PostgreSQL, never a 5xx.
func TestCreatePostWithNULIsRejectedAs422(t *testing.T) {
	base := startApp(t)
	token := loginToken(t, base, "nulposter")

	code, body := do(t, "POST", base+"/posts", `{"text":"a\u0000b"}`, token)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("POST /posts with NUL = %d %s, want 422", code, body)
	}
	var e struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &e); err != nil || e.Error.Code != "validation_failed" {
		t.Fatalf("body %s, want error code validation_failed (%v)", body, err)
	}
}

func cursorFor(ts string) string {
	raw := ts + "|0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// INP-04: a cursor with year 0000 is a 400 invalid_cursor through the real app
// and PostgreSQL, never a 5xx.
func TestFeedWithYearZeroCursorIsRejectedAs400(t *testing.T) {
	base := startApp(t)
	token := loginToken(t, base, "yearzero")

	code, body := do(t, "GET", base+"/feed?cursor="+cursorFor("0000-01-01T00:00:00Z"), "", token)
	if code != http.StatusBadRequest {
		t.Fatalf("GET /feed with year 0000 cursor = %d %s, want 400", code, body)
	}
	var e struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &e); err != nil || e.Error.Code != "invalid_cursor" {
		t.Fatalf("body %s, want error code invalid_cursor (%v)", body, err)
	}
}

// INP-04 (AC 3): a far-future cursor is still a valid page request.
func TestFeedWithYear9999CursorReturnsAPage(t *testing.T) {
	base := startApp(t)
	token := loginToken(t, base, "yearmax")

	code, body := do(t, "GET", base+"/feed?cursor="+cursorFor("9999-12-31T23:59:59Z"), "", token)
	if code != http.StatusOK {
		t.Fatalf("GET /feed with year 9999 cursor = %d %s, want 200", code, body)
	}
}

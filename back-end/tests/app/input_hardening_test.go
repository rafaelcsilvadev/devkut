package app_test

import (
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

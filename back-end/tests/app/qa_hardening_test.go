package app_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"devkurt/back-end/src/shared/config"
)

// QAH-01: the per-IP login cap is wired, so many emails from one IP get 429.
func TestRunCapsLoginsPerClientIP(t *testing.T) {
	base := startApp(t)

	// startApp's readiness probe already spent one login slot of this IP.
	for i := 0; i < 29; i++ {
		resp := send(t, "POST", base+"/auth/login", loginBody("cap"+strconv.Itoa(i)+"@example.com", "guess"), nil)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("login #%d = %d, want 401", i+1, resp.StatusCode)
		}
	}
	resp := send(t, "POST", base+"/auth/login", loginBody("cap29@example.com", "guess"), nil)
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("31st login = %d, want 429", resp.StatusCode)
	}
	if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || secs < 1 {
		t.Fatalf("Retry-After = %q, want integer >= 1", resp.Header.Get("Retry-After"))
	}
}

// QAH-01: with TrustForwardedFor each right-most X-Forwarded-For value has its own allowance.
func TestRunKeysLoginCapOnRightMostForwardedIP(t *testing.T) {
	base := startAppCfg(t, func(c *config.Config) { c.TrustForwardedFor = true })
	xff := func(v string) map[string]string { return map[string]string{"X-Forwarded-For": v} }

	for i := 0; i < 30; i++ {
		resp := send(t, "POST", base+"/auth/login", loginBody("fwd"+strconv.Itoa(i)+"@example.com", "guess"), xff("1.1.1."+strconv.Itoa(i)+", 9.9.9.9"))
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("login #%d = %d, want 401", i+1, resp.StatusCode)
		}
	}
	if resp := send(t, "POST", base+"/auth/login", loginBody("fwd30@example.com", "guess"), xff("2.2.2.2, 9.9.9.9")); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("31st login behind 9.9.9.9 = %d, want 429", resp.StatusCode)
	}
	if resp := send(t, "POST", base+"/auth/login", loginBody("fwd31@example.com", "guess"), xff("2.2.2.2, 8.8.8.8")); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("login behind 8.8.8.8 = %d, want 401 (own allowance)", resp.StatusCode)
	}
}

// QAH-03: the content type check is wired through the full chain.
func TestRunRejectsNonJSONPostBodyWith415(t *testing.T) {
	base := startApp(t)

	if code, body := do(t, "POST", base+"/auth/register", registerBody("ctype"), ""); code != http.StatusCreated {
		t.Fatalf("register = %d %s, want 201", code, body)
	}
	_, body := do(t, "POST", base+"/auth/login", `{"email":"ctype@example.com","password":"s3cretpw1"}`, "")
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &login); err != nil || login.Token == "" {
		t.Fatalf("login body %s: %v", body, err)
	}

	resp := send(t, "POST", base+"/posts", `{"text":"hello"}`, map[string]string{
		"Authorization": "Bearer " + login.Token,
		"Content-Type":  "text/plain",
	})
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("POST /posts text/plain = %d, want 415", resp.StatusCode)
	}
	if got := errorCode(t, resp); got != "unsupported_media_type" {
		t.Fatalf("error code = %q, want unsupported_media_type", got)
	}
}

// QAH-01 edge case: without TrustForwardedFor a spoofed X-Forwarded-For cannot
// change the per-IP key, so rotating it does not escape the cap.
func TestRunIgnoresSpoofedForwardedIPWhenUntrusted(t *testing.T) {
	base := startApp(t)
	xff := func(v string) map[string]string { return map[string]string{"X-Forwarded-For": v} }

	// startApp's readiness probe already spent one login slot of this IP.
	for i := 0; i < 29; i++ {
		resp := send(t, "POST", base+"/auth/login", loginBody("spoof"+strconv.Itoa(i)+"@example.com", "guess"), xff("7.7.7."+strconv.Itoa(i)))
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("login #%d = %d, want 401", i+1, resp.StatusCode)
		}
	}
	resp := send(t, "POST", base+"/auth/login", loginBody("spoof29@example.com", "guess"), xff("8.8.8.8"))
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("31st login with a fresh spoofed IP = %d, want 429", resp.StatusCode)
	}
}

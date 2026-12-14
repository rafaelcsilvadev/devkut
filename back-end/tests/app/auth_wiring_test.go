package app_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"devkurt/back-end/src/app"
	"devkurt/back-end/src/shared/config"
	"devkurt/back-end/src/shared/db"
	"devkurt/back-end/tests/testdb"
)

// startApp runs app.Run against a fresh database and waits until it serves.
func startApp(t *testing.T) string {
	t.Helper()
	return startAppCfg(t, func(*config.Config) {})
}

// startAppCfg is startApp with a hook to adjust the config before Run.
func startAppCfg(t *testing.T, adjust func(*config.Config)) string {
	t.Helper()
	port := freePort(t)
	cfg := config.Config{
		DatabaseURL: testdb.URL(t),
		JWTSecret:   "0123456789abcdef0123456789abcdef",
		Port:        port,
	}
	adjust(&cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, cfg) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	base := "http://127.0.0.1:" + port
	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Post(base+"/auth/login", "application/json", strings.NewReader("{}"))
		if err == nil {
			resp.Body.Close()
			return base
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not answer on port %s: %v", port, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func do(t *testing.T, method, url, body, bearer string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// registerBody builds a valid payload; the database is shared by every test in
// the binary, so each test passes its own name.
func registerBody(name string) string {
	return `{"username":"` + name + `","email":"` + name + `@example.com","password":"s3cretpw1"}`
}

// AUTH-01, AUTH-04, AUTH-07 over real HTTP and real PostgreSQL.
func TestRunServesAuthFlow(t *testing.T) {
	base := startApp(t)

	if code, body := do(t, "POST", base+"/auth/register", registerBody("flow"), ""); code != http.StatusCreated {
		t.Fatalf("register = %d %s, want 201", code, body)
	}

	code, body := do(t, "POST", base+"/auth/login", `{"email":"flow@example.com","password":"s3cretpw1"}`, "")
	if code != http.StatusOK {
		t.Fatalf("login = %d %s, want 200", code, body)
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &login); err != nil || login.Token == "" {
		t.Fatalf("login body %s: token empty or invalid (%v)", body, err)
	}

	// Default-deny: a protected route answers 401 without a token and passes
	// auth with a valid one.
	if code, _ := do(t, "GET", base+"/feed", "", ""); code != http.StatusUnauthorized {
		t.Fatalf("feed without token = %d, want 401", code)
	}
	if code, _ := do(t, "GET", base+"/feed", "", login.Token); code != http.StatusOK {
		t.Fatalf("feed with token = %d, want 200 (auth passed)", code)
	}
}

// AUTH-02 over real HTTP and real PostgreSQL.
func TestRunRejectsDuplicateRegister(t *testing.T) {
	base := startApp(t)

	if code, body := do(t, "POST", base+"/auth/register", registerBody("dup"), ""); code != http.StatusCreated {
		t.Fatalf("first register = %d %s, want 201", code, body)
	}
	if code, body := do(t, "POST", base+"/auth/register", registerBody("dup"), ""); code != http.StatusConflict {
		t.Fatalf("duplicate register = %d %s, want 409", code, body)
	}
}

// AUTH-06: the composed app stores a bcrypt hash, never the plaintext password.
func TestRunStoresBcryptHashOfPassword(t *testing.T) {
	base := startApp(t)

	if code, body := do(t, "POST", base+"/auth/register", registerBody("hash"), ""); code != http.StatusCreated {
		t.Fatalf("register = %d %s, want 201", code, body)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, testdb.URL(t))
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	var hash string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "hash@example.com").Scan(&hash); err != nil {
		t.Fatalf("select password_hash: %v", err)
	}
	if hash == "s3cretpw1" {
		t.Fatal("password_hash holds the plaintext password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("s3cretpw1")); err != nil {
		t.Fatalf("password_hash is not a bcrypt hash of the password: %v", err)
	}
}

// TOK-04 over the real router: right secret but a foreign issuer is refused,
// a token from the real login is accepted.
func TestRunRejectsTokenWithForeignIssuer(t *testing.T) {
	base := startApp(t)

	foreign, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   uuid.NewString(),
		Issuer:    "other",
		Audience:  jwt.ClaimStrings{"devkurt-web"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if code, body := do(t, "GET", base+"/feed", "", foreign); code != http.StatusUnauthorized || !strings.Contains(string(body), `"unauthorized"`) {
		t.Fatalf("feed with foreign iss = %d %s, want 401 unauthorized", code, body)
	}

	if code, body := do(t, "POST", base+"/auth/register", registerBody("iss"), ""); code != http.StatusCreated {
		t.Fatalf("register = %d %s, want 201", code, body)
	}
	_, body := do(t, "POST", base+"/auth/login", `{"email":"iss@example.com","password":"s3cretpw1"}`, "")
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &login); err != nil || login.Token == "" {
		t.Fatalf("login body %s: %v", body, err)
	}
	if code, _ := do(t, "GET", base+"/feed", "", login.Token); code != http.StatusOK {
		t.Fatalf("feed with real login token = %d, want 200", code)
	}
}

package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/src/shared/apiclient"
)

type captured struct {
	method, path, authHeader string
	body                     map[string]any
}

func newModel(t *testing.T, status int, respBody string) (*auth.Model, *captured) {
	t.Helper()
	got := &captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.authHeader = r.Method, r.URL.Path, r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got.body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	}))
	t.Cleanup(srv.Close)
	return auth.NewModel(apiclient.New(srv.URL, time.Second)), got
}

func keysOf(m map[string]any) map[string]bool {
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

func TestModelRegister_Request(t *testing.T) {
	m, got := newModel(t, 201, `{}`)
	err := m.Register(context.Background(), auth.RegisterInput{Username: "bob_1", Email: "b@x.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("Register error = %v, want nil", err)
	}
	if got.method != http.MethodPost || got.path != "/auth/register" {
		t.Errorf("request = %s %s, want POST /auth/register", got.method, got.path)
	}
	if got.authHeader != "" {
		t.Errorf("Authorization = %q, want empty", got.authHeader)
	}
	keys := keysOf(got.body)
	if len(keys) != 3 || !keys["username"] || !keys["email"] || !keys["password"] {
		t.Errorf("body keys = %v, want username, email, password", keys)
	}
	if got.body["username"] != "bob_1" || got.body["email"] != "b@x.com" || got.body["password"] != "secret123" {
		t.Errorf("body = %v", got.body)
	}
}

func TestModelLogin_Request(t *testing.T) {
	m, got := newModel(t, 200, `{"token":"t"}`)
	token, err := m.Login(context.Background(), auth.LoginInput{Email: "b@x.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("Login error = %v", err)
	}
	if token != "t" {
		t.Errorf("token = %q, want t", token)
	}
	if got.method != http.MethodPost || got.path != "/auth/login" {
		t.Errorf("request = %s %s, want POST /auth/login", got.method, got.path)
	}
	if got.authHeader != "" {
		t.Errorf("Authorization = %q, want empty", got.authHeader)
	}
	keys := keysOf(got.body)
	if len(keys) != 2 || !keys["email"] || !keys["password"] {
		t.Errorf("body keys = %v, want email, password", keys)
	}
}

func TestModelLogin_MissingToken(t *testing.T) {
	for name, body := range map[string]string{"no field": `{}`, "empty": `{"token":""}`} {
		t.Run(name, func(t *testing.T) {
			m, _ := newModel(t, 200, body)
			token, err := m.Login(context.Background(), auth.LoginInput{Email: "b@x.com", Password: "p"})
			if err == nil {
				t.Fatalf("err = nil, token = %q; want error", token)
			}
			if token != "" {
				t.Errorf("token = %q, want empty", token)
			}
		})
	}
}

func TestModel_ErrorsPassThrough(t *testing.T) {
	m, _ := newModel(t, 409, `{"error":{"code":"already_exists","message":"x"}}`)
	var apiErr *apiclient.APIError
	err := m.Register(context.Background(), auth.RegisterInput{})
	if !errors.As(err, &apiErr) || apiErr.Status != 409 || apiErr.Code != "already_exists" {
		t.Errorf("Register err = %v, want APIError 409 already_exists", err)
	}
	m, _ = newModel(t, 401, `{"error":{"code":"invalid_credentials","message":"x"}}`)
	_, err = m.Login(context.Background(), auth.LoginInput{})
	if !errors.As(err, &apiErr) || apiErr.Status != 401 {
		t.Errorf("Login err = %v, want APIError 401", err)
	}

	down := auth.NewModel(apiclient.New("http://127.0.0.1:1", time.Second))
	if err := down.Register(context.Background(), auth.RegisterInput{}); !errors.Is(err, apiclient.ErrUnavailable) {
		t.Errorf("Register err = %v, want ErrUnavailable", err)
	}
	if _, err := down.Login(context.Background(), auth.LoginInput{}); !errors.Is(err, apiclient.ErrUnavailable) {
		t.Errorf("Login err = %v, want ErrUnavailable", err)
	}
}

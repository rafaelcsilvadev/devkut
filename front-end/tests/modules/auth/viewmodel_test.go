package auth_test

import (
	"strings"
	"testing"

	"devkurt/front-end/src/modules/auth"
	"devkurt/front-end/src/shared/i18n"
)

const validPassword = "12345678"

func registerWith(username, email, password string) auth.FieldErrors {
	return auth.ValidateRegister(auth.RegisterInput{Username: username, Email: email, Password: password})
}

func TestValidateRegister_Username(t *testing.T) {
	cases := []struct {
		name     string
		username string
		wantErr  bool
	}{
		{"2 chars", "ab", true},
		{"3 chars", "abc", false},
		{"30 chars", strings.Repeat("a", 30), false},
		{"31 chars", strings.Repeat("a", 31), true},
		{"inner space", "ab cd", true},
		{"inner dash", "ab-cd", true},
		{"accented letter", "abçd", true},
		{"underscore and digits", "a_1", false},
		{"trimmed", "  abc  ", false},
		{"empty", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := registerWith(c.username, "a@b.co", validPassword)
			if _, got := errs["username"]; got != c.wantErr {
				t.Errorf("username %q: error=%v, want %v (errs=%v)", c.username, got, c.wantErr, errs)
			}
		})
	}
}

func TestValidateRegister_Email(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n-len("@b.co")) + "@b.co" }
	cases := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{"empty", "", true},
		{"only spaces", "   ", true},
		{"254 chars", long(254), false},
		{"255 chars", long(255), true},
		{"no at sign", "ab.co", true},
		{"domain without dot", "a@b", true},
		{"empty local part", "@b.co", true},
		{"valid", "a@b.co", false},
		{"trimmed", "  a@b.co  ", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := registerWith("abc", c.email, validPassword)
			if _, got := errs["email"]; got != c.wantErr {
				t.Errorf("email %q: error=%v, want %v (errs=%v)", c.email, got, c.wantErr, errs)
			}
		})
	}
}

func TestValidateRegister_Password(t *testing.T) {
	cases := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"empty", "", true},
		{"7 chars", strings.Repeat("a", 7), true},
		{"8 chars", strings.Repeat("a", 8), false},
		{"72 bytes", strings.Repeat("a", 72), false},
		{"73 bytes", strings.Repeat("a", 73), true},
		{"40 two-byte runes (80 bytes)", strings.Repeat("é", 40), true},
		{"8 two-byte runes (16 bytes)", strings.Repeat("é", 8), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := registerWith("abc", "a@b.co", c.password)
			if _, got := errs["password"]; got != c.wantErr {
				t.Errorf("password %q: error=%v, want %v (errs=%v)", c.password, got, c.wantErr, errs)
			}
		})
	}
}

func TestValidateRegister_ValidInputHasNoErrors(t *testing.T) {
	if errs := registerWith("abc", "a@b.co", validPassword); len(errs) != 0 {
		t.Errorf("valid input gave errors: %v", errs)
	}
}

func TestValidateLogin(t *testing.T) {
	cases := []struct {
		name       string
		email      string
		password   string
		wantFields []string
	}{
		{"both filled", "a@b.co", "x", nil},
		{"whitespace password", "a@b.co", "   ", nil},
		{"empty email", "", "x", []string{"email"}},
		{"spaces-only email", "   ", "x", []string{"email"}},
		{"empty password", "a@b.co", "", []string{"password"}},
		{"both empty", "", "", []string{"email", "password"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := auth.ValidateLogin(auth.LoginInput{Email: c.email, Password: c.password})
			if len(errs) != len(c.wantFields) {
				t.Fatalf("errs = %v, want fields %v", errs, c.wantFields)
			}
			for _, f := range c.wantFields {
				if errs[f] == "" {
					t.Errorf("missing error for field %q (errs=%v)", f, errs)
				}
			}
		})
	}
}

func TestValidate_ErrorValuesAreCatalogKeys(t *testing.T) {
	all := []auth.FieldErrors{
		registerWith("a", "x", "y"),
		auth.ValidateLogin(auth.LoginInput{}),
	}
	catalog := i18n.Default()
	for _, errs := range all {
		if len(errs) == 0 {
			t.Fatal("expected errors to check keys")
		}
		for field, key := range errs {
			if _, ok := catalog[key]; !ok {
				t.Errorf("field %q: key %q is not in pt-BR.json", field, key)
			}
		}
	}
}

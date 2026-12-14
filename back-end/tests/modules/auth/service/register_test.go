package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"devkurt/back-end/src/modules/auth/service"
	"devkurt/back-end/src/modules/auth/token"
	"devkurt/back-end/src/shared/apperr"
	"devkurt/back-end/tests/modules/auth/fakes"
)

var (
	fixedNow  = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	jwtSecret = []byte("0123456789abcdef0123456789abcdef")
)

func clock() time.Time { return fixedNow }

func newService() (*service.AuthService, *fakes.UserRepository) {
	repo := fakes.NewUserRepository()
	svc, err := service.NewAuthService(repo, fakes.Hasher{}, token.NewIssuer(jwtSecret, clock), clock)
	if err != nil {
		panic(err)
	}
	return svc, repo
}

func valid() service.RegisterInput {
	return service.RegisterInput{Username: "alice_01", Email: "alice@example.com", Password: "s3cretpw"}
}

func assertValidation(t *testing.T, err error) {
	t.Helper()
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindValidation || appErr.Code != "validation_failed" {
		t.Fatalf("want validation_failed error, got %v", err)
	}
}

// AUTH-01
func TestRegisterCreatesUser(t *testing.T) {
	svc, repo := newService()

	user, err := svc.Register(context.Background(), valid())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if user.ID == uuid.Nil {
		t.Fatal("user id is empty")
	}
	if user.Username != "alice_01" || user.Email != "alice@example.com" {
		t.Fatalf("got username %q email %q", user.Username, user.Email)
	}
	if !user.CreatedAt.Equal(fixedNow) {
		t.Fatalf("CreatedAt = %v, want %v", user.CreatedAt, fixedNow)
	}
	stored, err := repo.GetByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("user not persisted: %v", err)
	}
	if stored.Email != "alice@example.com" {
		t.Fatalf("stored email = %q", stored.Email)
	}
}

// AUTH-06
func TestRegisterStoresHashNeverPassword(t *testing.T) {
	svc, repo := newService()

	user, err := svc.Register(context.Background(), valid())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	stored, _ := repo.GetByID(context.Background(), user.ID)
	wantHash, _ := fakes.Hasher{}.Hash("s3cretpw")
	if stored.PasswordHash != wantHash {
		t.Fatalf("stored hash = %q, want %q", stored.PasswordHash, wantHash)
	}
	if stored.PasswordHash == "s3cretpw" {
		t.Fatal("password stored in plaintext")
	}
}

// Assumption: email lowercased and trimmed; username trimmed.
func TestRegisterNormalizesEmailAndUsername(t *testing.T) {
	svc, repo := newService()
	in := service.RegisterInput{Username: "  alice_01 ", Email: "  Alice@Example.COM ", Password: "s3cretpw"}

	user, err := svc.Register(context.Background(), in)
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if user.Email != "alice@example.com" || user.Username != "alice_01" {
		t.Fatalf("got email %q username %q", user.Email, user.Username)
	}
	if _, err := repo.GetByEmail(context.Background(), "alice@example.com"); err != nil {
		t.Fatalf("not stored under the normalized email: %v", err)
	}
}

// AUTH-02
func TestRegisterDuplicates(t *testing.T) {
	tests := []struct {
		name string
		in   service.RegisterInput
	}{
		{"same email", service.RegisterInput{Username: "bob_02", Email: "alice@example.com", Password: "s3cretpw"}},
		{"email differing by case and spaces", service.RegisterInput{Username: "bob_02", Email: " ALICE@example.com", Password: "s3cretpw"}},
		{"username differing by case", service.RegisterInput{Username: "ALICE_01", Email: "bob@example.com", Password: "s3cretpw"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newService()
			if _, err := svc.Register(context.Background(), valid()); err != nil {
				t.Fatalf("first register: %v", err)
			}

			_, err := svc.Register(context.Background(), tt.in)

			if !errors.Is(err, apperr.ErrAlreadyExists) {
				t.Fatalf("want ErrAlreadyExists, got %v", err)
			}
		})
	}
}

// AUTH-03: username boundaries 2/3/30/31 and bad characters.
func TestRegisterUsernameRules(t *testing.T) {
	tests := []struct {
		name     string
		username string
		ok       bool
	}{
		{"2 chars", "ab", false},
		{"3 chars", "abc", true},
		{"30 chars", strings.Repeat("a", 30), true},
		{"31 chars", strings.Repeat("a", 31), false},
		{"underscore and digits", "a_1", true},
		{"space inside", "ab cd", false},
		{"hyphen", "ab-cd", false},
		{"accent", "ábcd", false},
		{"only spaces", "     ", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newService()
			in := valid()
			in.Username = tt.username

			_, err := svc.Register(context.Background(), in)

			if tt.ok {
				if err != nil {
					t.Fatalf("want ok, got %v", err)
				}
				return
			}
			assertValidation(t, err)
			if _, getErr := repo.GetByEmail(context.Background(), in.Email); getErr == nil {
				t.Fatal("invalid registration was persisted")
			}
		})
	}
}

// AUTH-03: email rules.
func TestRegisterEmailRules(t *testing.T) {
	tests := []struct {
		name  string
		email string
		ok    bool
	}{
		{"valid", "a@b.co", true},
		{"no at sign", "alice.example.com", false},
		{"empty local part", "@example.com", false},
		{"empty domain", "alice@", false},
		{"two at signs", "a@b@example.com", false},
		{"display name form", "Alice <alice@example.com>", false},
		{"inner space", "ali ce@example.com", false},
		{"empty", "", false},
		{"only spaces", "   ", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newService()
			in := valid()
			in.Email = tt.email

			_, err := svc.Register(context.Background(), in)

			if tt.ok {
				if err != nil {
					t.Fatalf("want ok, got %v", err)
				}
				return
			}
			assertValidation(t, err)
		})
	}
}

// AUTH-03: password boundary 7/8 characters, 72/73 bytes, and missing.
func TestRegisterPasswordRules(t *testing.T) {
	tests := []struct {
		name     string
		password string
		ok       bool
	}{
		{"7 chars", "1234567", false},
		{"8 chars", "12345678", true},
		{"8 multi-byte chars", "ççççççÇç", true},
		{"72 bytes", strings.Repeat("a", 72), true},
		{"73 bytes", strings.Repeat("a", 73), false},
		{"36 two-byte chars (72 bytes)", strings.Repeat("ç", 36), true},
		{"37 two-byte chars (74 bytes)", strings.Repeat("ç", 37), false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newService()
			in := valid()
			in.Password = tt.password

			_, err := svc.Register(context.Background(), in)

			if tt.ok {
				if err != nil {
					t.Fatalf("want ok, got %v", err)
				}
				return
			}
			assertValidation(t, err)
		})
	}
}

// INP-06: email length is bounded at 254 bytes and the domain needs a dot.
func TestRegisterEmailBounds(t *testing.T) {
	addrOfLen := func(n int) string {
		local := strings.Repeat("a", 64)
		domain := strings.Repeat("d", n-len(local)-1-3) + ".co"
		return local + "@" + domain
	}
	tests := []struct {
		name  string
		email string
		want  string
		ok    bool
	}{
		{"254 bytes", addrOfLen(254), addrOfLen(254), true},
		{"255 bytes", addrOfLen(255), "", false},
		{"domain without dot", "a@b", "", false},
		{"localhost domain", "user@localhost", "", false},
		{"upper case is lowercased then accepted", "USER@Example.COM", "user@example.com", true},
		{"normal address", "alice@example.com", "alice@example.com", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newService()
			in := valid()
			in.Email = tt.email

			user, err := svc.Register(context.Background(), in)

			if tt.ok {
				if err != nil {
					t.Fatalf("want ok, got %v", err)
				}
				if user.Email != tt.want {
					t.Fatalf("email = %q, want %q", user.Email, tt.want)
				}
				return
			}
			assertValidation(t, err)
			if _, getErr := repo.GetByEmail(context.Background(), strings.ToLower(tt.email)); getErr == nil {
				t.Fatal("invalid registration was persisted")
			}
		})
	}
}

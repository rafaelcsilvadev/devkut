package security_test

import (
	"testing"

	"golang.org/x/crypto/bcrypt"

	"devkurt/back-end/src/modules/auth/security"
)

func newHasher() security.Hasher { return security.NewBcryptHasher(bcrypt.MinCost) }

func TestHashDiffersFromPlaintext(t *testing.T) {
	hash, err := newHasher().Hash("correct-horse")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "correct-horse" {
		t.Fatal("hash equals plaintext")
	}
}

func TestHashDiffersBetweenCalls(t *testing.T) {
	h := newHasher()
	first, err := h.Hash("correct-horse")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	second, err := h.Hash("correct-horse")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if first == second {
		t.Fatal("two hashes of the same password are identical (no salt)")
	}
}

func TestCompareAcceptsRightPassword(t *testing.T) {
	h := newHasher()
	hash, _ := h.Hash("correct-horse")
	if !h.Compare(hash, "correct-horse") {
		t.Fatal("Compare rejected the right password")
	}
}

func TestCompareRejectsWrongPassword(t *testing.T) {
	h := newHasher()
	hash, _ := h.Hash("correct-horse")
	if h.Compare(hash, "wrong-horse") {
		t.Fatal("Compare accepted a wrong password")
	}
}

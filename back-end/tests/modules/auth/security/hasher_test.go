package security_test

import (
	"strings"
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

// INP-07: bcrypt ignores bytes past 72, so a 73-byte password must not match
// the hash of its 72-byte prefix.
func TestCompareRejectsPasswordOverBcryptLimit(t *testing.T) {
	h := newHasher()
	prefix := strings.Repeat("a", 72)
	hash, err := h.Hash(prefix)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if h.Compare(hash, prefix+"b") {
		t.Fatal("Compare accepted a 73-byte password against the hash of its 72-byte prefix")
	}
}

// Package security hashes and compares passwords.
package security

import "golang.org/x/crypto/bcrypt"

// Hasher hashes passwords and checks them against stored hashes.
type Hasher interface {
	Hash(password string) (string, error)
	// Compare reports whether password matches hash. A malformed hash never matches, and neither does a password over 72 bytes.
	Compare(hash, password string) bool
}

type bcryptHasher struct {
	cost int
}

// NewBcryptHasher builds a bcrypt Hasher; tests pass bcrypt.MinCost to stay fast.
func NewBcryptHasher(cost int) Hasher {
	return bcryptHasher{cost: cost}
}

func (h bcryptHasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// maxPasswordBytes is bcrypt's input limit; it silently ignores anything past it.
const maxPasswordBytes = 72

func (h bcryptHasher) Compare(hash, password string) bool {
	if len(password) > maxPasswordBytes {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

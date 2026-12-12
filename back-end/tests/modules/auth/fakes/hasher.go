package fakes

import "devkurt/back-end/src/modules/auth/security"

var _ security.Hasher = Hasher{}

// Hasher is a deterministic, instant stand-in for bcrypt. Its output is never
// equal to the plaintext, so tests can tell a stored hash from a password.
type Hasher struct{}

const hashPrefix = "fake-hash:"

func (Hasher) Hash(password string) (string, error) { return hashPrefix + password, nil }

func (Hasher) Compare(hash, password string) bool { return hash == hashPrefix+password }

package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// HashPIN creates a SHA-256 hash of the PIN.
func HashPIN(pin string) (string, error) {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:]), nil
}

// VerifyPIN securely compares the supplied PIN with its stored hash.
func VerifyPIN(pin string, hashedPIN string) bool {
	inputHash := sha256.Sum256([]byte(pin))
	storedHash, err := hex.DecodeString(hashedPIN)

	if err != nil || len(storedHash) != sha256.Size {
		return false
	}

	return subtle.ConstantTimeCompare(inputHash[:], storedHash) == 1
}

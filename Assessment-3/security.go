package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// hashPIN generates a SHA-256 hash of the PIN.
func hashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

// verifyPIN securely compares the entered PIN with stored hash.
func verifyPIN(pin, storedHash string) bool {
	inputHash := hashPIN(pin)

	return subtle.ConstantTimeCompare(
		[]byte(inputHash),
		[]byte(storedHash),
	) == 1
}

// hashCardNumber hashes the complete card number.
func hashCardNumber(cardNumber string) string {
	hash := sha256.Sum256([]byte(strings.TrimSpace(cardNumber)))
	return hex.EncodeToString(hash[:])
}

// maskCardNumber displays only the last four digits.
func maskCardNumber(cardNumber string) string {
	cardNumber = strings.TrimSpace(cardNumber)

	if len(cardNumber) < 4 {
		return "****"
	}

	return "************" + cardNumber[len(cardNumber)-4:]
}

func getLastFourDigits(cardNumber string) string {
	if len(cardNumber) < 4 {
		return "****"
	}
	return cardNumber[len(cardNumber)-4:]
}

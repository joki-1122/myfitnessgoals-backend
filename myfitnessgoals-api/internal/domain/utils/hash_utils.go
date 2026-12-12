package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

func GenerateRandomHash() (string, error) {
	randomBytes := make([]byte, 32)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	// Generate SHA-256 hash of random bytes
	hash := sha256.New()
	hash.Write(randomBytes)
	return hex.EncodeToString(hash.Sum(nil)), nil
}

package utils

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateUUID generates a simple UUID-like string
func GenerateUUID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GenerateShortID generates a short ID for messages
func GenerateShortID() string {
	bytes := make([]byte, 4)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

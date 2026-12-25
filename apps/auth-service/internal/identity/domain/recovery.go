package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"
)

const (
	// RescueTokenLifetime is how long a rescue link works.
	RescueTokenLifetime = 15 * time.Minute
	// RescueTokenCooldown is how long after a link a user gets no other, which limits how many emails
	// a stranger can cause. It is well below the lifetime, so the last link still works by then.
	RescueTokenCooldown = 5 * time.Minute
	// RecoveryRequestLifetime is how long a request waits for its link before it is dropped.
	RecoveryRequestLifetime = 15 * time.Minute
)

// NewRescueToken returns a secret that proves its holder received the email with it.
func NewRescueToken() string {
	secret := make([]byte, 32)
	_, _ = rand.Read(secret) // never fails: crypto/rand aborts the program instead
	return base64.RawURLEncoding.EncodeToString(secret)
}

// HashRescueToken returns what is stored of a token. A plain hash is enough for a random secret.
func HashRescueToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

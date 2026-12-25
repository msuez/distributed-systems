package domain_test

import (
	"crypto/sha256"
	"encoding/base64"
	"slices"
	"testing"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

func TestRescueTokensAreRandomAndURLSafe(t *testing.T) {
	first, second := domain.NewRescueToken(), domain.NewRescueToken()
	raw, err := base64.RawURLEncoding.DecodeString(first)
	if err != nil || len(first) != 43 || len(raw) != 32 {
		t.Errorf("a token of %d characters and %d bytes, %v", len(first), len(raw), err)
	}
	if first == second {
		t.Error("two tokens are equal")
	}
}

func TestRescueTokenIsStoredAsItsSHA256(t *testing.T) {
	want := sha256.Sum256([]byte("a-token"))
	if got := domain.HashRescueToken("a-token"); !slices.Equal(got, want[:]) {
		t.Errorf("got %x", got)
	}
}

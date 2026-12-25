package infrastructure_test

import (
	"encoding/base64"
	"fmt"
	"runtime"
	"testing"

	"golang.org/x/crypto/argon2"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

func TestVerifyAcceptsOnlyTheHashedPassword(t *testing.T) {
	hasher := infrastructure.NewArgon2()
	phc, err := hasher.Hash(t.Context(), "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	for password, want := range map[string]bool{"correct horse": true, "wrong horse!": false} {
		if got, err := hasher.Verify(t.Context(), password, phc); err != nil || got != want {
			t.Errorf("%q: got %v, %v, want %v", password, got, err, want)
		}
	}
}

func TestVerifyUsesTheParametersOfTheStoredHash(t *testing.T) {
	salt := []byte("0123456789abcdef")
	key := argon2.IDKey([]byte("correct horse"), salt, 3, 8*1024, 2, 24)
	encode := base64.RawStdEncoding.EncodeToString
	phc := fmt.Sprintf("$argon2id$v=19$m=8192,t=3,p=2$%s$%s", encode(salt), encode(key))
	if got, err := infrastructure.NewArgon2().Verify(t.Context(), "correct horse", phc); err != nil || !got {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestVerifyRejectsAMalformedHash(t *testing.T) {
	for _, phc := range []string{
		"plain text",
		"$argon2i$v=19$m=8192,t=3,p=2$c2FsdHNhbHQ$aGFzaGhhc2g",
		"$argon2id$v=18$m=8192,t=3,p=2$c2FsdHNhbHQ$aGFzaGhhc2g",
		"$argon2id$v=19$m=8192,t=0,p=2$c2FsdHNhbHQ$aGFzaGhhc2g",
		"$argon2id$v=19$m=8192,t=3,p=0$c2FsdHNhbHQ$aGFzaGhhc2g",
		"$argon2id$v=19$m=8192,t=3,p=2$c2FsdHNhbHQ$",
		"$argon2id$v=19$m=8192,t=3,p=2$!!$aGFzaGhhc2g",
	} {
		if ok, err := infrastructure.NewArgon2().Verify(t.Context(), "correct horse", phc); ok || err == nil {
			t.Errorf("%q: got %v, %v, want an error", phc, ok, err)
		}
	}
}

// An unknown account has no hash. Verifying must still cost as much as a real one, which shows
// as the 19 MiB Argon2 has to allocate.
func TestVerifyWithoutAHashStillDoesTheWork(t *testing.T) {
	hasher := infrastructure.NewArgon2()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	ok, err := hasher.Verify(t.Context(), "correct horse", "")
	runtime.ReadMemStats(&after)
	if ok || err != nil {
		t.Fatalf("got %v, %v", ok, err)
	}
	if used := after.TotalAlloc - before.TotalAlloc; used < 19*1024*1024 {
		t.Errorf("allocated %d bytes, want at least the 19 MiB of one hash", used)
	}
}

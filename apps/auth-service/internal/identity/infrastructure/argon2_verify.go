package infrastructure

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// errMalformedHash never carries the stored value, which must not reach the logs.
var errMalformedHash = errors.New("stored password hash is malformed")

type phcHash struct {
	memory, time uint32
	threads      uint8
	salt, key    []byte
}

// Verify reports whether password produces the PHC string, using the parameters in that string.
// An empty phc costs the same as a real one and never matches.
func (a Argon2) Verify(ctx context.Context, password, phc string) (bool, error) {
	known := phc != ""
	if !known {
		phc = a.dummy
	}
	stored, err := parsePHC(phc)
	if err != nil {
		return false, err
	}
	release, err := a.acquire(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	//nolint:gosec // parsePHC bounds the key length
	key := argon2.IDKey([]byte(password), stored.salt, stored.time, stored.memory, stored.threads, uint32(len(stored.key)))
	return subtle.ConstantTimeCompare(key, stored.key) == 1 && known, nil
}

// parsePHC reads $argon2id$v=19$m=..,t=..,p=..$salt$hash.
func parsePHC(phc string) (h phcHash, err error) {
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return h, errMalformedHash
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &h.memory, &h.time, &h.threads); err != nil {
		return h, errMalformedHash
	}
	decode := base64.RawStdEncoding.DecodeString
	salt, saltErr := decode(parts[4])
	key, keyErr := decode(parts[5])
	// argon2 panics on a zero time, thread count or key length.
	if saltErr != nil || keyErr != nil || h.time == 0 || h.threads == 0 || len(salt) == 0 ||
		len(key) < 4 || len(key) > 128 {
		return h, errMalformedHash
	}
	h.salt, h.key = salt, key
	return h, nil
}

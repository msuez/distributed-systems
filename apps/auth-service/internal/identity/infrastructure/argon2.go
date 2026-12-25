// Package infrastructure implements the identity ports.
package infrastructure

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"runtime"

	"golang.org/x/crypto/argon2"
)

// Argon2id settings recommended by OWASP.
const (
	argonMemoryKiB = 19 * 1024
	argonTime      = 2
	argonThreads   = 1
	saltLength     = 16
	hashLength     = 32
)

// Argon2 hashes passwords, limiting parallel work so a burst cannot exhaust memory.
type Argon2 struct{ slots chan struct{} }

// NewArgon2 allows one hash per CPU.
func NewArgon2() Argon2 { return Argon2{slots: make(chan struct{}, runtime.GOMAXPROCS(0))} }

// Hash returns the password in the PHC string format.
func (a Argon2) Hash(ctx context.Context, password string) (string, error) {
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	salt := make([]byte, saltLength)
	_, _ = rand.Read(salt) // never fails: crypto/rand aborts the program instead
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, hashLength)
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonTime, argonThreads, encode(salt), encode(hash)), nil
}

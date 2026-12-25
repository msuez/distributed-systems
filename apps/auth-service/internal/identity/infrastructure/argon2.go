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
	// Fixed, so memory use does not depend on how many CPUs the node has.
	maxParallelHashes = 4
)

// Argon2 hashes passwords, limiting parallel work so a burst cannot exhaust memory.
type Argon2 struct {
	slots chan struct{}
	// dummy stands in for the hash of an account that does not exist.
	dummy string
}

// NewArgon2 allows one hash or verification per CPU, up to maxParallelHashes.
func NewArgon2() Argon2 {
	// Random bytes are a hash no password produces, and cost nothing to make at startup.
	return Argon2{
		slots: make(chan struct{}, min(runtime.GOMAXPROCS(0), maxParallelHashes)),
		dummy: encodePHC(random(saltLength), random(hashLength)),
	}
}

// Hash returns the password in the PHC string format.
func (a Argon2) Hash(ctx context.Context, password string) (string, error) {
	release, err := a.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	salt := random(saltLength)
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, hashLength)
	return encodePHC(salt, hash), nil
}

// acquire waits for a free slot and returns the function that gives it back.
func (a Argon2) acquire(ctx context.Context) (release func(), err error) {
	select {
	case a.slots <- struct{}{}:
		return func() { <-a.slots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func random(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b) // never fails: crypto/rand aborts the program instead
	return b
}

func encodePHC(salt, hash []byte) string {
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonTime, argonThreads, encode(salt), encode(hash))
}

package cache

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Generation is a random token that is part of the keys of a family of entries. Replacing it
// makes the whole family unreachable. A token is random so that one lost to eviction or a
// restart cannot come back.
type Generation struct {
	rdb *redis.Client
	key string
}

// NewGeneration keeps the token under key.
func NewGeneration(rdb *redis.Client, key string) Generation { return Generation{rdb: rdb, key: key} }

// Current returns the token, creating one if there is none. Without a token the family must
// not be cached.
func (g Generation) Current(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	token := rand.Text()
	// NX with GET stores the new token only if there is none, and returns the one that was there.
	stored, err := g.rdb.SetArgs(ctx, g.key, token, redis.SetArgs{Mode: "NX", Get: true}).Result()
	switch {
	case errors.Is(err, redis.Nil):
		return token, nil
	case err != nil:
		return "", fmt.Errorf("read generation: %w", err)
	}
	return stored, nil
}

// Replace changes the token.
func (g Generation) Replace(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	if err := g.rdb.Set(ctx, g.key, rand.Text(), 0).Err(); err != nil {
		return fmt.Errorf("replace generation: %w", err)
	}
	return nil
}

package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// Every script takes the value key and its lock key, and the owner token as first argument.
var (
	// claim returns the value if there is one, other than the corrupt one in ARGV[3].
	// Otherwise it returns 1 if it took the lock and 0 if another owner holds it.
	claim = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if value and value ~= ARGV[3] then return value end
if redis.call('SET', KEYS[2], ARGV[1], 'NX', 'PX', ARGV[2]) then return 1 end
return 0`)

	// store writes the value only while the caller still owns the lock.
	store = redis.NewScript(`
if redis.call('GET', KEYS[2]) ~= ARGV[1] then return 0 end
redis.call('SET', KEYS[1], ARGV[2], 'PX', ARGV[3])
return redis.call('DEL', KEYS[2])`)

	// release frees the lock if the caller still owns it.
	release = redis.NewScript(`
if redis.call('GET', KEYS[2]) ~= ARGV[1] then return 0 end
return redis.call('DEL', KEYS[2])`)
)

func (c *Cache[T]) run(ctx context.Context, script *redis.Script, key string, args ...any) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	return script.Run(ctx, c.rdb, []string{key, lockKey(key)}, args...).Result()
}

// Package readcache caches short-lived, revision-keyed read models. Identity and
// writes never pass through this cache; Redis is a private shared dependency.
package readcache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"time"
)

type Backend interface {
	Get(context.Context, string) *redis.StringCmd
	Set(context.Context, string, interface{}, time.Duration) *redis.StatusCmd
}
type Cache struct {
	Backend Backend
	group   singleflight.Group
}

func (c *Cache) Load(ctx context.Context, key string, ttl time.Duration, load func(context.Context) ([]byte, error)) ([]byte, error) {
	if c == nil || c.Backend == nil {
		return load(ctx)
	}
	hash := sha256.Sum256([]byte(key))
	key = "barbers:read:v1:" + hex.EncodeToString(hash[:])
	// A shared revision key makes invalidation work without sticky sessions.
	get := func() ([]byte, error) {
		short, cancel := context.WithTimeout(ctx, 75*time.Millisecond)
		defer cancel()
		return c.Backend.Get(short, key).Bytes()
	}
	if body, e := get(); e == nil {
		return body, nil
	}
	ch := c.group.DoChan(key, func() (any, error) {
		if body, e := get(); e == nil {
			return body, nil
		}
		body, e := load(ctx)
		if e != nil {
			return nil, e
		}
		if len(body) <= 512<<10 {
			short, cancel := context.WithTimeout(ctx, 75*time.Millisecond)
			defer cancel()
			_ = c.Backend.Set(short, key, body, ttl).Err()
		}
		return body, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-ch:
		if result.Err != nil {
			return nil, result.Err
		}
		return append([]byte(nil), result.Val.([]byte)...), nil
	}
}

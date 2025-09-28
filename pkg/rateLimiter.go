// Package rateLimiter provides a flexible rate limiting mechanism using a pluggable cache backend.
// It supports global and dynamic rate limiting for distributed systems.
package rateLimiter

import (
	"strconv"
	"time"
)

// CacheClient defines the required cache operations for rate limiting.
type CacheClient interface {
	// Get retrieves the value for a given key.
	Get(key string) (string, error)
	// Set sets the value for a key with expiration.
	Set(key string, value any, expiration time.Duration) error
	// SetAtomic sets the value for a key atomically, used for locking.
	SetAtomic(key string, value any, expiration time.Duration) error
	// Del deletes a key.
	Del(key string) error
	// KeysCount returns the number of keys matching a pattern.
	KeysCount(pattern string) (int, error)
}

// RateLimiter is a function that enforces a rate limit for a given key and limit.
type RateLimiter func(key string, limit int) bool

// NewGlobalRateLimiter creates a global rate limiter with default settings.
func NewGlobalRateLimiter(client CacheClient) RateLimiter {
	duration := 1 * time.Second
	lockRetryCount := 10
	lockTimeout := 100 * time.Millisecond
	endpointKey := "global"
	return NewDynamicRateLimiter(client, lockRetryCount, endpointKey, duration, lockTimeout)
}

// NewDynamicRateLimiter creates a rate limiter with custom settings.
// It uses atomic locking to prevent race conditions and counts keys to enforce limits.
func NewDynamicRateLimiter(client CacheClient, lockRetryCount int, endpointKey string, duration time.Duration, lockTimeout time.Duration) RateLimiter {
	return func(key string, limit int) bool {
		// Compose the rate limiter key
		key = endpointKey + ":rate_limiter:" + duration.String() + ":" + key
		lockKey := "lock:" + key

		lockRetry := 0

		// Try to acquire lock atomically
		for client.SetAtomic(lockKey, "1", lockTimeout) != nil {
			time.Sleep(10 * time.Millisecond)
			lockRetry++
			if lockRetry >= lockRetryCount {
				return false
			}
		}
		defer client.Del(lockKey)

		// Count keys matching the pattern
		pattern := key + ":*"
		count, err := client.KeysCount(pattern)
		if err != nil {
			return false
		}
		if count >= limit {
			return false
		}

		// Add a new item key for this request nanosecond precision to avoid collisions
		timestamp := time.Now().UnixNano()
		itemKey := key + ":" + strconv.FormatInt(timestamp, 36)
		err = client.Set(itemKey, "1", duration)
		if err != nil {
			return false
		}
		return true
	}
}

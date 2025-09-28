// Unit and benchmark tests for the rateLimiter package.
package rateLimiter

import (
	"testing"
	"time"
)

// mockCacheClient is an in-memory implementation of CacheClient for testing.
type mockCacheClient struct {
	store      map[string]any
	lockStore  map[string]time.Time
	keyPattern map[string]int
}

// newMockCacheClient creates a new mockCacheClient instance.
func newMockCacheClient() *mockCacheClient {
	return &mockCacheClient{
		store:      make(map[string]any),
		lockStore:  make(map[string]time.Time),
		keyPattern: make(map[string]int),
	}
}

// Get returns the value for a key if present.
func (m *mockCacheClient) Get(key string) (string, error) {
	if v, ok := m.store[key]; ok {
		return v.(string), nil
	}
	return "", nil
}

// Set sets the value for a key.
func (m *mockCacheClient) Set(key string, value any, expiration time.Duration) error {
	m.store[key] = value
	return nil
}

// SetAtomic sets the value for a key atomically, simulating a lock.
func (m *mockCacheClient) SetAtomic(key string, value any, expiration time.Duration) error {
	if _, exists := m.lockStore[key]; exists {
		return ErrLockExists
	}
	m.lockStore[key] = time.Now().Add(expiration)
	return nil
}

// Del deletes a key from the lock store.
func (m *mockCacheClient) Del(key string) error {
	delete(m.lockStore, key)
	return nil
}

// KeysCount returns the number of keys in the store.
func (m *mockCacheClient) KeysCount(pattern string) (int, error) {
	return len(m.store), nil
}

// ErrLockExists is returned when a lock already exists.
var ErrLockExists = &lockError{}

// lockError represents a lock error for atomic set simulation.
type lockError struct{}

func (e *lockError) Error() string { return "lock exists" }

// TestRateLimiter_AllowsWithinLimit verifies that requests within the limit are allowed.
func TestRateLimiter_AllowsWithinLimit(t *testing.T) {
	client := newMockCacheClient()
	limiter := NewGlobalRateLimiter(client)
	key := "user1"
	limit := 5
	allowed := 0
	for i := 0; i < limit*2; i++ {
		if limiter(key, limit) {
			allowed++
		} else {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if allowed != limit {
		t.Errorf("Expected %d allowed, got %d", limit, allowed)
	}
}

// TestRateLimiter_BlocksOverLimit verifies that requests over the limit are blocked.
func TestRateLimiter_BlocksOverLimit(t *testing.T) {
	client := newMockCacheClient()
	limiter := NewGlobalRateLimiter(client)
	key := "user2"
	limit := 3
	for i := 0; i < limit; i++ {
		limiter(key, limit)
		time.Sleep(10 * time.Millisecond)
	}
	if limiter(key, limit) {
		t.Error("Should block when over limit")
	}
}

// BenchmarkRateLimiter measures the performance of the rate limiter under load.
func BenchmarkRateLimiter(b *testing.B) {
	client := newMockCacheClient()
	limiter := NewGlobalRateLimiter(client)
	key := "bench"
	limit := 1000
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter(key, limit)
	}
}

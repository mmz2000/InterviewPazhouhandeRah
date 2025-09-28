# RateLimiter Package

This package provides a flexible rate limiting mechanism for Go applications, using a pluggable cache backend. It is designed to help control the rate of requests or actions, such as API calls, to prevent abuse and ensure fair usage.
The used algorithm is based on leaky bucket leveraging expiring keys in the cache.

## Features

- **Global and Dynamic Rate Limiting**: Easily create global or endpoint-specific rate limiters.
- **Pluggable Cache Backend**: Define your own cache client by implementing the `CacheClient` interface.
- **Atomic Locking**: Prevent race conditions using atomic set operations for distributed environments.
- **Time-based Limiting**: Limits are enforced over a configurable time window.

## Usage

### 1. Implement the `CacheClient` Interface

You must provide a cache client that implements the following methods:

- `Get(key string) (string, error)`
- `Set(key string, value any, expiration time.Duration) error`
- `SetAtomic(key string, value any, expiration time.Duration) error`
- `Del(key string) error`
- `KeysCount(pattern string) (int, error)`

### 2. Create a Rate Limiter

```go
import "your_module/pkg/rateLimiter"

client := YourCacheClient{}
limiter := rateLimiter.NewGlobalRateLimiter(client)

if limiter("user_id", 10) {
    // Allowed: process request
} else {
    // Rate limit exceeded
}
```

### 3. Dynamic Rate Limiting

You can create a rate limiter with custom parameters:

```go
limiter := rateLimiter.NewDynamicRateLimiter(client, 10, "api", time.Second, 100*time.Millisecond)
```

## API Reference

### `CacheClient` Interface

Defines the required cache operations for rate limiting.

### `NewGlobalRateLimiter(client CacheClient) RateLimiter`

Creates a global rate limiter with default settings.

### `NewDynamicRateLimiter(client CacheClient, lockRetryCount int, endpointKey string, duration time.Duration, lockTimeout time.Duration) RateLimiter`

Creates a rate limiter with custom settings.

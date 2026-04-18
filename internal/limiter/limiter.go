package limiter

import (
	"context"
	"sync"
	"time"
)

// TokenBucket implements rate limiting with token bucket algorithm
type TokenBucket struct {
	mu         sync.Mutex
	tokens     float64
	maxTokens  float64
	refillRate float64 // tokens per second
	lastRefill time.Time
}

// NewTokenBucket creates a new token bucket
// capacity: max tokens, rps: refill rate (tokens per second)
func NewTokenBucket(capacity float64, rps float64) *TokenBucket {
	return &TokenBucket{
		tokens:     capacity,
		maxTokens:  capacity,
		refillRate: rps,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed (takes 1 token)
func (tb *TokenBucket) Allow(ctx context.Context) bool {
	return tb.AllowN(ctx, 1)
}

// AllowN checks if N requests are allowed (takes N tokens)
func (tb *TokenBucket) AllowN(ctx context.Context, n float64) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	// Refill tokens based on elapsed time
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens = min(tb.maxTokens, tb.tokens+elapsed*tb.refillRate)
	tb.lastRefill = now

	if tb.tokens >= n {
		tb.tokens -= n
		return true
	}
	return false
}

// RateLimiter provides per-key rate limiting
type RateLimiter struct {
	mu       sync.RWMutex
	limiters map[string]*TokenBucket
	capacity float64
	rps      float64
}

// NewRateLimiter creates a new per-key rate limiter
func NewRateLimiter(capacity float64, rps float64) *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*TokenBucket),
		capacity: capacity,
		rps:      rps,
	}
}

// Allow checks if a request from key is allowed
func (rl *RateLimiter) Allow(ctx context.Context, key string) bool {
	rl.mu.RLock()
	limiter, exists := rl.limiters[key]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		limiter = NewTokenBucket(rl.capacity, rl.rps)
		rl.limiters[key] = limiter
		rl.mu.Unlock()
	}

	return limiter.Allow(ctx)
}

// Reset removes all rate limit records (e.g., for testing)
func (rl *RateLimiter) Reset() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.limiters = make(map[string]*TokenBucket)
}

// helper function
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTokenBucket_Allow(t *testing.T) {
	tb := NewTokenBucket(5, 1) // 5 capacity, 1 token/sec

	// Should allow up to capacity
	assert.True(t, tb.Allow(context.Background()))
	assert.True(t, tb.Allow(context.Background()))
	assert.True(t, tb.Allow(context.Background()))
	assert.True(t, tb.Allow(context.Background()))
	assert.True(t, tb.Allow(context.Background()))

	// Should deny when capacity exceeded
	assert.False(t, tb.Allow(context.Background()))
	assert.False(t, tb.Allow(context.Background()))

	// Wait for refill
	time.Sleep(1 * time.Second)

	// Should allow again
	assert.True(t, tb.Allow(context.Background()))
}

func TestRateLimiter_Allow(t *testing.T) {
	rl := NewRateLimiter(2, 1) // 2 capacity, 1 token/sec

	// Same key should share limit
	assert.True(t, rl.Allow(context.Background(), "user1"))
	assert.True(t, rl.Allow(context.Background(), "user1"))
	assert.False(t, rl.Allow(context.Background(), "user1"))

	// Different key should have separate limit
	assert.True(t, rl.Allow(context.Background(), "user2"))
	assert.True(t, rl.Allow(context.Background(), "user2"))
	assert.False(t, rl.Allow(context.Background(), "user2"))
}

func TestRateLimiter_Reset(t *testing.T) {
	rl := NewRateLimiter(1, 1)

	assert.True(t, rl.Allow(context.Background(), "user1"))
	assert.False(t, rl.Allow(context.Background(), "user1"))

	rl.Reset()

	// Should allow again after reset
	assert.True(t, rl.Allow(context.Background(), "user1"))
}

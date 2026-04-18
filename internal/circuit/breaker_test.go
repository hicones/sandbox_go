package circuit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBreaker_Closed(t *testing.T) {
	breaker := NewBreaker(2, 2, 1*time.Second)

	// Successful calls in closed state
	err := breaker.Call(context.Background(), func(ctx context.Context) error {
		return nil
	})
	assert.NoError(t, err)
	assert.Equal(t, StateClosed, breaker.State())
}

func TestBreaker_Open(t *testing.T) {
	breaker := NewBreaker(2, 2, 1*time.Second)

	// Fail twice to open circuit
	breaker.Call(context.Background(), func(ctx context.Context) error {
		return errors.New("fail")
	})
	breaker.Call(context.Background(), func(ctx context.Context) error {
		return errors.New("fail")
	})

	assert.Equal(t, StateOpen, breaker.State())

	// Should reject requests when open
	err := breaker.Call(context.Background(), func(ctx context.Context) error {
		return nil
	})
	assert.Error(t, err)
	assert.Equal(t, "circuit breaker is open", err.Error())
}

func TestBreaker_HalfOpen(t *testing.T) {
	breaker := NewBreaker(1, 1, 100*time.Millisecond)

	// Open the circuit
	breaker.Call(context.Background(), func(ctx context.Context) error {
		return errors.New("fail")
	})
	assert.Equal(t, StateOpen, breaker.State())

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	// Should be half-open and allow one call
	err := breaker.Call(context.Background(), func(ctx context.Context) error {
		return nil // Success
	})
	assert.NoError(t, err)
	assert.Equal(t, StateClosed, breaker.State())
}

func TestBreaker_HalfOpenToOpen(t *testing.T) {
	breaker := NewBreaker(1, 1, 50*time.Millisecond)

	// Open the circuit
	breaker.Call(context.Background(), func(ctx context.Context) error {
		return errors.New("fail")
	})

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Half-open but fail again
	err := breaker.Call(context.Background(), func(ctx context.Context) error {
		return errors.New("fail")
	})
	assert.Error(t, err)
	assert.Equal(t, StateOpen, breaker.State())
}

func TestBreaker_Reset(t *testing.T) {
	breaker := NewBreaker(1, 1, 1*time.Second)

	// Open the circuit
	breaker.Call(context.Background(), func(ctx context.Context) error {
		return errors.New("fail")
	})
	assert.Equal(t, StateOpen, breaker.State())

	// Reset
	breaker.Reset()
	assert.Equal(t, StateClosed, breaker.State())

	// Should accept calls again
	err := breaker.Call(context.Background(), func(ctx context.Context) error {
		return nil
	})
	assert.NoError(t, err)
}

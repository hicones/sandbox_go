package circuit

import (
	"context"
	"sync"
	"time"
)

// State represents the circuit breaker state
type State string

const (
	StateClosed State = "closed"   // Normal operation
	StateOpen   State = "open"     // Failing, reject requests
	StateHalf   State = "half-open" // Testing if service recovered
)

// Breaker implements the circuit breaker pattern
type Breaker struct {
	mu              sync.RWMutex
	state           State
	failureCount    int
	successCount    int
	failureThresh   int
	successThresh   int
	timeout         time.Duration
	lastFailureTime time.Time
}

// NewBreaker creates a new circuit breaker
// failureThresh: failures before opening, successThresh: successes before closing, timeout: duration in half-open state
func NewBreaker(failureThresh, successThresh int, timeout time.Duration) *Breaker {
	return &Breaker{
		state:         StateClosed,
		failureThresh: failureThresh,
		successThresh: successThresh,
		timeout:       timeout,
	}
}

// Call executes fn and updates circuit state
func (b *Breaker) Call(ctx context.Context, fn func(context.Context) error) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Check if we should transition from open to half-open
	if b.state == StateOpen {
		if time.Since(b.lastFailureTime) > b.timeout {
			b.state = StateHalf
			b.successCount = 0
		} else {
			return ErrCircuitOpen
		}
	}

	// Execute the function
	err := fn(ctx)

	if err != nil {
		b.failureCount++
		b.lastFailureTime = time.Now()

		if b.state == StateHalf {
			// One failure in half-open state opens the circuit
			b.state = StateOpen
			b.failureCount = 0
		} else if b.failureCount >= b.failureThresh {
			b.state = StateOpen
		}
		return err
	}

	// Success
	b.failureCount = 0
	if b.state == StateHalf {
		b.successCount++
		if b.successCount >= b.successThresh {
			b.state = StateClosed
			b.successCount = 0
		}
	}
	return nil
}

// State returns current circuit state
func (b *Breaker) State() State {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.state
}

// Reset resets the circuit breaker to closed state
func (b *Breaker) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.state = StateClosed
	b.failureCount = 0
	b.successCount = 0
}

// Custom error
type BreakerError struct {
	message string
}

func (e BreakerError) Error() string {
	return e.message
}

var ErrCircuitOpen = BreakerError{"circuit breaker is open"}

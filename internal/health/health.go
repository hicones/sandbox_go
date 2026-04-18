package health

import (
	"context"
	"sync"
	"time"
)

// Status represents the health status of a component
type Status string

const (
	StatusHealthy   Status = "healthy"
	StatusUnhealthy Status = "unhealthy"
	StatusDegraded  Status = "degraded"
)

// Check represents a health check for a component
type Check struct {
	Name      string
	Status    Status
	Message   string
	Timestamp time.Time
}

// Checker defines a component that can be health checked
type Checker interface {
	HealthCheck(ctx context.Context) Check
}

// Monitor manages multiple health checks
type Monitor struct {
	mu      sync.RWMutex
	checks  map[string]Checker
	results map[string]Check
}

// NewMonitor creates a new health monitor
func NewMonitor() *Monitor {
	return &Monitor{
		checks:  make(map[string]Checker),
		results: make(map[string]Check),
	}
}

// Register adds a health checker to the monitor
func (m *Monitor) Register(name string, checker Checker) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checks[name] = checker
}

// CheckAll runs all health checks
func (m *Monitor) CheckAll(ctx context.Context) map[string]Check {
	m.mu.Lock()
	defer m.mu.Unlock()

	results := make(map[string]Check)
	for name, checker := range m.checks {
		results[name] = checker.HealthCheck(ctx)
	}
	m.results = results
	return results
}

// GetResults returns the last check results
func (m *Monitor) GetResults() map[string]Check {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	results := make(map[string]Check)
	for k, v := range m.results {
		results[k] = v
	}
	return results
}

// IsHealthy returns true if all checks are healthy
func (m *Monitor) IsHealthy() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.results) == 0 {
		return false
	}

	for _, check := range m.results {
		if check.Status != StatusHealthy {
			return false
		}
	}
	return true
}

// IsReady returns true if critical components are healthy
func (m *Monitor) IsReady() bool {
	return m.IsHealthy()
}

// DatabaseChecker implements Checker for database connectivity
type DatabaseChecker struct {
	name string
	ping func(context.Context) error
}

// NewDatabaseChecker creates a database health checker
func NewDatabaseChecker(name string, pingFn func(context.Context) error) *DatabaseChecker {
	return &DatabaseChecker{
		name: name,
		ping: pingFn,
	}
}

// HealthCheck verifies database connectivity
func (c *DatabaseChecker) HealthCheck(ctx context.Context) Check {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := c.ping(ctx); err != nil {
		return Check{
			Name:      c.name,
			Status:    StatusUnhealthy,
			Message:   err.Error(),
			Timestamp: time.Now(),
		}
	}

	return Check{
		Name:      c.name,
		Status:    StatusHealthy,
		Message:   "connected",
		Timestamp: time.Now(),
	}
}

// RedisChecker implements Checker for Redis connectivity
type RedisChecker struct {
	name string
	ping func(context.Context) error
}

// NewRedisChecker creates a Redis health checker
func NewRedisChecker(name string, pingFn func(context.Context) error) *RedisChecker {
	return &RedisChecker{
		name: name,
		ping: pingFn,
	}
}

// HealthCheck verifies Redis connectivity
func (c *RedisChecker) HealthCheck(ctx context.Context) Check {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := c.ping(ctx); err != nil {
		return Check{
			Name:      c.name,
			Status:    StatusUnhealthy,
			Message:   err.Error(),
			Timestamp: time.Now(),
		}
	}

	return Check{
		Name:      c.name,
		Status:    StatusHealthy,
		Message:   "connected",
		Timestamp: time.Now(),
	}
}

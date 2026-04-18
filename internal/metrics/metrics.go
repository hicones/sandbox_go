package metrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds all Prometheus metrics
type Metrics struct {
	JobDuration      prometheus.Histogram
	JobsTotal        prometheus.Counter
	JobsSuccess      prometheus.Counter
	JobsFailed       prometheus.Counter
	JobsTimeout      prometheus.Counter
	QueueDepth       prometheus.Gauge
	WorkerActive     prometheus.Gauge
	ExecutorErrors   prometheus.Counter
	DatabaseErrors   prometheus.Counter
}

var (
	metrics *Metrics
	mu      sync.Mutex
)

// Init initializes all metrics
func Init() *Metrics {
	mu.Lock()
	defer mu.Unlock()

	if metrics != nil {
		return metrics
	}

	metrics = &Metrics{
		JobDuration: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "job_duration_seconds",
			Help:    "Job execution duration in seconds",
			Buckets: prometheus.ExponentialBuckets(0.1, 2, 8),
		}),
		JobsTotal: promauto.NewCounter(prometheus.CounterOpts{
			Name: "jobs_total",
			Help: "Total number of jobs processed",
		}),
		JobsSuccess: promauto.NewCounter(prometheus.CounterOpts{
			Name: "jobs_success_total",
			Help: "Total number of successful jobs",
		}),
		JobsFailed: promauto.NewCounter(prometheus.CounterOpts{
			Name: "jobs_failed_total",
			Help: "Total number of failed jobs",
		}),
		JobsTimeout: promauto.NewCounter(prometheus.CounterOpts{
			Name: "jobs_timeout_total",
			Help: "Total number of timed out jobs",
		}),
		QueueDepth: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "queue_depth",
			Help: "Current number of jobs in queue",
		}),
		WorkerActive: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "worker_active_jobs",
			Help: "Current number of active jobs being processed",
		}),
		ExecutorErrors: promauto.NewCounter(prometheus.CounterOpts{
			Name: "executor_errors_total",
			Help: "Total number of executor errors",
		}),
		DatabaseErrors: promauto.NewCounter(prometheus.CounterOpts{
			Name: "database_errors_total",
			Help: "Total number of database errors",
		}),
	}

	return metrics
}

// Get returns the singleton metrics instance
func Get() *Metrics {
	if metrics == nil {
		return Init()
	}
	return metrics
}

// RecordJobDuration records a job execution duration
func (m *Metrics) RecordJobDuration(duration time.Duration) {
	m.JobDuration.Observe(duration.Seconds())
	m.JobsTotal.Inc()
}

// RecordSuccess increments success counter
func (m *Metrics) RecordSuccess() {
	m.JobsSuccess.Inc()
}

// RecordFailure increments failure counter
func (m *Metrics) RecordFailure() {
	m.JobsFailed.Inc()
}

// RecordTimeout increments timeout counter
func (m *Metrics) RecordTimeout() {
	m.JobsTimeout.Inc()
}

// SetQueueDepth sets the queue depth gauge
func (m *Metrics) SetQueueDepth(depth int64) {
	m.QueueDepth.Set(float64(depth))
}

// SetActiveJobs sets the active jobs gauge
func (m *Metrics) SetActiveJobs(count int64) {
	m.WorkerActive.Set(float64(count))
}

// RecordExecutorError increments executor error counter
func (m *Metrics) RecordExecutorError() {
	m.ExecutorErrors.Inc()
}

// RecordDatabaseError increments database error counter
func (m *Metrics) RecordDatabaseError() {
	m.DatabaseErrors.Inc()
}

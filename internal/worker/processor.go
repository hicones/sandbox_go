package worker

import (
	"context"
	"time"

	"github.com/hicones/sandbox-go/internal/executor"
	"github.com/hicones/sandbox-go/internal/models"
	"github.com/hicones/sandbox-go/internal/queue"
	"github.com/hicones/sandbox-go/internal/storage"
	"github.com/hicones/sandbox-go/pkg/logger"
	"go.uber.org/zap"
	"golang.org/x/sync/semaphore"
)

type Processor struct {
	repo      storage.Repository
	queue     queue.Queue
	executor  executor.Executor
	sem       *semaphore.Weighted // Limit concurrent jobs
	deadQueue queue.DeadLetterQueue
}

func NewProcessor(repo storage.Repository, queue queue.Queue, executor executor.Executor, deadQueue queue.DeadLetterQueue) *Processor {
	return &Processor{
		repo:      repo,
		queue:     queue,
		executor:  executor,
		sem:       semaphore.NewWeighted(20), // Max 20 concurrent jobs
		deadQueue: deadQueue,
	}
}

func (p *Processor) Start(ctx context.Context) {
	logger.Log.Info("Worker processor started")

	for {
		select {
		case <-ctx.Done():
			logger.Log.Info("Worker shutdown signal received")
			return
		default:
			jobID, err := p.queue.Pop(ctx)
			if err != nil {
				logger.Log.Error("failed to pop job from queue", zap.Error(err))
				continue
			}

			// Acquire semaphore to limit concurrency
			if err := p.sem.Acquire(ctx, 1); err != nil {
				logger.Log.Error("failed to acquire semaphore", zap.String("job_id", jobID), zap.Error(err))
				continue
			}

			go func(jID string) {
				defer p.sem.Release(1)
				p.processJob(ctx, jID)
			}(jobID)
		}
	}
}

func (p *Processor) processJob(ctx context.Context, jobID string) {
	// 1. Fetch job
	job, err := p.repo.GetJob(ctx, jobID)
	if err != nil {
		logger.Log.Error("failed to fetch job for processing", zap.String("job_id", jobID), zap.Error(err))
		return
	}

	// 2. Update status to Running
	job.Status = models.Running
	_ = p.repo.UpdateJob(ctx, job)

	// 3. Execute with timeout
	// We allow up to 15s total for the worker (sandbox itself has 10s)
	execCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	result, err := p.executor.Execute(execCtx, job)
	if err != nil {
		logger.Log.Error("executor error", zap.String("job_id", jobID), zap.Error(err))
		job.Status = models.Failed
		job.Error = truncateString(err.Error(), models.MaxErrorSize)
	} else {
		job.Status = result.Status
		job.Output = truncateString(result.Output, models.MaxOutputSize)
		job.Error = truncateString(result.Error, models.MaxErrorSize)
		job.Duration = result.Duration
	}

	job.FinishedAt = time.Now()

	// 4. Update results
	if err := p.repo.UpdateJob(ctx, job); err != nil {
		logger.Log.Error("failed to update job results", zap.String("job_id", jobID), zap.Error(err))
		// Move to deadletter queue if update fails
		if err := p.deadQueue.Push(ctx, jobID); err != nil {
			logger.Log.Error("failed to push to deadletter queue", zap.String("job_id", jobID), zap.Error(err))
		}
		return
	}

	// Move failed jobs to deadletter queue for monitoring
	if job.Status == models.Failed || job.Status == models.Timeout {
		if err := p.deadQueue.Push(ctx, jobID); err != nil {
			logger.Log.Error("failed to push failed job to deadletter", zap.String("job_id", jobID), zap.Error(err))
		}
	}
}

// truncateString limits string size to max bytes
func truncateString(s string, maxSize int) string {
	if len(s) > maxSize {
		return s[:maxSize] + "... (truncated)"
	}
	return s
}

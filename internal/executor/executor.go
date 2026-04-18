package executor

import (
	"context"
	"github.com/hicones/sandbox-go/internal/models"
)

type Result struct {
	Output   string
	Error    string
	Duration float64
	Status   models.JobStatus
}

type Executor interface {
	Execute(ctx context.Context, job *models.Job) (*Result, error)
}

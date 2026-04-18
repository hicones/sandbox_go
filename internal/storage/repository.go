package storage

import (
	"context"

	"github.com/hicones/sandbox-go/internal/models"
)

type Repository interface {
	CreateJob(ctx context.Context, job *models.Job) error
	UpdateJob(ctx context.Context, job *models.Job) error
	GetJob(ctx context.Context, id string) (*models.Job, error)
	Ping(ctx context.Context) error
}

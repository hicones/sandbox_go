package storage

import (
	"context"
	"time"

	"github.com/hicones/sandbox-go/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(ctx context.Context, connStr string) (*PostgresRepository, error) {
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, err
	}
	return &PostgresRepository{pool: pool}, nil
}

func (r *PostgresRepository) CreateJob(ctx context.Context, job *models.Job) error {
	query := `INSERT INTO jobs (id, language, code, input, status, created_at) 
			  VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.pool.Exec(ctx, query, job.ID, job.Language, job.Code, job.Input, job.Status, job.CreatedAt)
	return err
}

func (r *PostgresRepository) UpdateJob(ctx context.Context, job *models.Job) error {
	query := `UPDATE jobs SET status = $1, output = $2, error = $3, duration = $4, finished_at = $5 
			  WHERE id = $6`
	_, err := r.pool.Exec(ctx, query, job.Status, job.Output, job.Error, job.Duration, job.FinishedAt, job.ID)
	return err
}

func (r *PostgresRepository) GetJob(ctx context.Context, id string) (*models.Job, error) {
	query := `SELECT id, language, code, input, status, output, error, duration, created_at, finished_at 
			  FROM jobs WHERE id = $1`
	var job models.Job
	var output, errStr, input *string
	var duration *float64
	var finishedAt *time.Time
	
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&job.ID, &job.Language, &job.Code, &input, &job.Status, 
		&output, &errStr, &duration, &job.CreatedAt, &finishedAt,
	)
	if err != nil {
		return nil, err
	}
	
	if input != nil {
		job.Input = *input
	}
	if output != nil {
		job.Output = *output
	}
	if errStr != nil {
		job.Error = *errStr
	}
	if duration != nil {
		job.Duration = *duration
	}
	if finishedAt != nil {
		job.FinishedAt = *finishedAt
	}
	return &job, nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

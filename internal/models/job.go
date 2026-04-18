package models

import (
	"time"
)

// Validation constants
const (
	MaxCodeSize   = 10 * 1024 * 1024      // 10MB max code size
	MaxOutputSize = 5 * 1024 * 1024       // 5MB max output
	MaxInputSize  = 1 * 1024 * 1024       // 1MB max input
	MaxErrorSize  = 512 * 1024            // 512KB max error message
	MaxJobIDLen   = 36                    // UUID length
	DefaultTimeout = 10                   // seconds
)

type Language string

const (
	Go         Language = "go"
	Python     Language = "python"
	JavaScript Language = "javascript"
)

type JobStatus string

const (
	Pending   JobStatus = "pending"
	Running   JobStatus = "running"
	Completed JobStatus = "completed"
	Failed    JobStatus = "failed"
	Timeout   JobStatus = "timeout"
)

type Job struct {
	ID         string    `json:"id"`
	Language   Language  `json:"language"`
	Code       string    `json:"code"`
	Input      string    `json:"input"`
	Status     JobStatus `json:"status"`
	Output     string    `json:"output"`
	Error      string    `json:"error"`
	Duration   float64   `json:"duration"` // in seconds
	CreatedAt  time.Time `json:"created_at"`
	FinishedAt time.Time `json:"finished_at,omitempty"`
}

type ExecuteRequest struct {
	Language Language `json:"language" validate:"required"`
	Code     string   `json:"code" validate:"required"`
	Input    string   `json:"input"`
}

type ExecuteResponse struct {
	JobID string `json:"job_id"`
}

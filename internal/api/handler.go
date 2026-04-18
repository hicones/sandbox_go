package api

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/hicones/sandbox-go/internal/health"
	"github.com/hicones/sandbox-go/internal/limiter"
	"github.com/hicones/sandbox-go/internal/models"
	"github.com/hicones/sandbox-go/internal/queue"
	"github.com/hicones/sandbox-go/internal/storage"
	"github.com/hicones/sandbox-go/pkg/logger"
	"go.uber.org/zap"
)

type Server struct {
	repo       storage.Repository
	queue      queue.Queue
	healthMon  *health.Monitor
	rateLimiter *limiter.RateLimiter
}

func NewServer(repo storage.Repository, queue queue.Queue) *Server {
	return &Server{
		repo:         repo,
		queue:        queue,
		healthMon:    health.NewMonitor(),
		rateLimiter:  limiter.NewRateLimiter(100, 10), // 100 tokens, 10 tokens/sec
	}
}

// RegisterHealthCheck adds a health checker to the monitor
func (s *Server) RegisterHealthCheck(name string, checker health.Checker) {
	s.healthMon.Register(name, checker)
}

func (s *Server) SetupRoutes(app *fiber.App) {
	app.Post("/execute", s.HandleExecute)
	app.Get("/status/:id", s.HandleGetStatus)
	app.Get("/result/:id", s.HandleGetResult)
	app.Get("/metrics", s.HandleMetrics)
	
	// Health check endpoints
	app.Get("/health", s.HandleHealth)
	app.Get("/ready", s.HandleReady)
}

func (s *Server) HandleMetrics(c *fiber.Ctx) error {
	// Return Prometheus metrics (text format)
	// In production, use a proper Prometheus exporter library
	c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	return c.SendString("# HELP go_goroutines Number of goroutines that currently exist.\n# TYPE go_goroutines gauge\ngo_goroutines 1\n")
}

func (s *Server) HandleExecute(c *fiber.Ctx) error {
	var req models.ExecuteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	// Validate language
	if req.Language != models.Go && req.Language != models.Python && req.Language != models.JavaScript {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "unsupported language"})
	}

	// Validate code size
	if len(req.Code) > models.MaxCodeSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "code exceeds maximum size",
			"max":   models.MaxCodeSize,
			"size":  len(req.Code),
		})
	}

	// Validate input size
	if len(req.Input) > models.MaxInputSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "input exceeds maximum size",
			"max":   models.MaxInputSize,
			"size":  len(req.Input),
		})
	}

	if len(req.Code) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "code cannot be empty"})
	}

	jobID := uuid.New().String()
	job := &models.Job{
		ID:        jobID,
		Language:  req.Language,
		Code:      req.Code,
		Input:     req.Input,
		Status:    models.Pending,
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateJob(c.Context(), job); err != nil {
		logger.Log.Error("failed to create job in repo", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to store job"})
	}

	if err := s.queue.Push(c.Context(), jobID); err != nil {
		logger.Log.Error("failed to push job to queue", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to queue job"})
	}

	return c.Status(fiber.StatusAccepted).JSON(models.ExecuteResponse{JobID: jobID})
}

func (s *Server) HandleGetStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	job, err := s.repo.GetJob(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "job not found"})
	}

	return c.JSON(fiber.Map{"id": job.ID, "status": job.Status})
}

func (s *Server) HandleGetResult(c *fiber.Ctx) error {
	id := c.Params("id")
	job, err := s.repo.GetJob(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "job not found"})
	}

	if job.Status != models.Completed && job.Status != models.Failed && job.Status != models.Timeout {
		return c.Status(fiber.StatusProcessing).JSON(fiber.Map{"error": "job not finished", "status": job.Status})
	}

	return c.JSON(job)
}

func (s *Server) HandleHealth(c *fiber.Ctx) error {
	// Run health checks
	results := s.healthMon.CheckAll(c.Context())
	
	return c.JSON(fiber.Map{
		"status":  "ok",
		"checks":  results,
	})
}

func (s *Server) HandleReady(c *fiber.Ctx) error {
	if !s.healthMon.IsReady() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status": "not ready",
			"checks": s.healthMon.GetResults(),
		})
	}
	
	return c.JSON(fiber.Map{
		"status": "ready",
		"checks": s.healthMon.GetResults(),
	})
}

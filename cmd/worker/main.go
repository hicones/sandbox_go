package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hicones/sandbox-go/internal/executor"
	"github.com/hicones/sandbox-go/internal/queue"
	"github.com/hicones/sandbox-go/internal/storage"
	"github.com/hicones/sandbox-go/internal/worker"
	"github.com/hicones/sandbox-go/pkg/logger"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Log.Sync()

	if err := godotenv.Load(); err != nil {
		logger.Log.Info("no .env file found, using environment variables")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Setup graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Storage
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/sandbox?sslmode=disable"
	}
	repo, err := storage.NewPostgresRepository(ctx, dbURL)
	if err != nil {
		logger.Log.Fatal("failed to connect to postgres", zap.Error(err))
	}

	// Queue
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: redisURL})
	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Log.Fatal("failed to connect to redis", zap.Error(err))
	}
	jobQueue := queue.NewRedisQueue(rdb, "jobs")

	// Executor
	dockerExecutor, err := executor.NewDockerExecutor()
	if err != nil {
		logger.Log.Fatal("failed to initialize docker executor", zap.Error(err))
	}

	// Deadletter Queue
	deadQueue := queue.NewRedisDeadLetterQueue(rdb, "dead_jobs")

	// Processor
	processor := worker.NewProcessor(repo, jobQueue, dockerExecutor, deadQueue)
	
	logger.Log.Info("Worker starting")
	processor.Start(ctx)
	
	// Wait for graceful shutdown
	<-shutdownCtx.Done()
	logger.Log.Info("Worker shutdown completed")
}

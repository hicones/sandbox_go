package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/hicones/sandbox-go/internal/api"
	"github.com/hicones/sandbox-go/internal/health"
	"github.com/hicones/sandbox-go/internal/queue"
	"github.com/hicones/sandbox-go/internal/storage"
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

	ctx := context.Background()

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

	// Server
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	server := api.NewServer(repo, jobQueue)
	
	// Register health checks
	server.RegisterHealthCheck("database", health.NewDatabaseChecker("postgres", func(ctx context.Context) error {
		return repo.Ping(ctx)
	}))
	server.RegisterHealthCheck("redis", health.NewRedisChecker("redis", func(ctx context.Context) error {
		return rdb.Ping(ctx).Err()
	}))
	
	server.SetupRoutes(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Log.Info("API Gateway starting", zap.String("port", port))
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		logger.Log.Fatal("failed to start server", zap.Error(err))
	}
}

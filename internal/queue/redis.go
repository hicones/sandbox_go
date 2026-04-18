package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Queue interface {
	Push(ctx context.Context, jobID string) error
	Pop(ctx context.Context) (string, error)
}

type DeadLetterQueue interface {
	Push(ctx context.Context, jobID string) error
	Pop(ctx context.Context) (string, error)
	List(ctx context.Context, count int64) ([]string, error)
}

type RedisQueue struct {
	client *redis.Client
	key    string
}

func NewRedisQueue(client *redis.Client, key string) *RedisQueue {
	return &RedisQueue{
		client: client,
		key:    key,
	}
}

func (q *RedisQueue) Push(ctx context.Context, jobID string) error {
	return q.client.LPush(ctx, q.key, jobID).Err()
}

func (q *RedisQueue) Pop(ctx context.Context) (string, error) {
	result, err := q.client.BRPop(ctx, 0, q.key).Result()
	if err != nil {
		return "", err
	}
	// BRPop returns [key, value]
	return result[1], nil
}

// RedisDeadLetterQueue for tracking failed jobs
type RedisDeadLetterQueue struct {
	client *redis.Client
	key    string
}

func NewRedisDeadLetterQueue(client *redis.Client, key string) *RedisDeadLetterQueue {
	return &RedisDeadLetterQueue{
		client: client,
		key:    key,
	}
}

func (q *RedisDeadLetterQueue) Push(ctx context.Context, jobID string) error {
	return q.client.LPush(ctx, q.key, jobID).Err()
}

func (q *RedisDeadLetterQueue) Pop(ctx context.Context) (string, error) {
	result, err := q.client.RPop(ctx, q.key).Result()
	if err != nil {
		return "", err
	}
	return result, nil
}

func (q *RedisDeadLetterQueue) List(ctx context.Context, count int64) ([]string, error) {
	return q.client.LRange(ctx, q.key, 0, count-1).Val(), nil
}

package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	Client *redis.Client
}

func (q *RedisQueue) Push(queue string, payload string) error {
	return q.Client.LPush(context.Background(), queue, payload).Err()
}

func (q *RedisQueue) PopProcessing(queue string, processing string) (string, error) {

	return q.Client.BLMove(
		context.Background(),
		queue,
		processing,
		"RIGHT",
		"LEFT",
		0,
	).Result()
}

func (q *RedisQueue) Ack(processing string, job string) error {

	ctx := context.Background()

	return q.Client.LRem(ctx, processing, 1, job).Err()
}

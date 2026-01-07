package queue

import (
	"context"

	redisClient "github.com/redis/go-redis/v9"
)

type MetricsQueue struct {
	rdb    *redisClient.Client
	stream string
}

func NewMetricsQueue(rdb *redisClient.Client) *MetricsQueue {
	return &MetricsQueue{
		rdb:    rdb,
		stream: "stream:weather-metrics",
	}
}

// Publish metric to queue
func (q *MetricsQueue) Publish(ctx context.Context, values map[string]any) error {
	return q.rdb.XAdd(ctx, &redisClient.XAddArgs{
		Stream: q.stream,
		Values: values,
	}).Err()
}

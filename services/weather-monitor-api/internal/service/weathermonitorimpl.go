package service

import (
	"context"
	"encoding/json"
	"fmt"

	redisClient "github.com/redis/go-redis/v9"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/models"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/queue"
)

type WeatherMonitorServiceImpl struct {
	redis *redisClient.Client
	queue *queue.MetricsQueue
}

// Constructor
func NewWeatherMonitorService(r *redisClient.Client, queue *queue.MetricsQueue) WeatherMonitorService {
	return &WeatherMonitorServiceImpl{redis: r, queue: queue}
}

// Redis key pattern
func redisKey(Id string) string {
	return fmt.Sprintf("weather:%d:latest", Id)
}

// Save metric
func (s *WeatherMonitorServiceImpl) SetWeatherMetric(ctx context.Context, metric models.WeatherMetric) error {
	data, err := json.Marshal(metric)
	if err != nil {
		return err
	}

	// set to cache
	if err := s.redis.Set(ctx, redisKey(metric.ID), data, 0).Err(); err != nil {
		return err
	}

	// Publish to queue (async ingestion)
	s.queue.Publish(ctx, map[string]any{
		"id":       metric.ID,
		"name":     metric.Name,
		"temp":     metric.Temp,
		"wind":     metric.Wind,
		"humidity": metric.Humidity,
	})

	return nil
}

// Get metric
func (s *WeatherMonitorServiceImpl) GetWeatherMetric(ctx context.Context, Id string) (models.WeatherMetric, error) {
	data, err := s.redis.Get(ctx, redisKey(Id)).Result()
	if err != nil {
		return models.WeatherMetric{}, err
	}

	var metric models.WeatherMetric
	if err := json.Unmarshal([]byte(data), &metric); err != nil {
		return models.WeatherMetric{}, err
	}

	return metric, nil
}

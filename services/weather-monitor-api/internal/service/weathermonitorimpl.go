package service

import (
	"context"
	"encoding/json"
	"fmt"

	redisClient "github.com/redis/go-redis/v9"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/models"
)

type WeatherMonitorServiceImpl struct {
	redis *redisClient.Client
}

// Constructor
func NewWeatherMonitorService(r *redisClient.Client) WeatherMonitorService {
	return &WeatherMonitorServiceImpl{redis: r}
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

	return s.redis.Set(ctx, redisKey(metric.ID), data, 0).Err()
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

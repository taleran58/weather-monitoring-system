package service

import (
	"context"

	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/models"
)

// WeatherMonitorService defines the business logic contract.
type WeatherMonitorService interface {
	// GetWeatherMetric returns the latest metric for a location
	GetWeatherMetric(ctx context.Context, Id string) (models.WeatherMetric, error)

	// SetWeatherMetric saves a new metric
	SetWeatherMetric(ctx context.Context, metric models.WeatherMetric) error
}

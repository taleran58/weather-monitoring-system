package service

import (
	models "github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/models"
)

type WeatherMonitorService struct{}

func NewWeatherMonitorService() *WeatherMonitorService {
	return &WeatherMonitorService{}
}

func (s *WeatherMonitorService) GetWeatherMonitor(id string) (any, error) {
	return map[string]string{
		"id":   id,
		"name": "Eran",
	}, nil
}

func AddWeatherMetric(m models.WeatherMetric) models.WeatherMetric {
	return m
}

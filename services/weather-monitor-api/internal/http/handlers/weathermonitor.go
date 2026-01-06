package handlers

import (
	"encoding/json"
	"net/http"

	models "github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/models"
)

type WeatherMonitorHandler struct {
	service WeatherMonitorService
}

type WeatherMonitorService interface {
	GetWeatherMonitor(id string) (any, error)
}

func NewWeatherMonitorHandler(s WeatherMonitorService) *WeatherMonitorHandler {
	return &WeatherMonitorHandler{service: s}
}

func (h *WeatherMonitorHandler) GetWeatherMonitor(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.GetWeatherMonitor("123")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// POST /metric
func (h *WeatherMonitorHandler) SetWeatherMetric(w http.ResponseWriter, r *http.Request) {
	var metric models.WeatherMetric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(metric)
}

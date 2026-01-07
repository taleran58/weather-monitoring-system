package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/models"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/service"
)

// Handler depends on the service interface
type WeatherMonitorHandler struct {
	service service.WeatherMonitorService
}

// Constructor
func NewWeatherMonitorHandler(s service.WeatherMonitorService) *WeatherMonitorHandler {
	return &WeatherMonitorHandler{service: s}
}

// GET /metrics/{location}
func (h *WeatherMonitorHandler) GetWeatherMetric(w http.ResponseWriter, r *http.Request) {
	identifier := chi.URLParam(r, "id") // lowercase matches chi route
	metric, err := h.service.GetWeatherMetric(r.Context(), identifier)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metric)
}

// POST /metrics
func (h *WeatherMonitorHandler) SetWeatherMetric(w http.ResponseWriter, r *http.Request) {
	var metric models.WeatherMetric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.service.SetWeatherMetric(r.Context(), metric); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

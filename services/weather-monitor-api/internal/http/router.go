package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/http/handlers"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/service"
)

func NewRouter() http.Handler {
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Health check
	r.Get("/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("beat ok"))
	})

	// weather service
	weatherMonitorService := service.NewWeatherMonitorService()
	weatherMonitorHandler := handlers.NewWeatherMonitorHandler(weatherMonitorService)

	r.Get("/weatherMonitorService/{id}", weatherMonitorHandler.GetWeatherMonitor)
	r.Post("/metric", weatherMonitorHandler.SetWeatherMetric)
	return r
}

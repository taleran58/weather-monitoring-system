package main

import (
	"log"
	"net/http"
	"os"
	"time"

	apphttp "github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/http"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/queue"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/redis"
	"github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 1. Init Redis (fail fast if unavailable)
	redisClient := redis.NewClient()
	metricsQueue := queue.NewMetricsQueue(redisClient)

	// 2. Init services
	weatherService := service.NewWeatherMonitorService(redisClient, metricsQueue)

	// 3. Init router with dependencies
	router := apphttp.NewRouter(weatherService)

	// 4. HTTP server
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Starting weather-monitor-api server on :%s\n", port)
	log.Fatal(server.ListenAndServe())
}

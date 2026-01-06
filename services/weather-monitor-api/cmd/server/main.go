package main

import (
	"log"
	"net/http"
	"os"
	"time"

	apphttp "github.com/taleran58/weather-monitoring-system/services/weather-monitor-api/internal/http"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      apphttp.NewRouter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Starting weather-monitor-api server on :%s\n", port)
	log.Fatal(server.ListenAndServe())
}

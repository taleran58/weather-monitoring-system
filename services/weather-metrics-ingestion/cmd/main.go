package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/taleran58/weather-monitoring-system/services/weather-metrics-ingestion/internal/worker"

	_ "github.com/lib/pq"
)

func main() {
	ctx := context.Background()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	conStr := getConnectionString()

	db, err := sql.Open("postgres", conStr)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}

	// Wait for DB to be ready
	for i := 0; i < 5; i++ {
		if err := db.Ping(); err == nil {
			break
		}
		log.Println("Waiting for Postgres...")
		time.Sleep(2 * time.Second)
	}

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	ingestor := worker.NewIngestor(rdb, db)
	ingestor.Run(ctx)
}

func getConnectionString() string {
	dbHost := os.Getenv("POSTGRES_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbPort := os.Getenv("POSTGRES_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbUser := os.Getenv("POSTGRES_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbPass := os.Getenv("POSTGRES_PASSWORD")
	if dbPass == "" {
		dbPass = "postgres"
	}
	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		dbName = "weather-metrics"
	}

	return "host=" + dbHost + " port=" + dbPort + " user=" + dbUser + " password=" + dbPass + " dbname=" + dbName + " sslmode=disable"
}

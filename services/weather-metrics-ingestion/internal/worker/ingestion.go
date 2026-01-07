package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type WeatherMetric struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Temp     int    `json:"temp,string"`
	Wind     int    `json:"wind,string"`
	Humidity int    `json:"humidity,string"`
}

type Ingestor struct {
	rdb        *redis.Client
	streamName string
	groupName  string
	consumerID string
	db         *sql.DB
}

func NewIngestor(rdb *redis.Client, db *sql.DB) *Ingestor {
	return &Ingestor{
		rdb:        rdb,
		streamName: "stream:weather-metrics",
		groupName:  "weather-workers",
		consumerID: "worker-1",
		db:         db,
	}
}

func (i *Ingestor) Run(ctx context.Context) {
	// Create consumer group if it doesn't exist
	err := i.rdb.XGroupCreateMkStream(ctx, i.streamName, i.groupName, "$").Err()
	if err != nil {
		if !strings.Contains(err.Error(), "BUSYGROUP") {
			log.Fatalf("failed to create consumer group: %v", err)
		}
	}

	log.Println("Worker started, listening for messages...")

	for {
		// Read from stream
		streams, err := i.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    i.groupName,
			Consumer: i.consumerID,
			Streams:  []string{i.streamName, ">"},
			Block:    5 * time.Second,
			Count:    10,
		}).Result()

		if err != nil && err != redis.Nil {
			log.Println("Error reading from stream:", err)
			time.Sleep(time.Second)
			continue
		}

		for _, stream := range streams {
			for _, message := range stream.Messages {
				// Redis returns map[string]interface{}
				dataBytes, _ := json.Marshal(message.Values)
				var metric WeatherMetric
				if err := json.Unmarshal(dataBytes, &metric); err != nil {
					log.Println("Invalid metric:", err)
					continue
				}

				// Insert into PostgreSQL
				if err := i.insertMetric(metric); err != nil {
					log.Println("DB insert error:", err)
					continue
				}

				// Acknowledge the message
				i.rdb.XAck(ctx, i.streamName, i.groupName, message.ID)
			}
		}
	}
}

func (i *Ingestor) insertMetric(m WeatherMetric) error {
	query := `
		INSERT INTO weather_metrics (id, name, temp, wind, humidity)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET temp = EXCLUDED.temp,
		    wind = EXCLUDED.wind,
		    humidity = EXCLUDED.humidity;
	`
	_, err := i.db.Exec(query, m.ID, m.Name, m.Temp, m.Wind, m.Humidity)
	return err
}

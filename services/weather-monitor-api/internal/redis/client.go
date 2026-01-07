package redis

import (
	"context"
	"log"
	"os"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

func NewClient() *goredis.Client {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	rdb := goredis.NewClient(&goredis.Options{
		Addr:        addr,
		DialTimeout: 5 * time.Second,
	})

	// Retry loop
	for i := 1; i <= 10; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := rdb.Ping(ctx).Err()
		cancel()

		if err == nil {
			log.Printf("✅ Connected to Redis at %s", addr)
			return rdb
		}

		log.Printf("⏳ Waiting for Redis (%d/10): %v", i, err)
		time.Sleep(2 * time.Second)
	}

	log.Fatal("❌ Redis not reachable after multiple attempts")
	return nil
}

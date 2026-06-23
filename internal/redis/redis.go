package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

func New(url string) (*goredis.Client, error) {
	cfg, err := goredis.ParseURL(url)
	if err != nil {
		return nil, err
	}

	var client *goredis.Client

	maxRetries := 10

	for i := 1; i <= maxRetries; i++ {
		log.Printf("⏳ Redis connecting (%d/%d)...\n", i, maxRetries)

		client = goredis.NewClient(cfg)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := client.Ping(ctx).Err()
		cancel()

		if err == nil {
			log.Println("✅ Redis connected")
			return client, nil
		}

		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("redis unavailable after %d retries", maxRetries)
}

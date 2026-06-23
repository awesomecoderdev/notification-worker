package config

import "notification-worker/pkg/env"

type Config struct {
	REDIS_URL  string
	DB_NAME    string
	PROJECT_ID string

	WORKERS   int
	CONSUMERS int

	BATCH_SIZE                int
	CHANNEL_SIZE              int
	FLUSH_EVERY_MS            int
	MAX_FCM_CONCURRENCY       int
	MAX_FCM_CONCURRENCY_BURST int
}

func Load() *Config {
	return &Config{
		DB_NAME:    env.Get("DB_NAME", "notifications"),
		REDIS_URL:  env.Get("REDIS_URL", "redis://localhost:6379"),
		PROJECT_ID: env.Get("PROJECT_ID", ""),
		WORKERS:    env.Get("WORKERS", 10),
		CONSUMERS:  env.Get("CONSUMERS", 1),

		BATCH_SIZE:                env.Get("BATCH_SIZE", 100),
		CHANNEL_SIZE:              env.Get("CHANNEL_SIZE", 1000),
		FLUSH_EVERY_MS:            env.Get("FLUSH_EVERY_MS", 1000),
		MAX_FCM_CONCURRENCY:       env.Get("MAX_FCM_CONCURRENCY", 50),
		MAX_FCM_CONCURRENCY_BURST: env.Get("MAX_FCM_CONCURRENCY_BURST", 100),
	}
}

package cache

import (
	"context"
	"log/slog"

	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/deps"
	"github.com/redis/go-redis/v9"
)

func Open(ctx context.Context, cfg config.Config, logger *slog.Logger) (*redis.Client, deps.Status, error) {
	if cfg.RedisAddr == "" {
		logger.Info("redis disabled: REDIS_ADDR is empty")
		return nil, deps.Status{
			Enabled: false,
			State:   deps.StateDisabled,
		}, nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, deps.Status{
			Enabled: true,
			State:   deps.StateFailed,
		}, err
	}

	logger.Info("redis connected")
	return client, deps.Status{
		Enabled: true,
		State:   deps.StateReady,
	}, nil
}

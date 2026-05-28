package db

import (
	"context"
	"log/slog"

	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/deps"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, cfg config.Config, logger *slog.Logger) (*pgxpool.Pool, deps.Status, error) {
	if cfg.PostgresDSN == "" {
		logger.Info("postgres disabled: POSTGRES_DSN is empty")
		return nil, deps.Status{
			Enabled: false,
			State:   deps.StateDisabled,
		}, nil
	}

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, deps.Status{
			Enabled: true,
			State:   deps.StateFailed,
		}, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, deps.Status{
			Enabled: true,
			State:   deps.StateFailed,
		}, err
	}

	logger.Info("postgres connected")
	return pool, deps.Status{
		Enabled: true,
		State:   deps.StateReady,
	}, nil
}

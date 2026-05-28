package logging

import (
	"log/slog"
	"os"
	"strings"

	"dianzhu/backend/internal/shared/config"
)

func New(cfg config.Config) *slog.Logger {
	options := &slog.HandlerOptions{
		Level: resolveLevel(cfg.LogLevel),
	}

	var handler slog.Handler
	if cfg.Env == "local" {
		handler = slog.NewTextHandler(os.Stdout, options)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, options)
	}

	return slog.New(handler).With(
		"service", cfg.Name,
		"version", cfg.Version,
		"environment", cfg.Env,
	)
}

func resolveLevel(value string) slog.Level {
	switch strings.ToUpper(value) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"dianzhu/backend/internal/shared/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type migration struct {
	Version string
	Path    string
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "up" {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/migrate up")
		os.Exit(1)
	}

	cfg := config.Load()
	if cfg.PostgresDSN == "" {
		fmt.Fprintln(os.Stderr, "POSTGRES_DSN is required for migrations")
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open postgres failed: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := ensureSchemaMigrations(ctx, pool); err != nil {
		fmt.Fprintf(os.Stderr, "ensure schema_migrations failed: %v\n", err)
		os.Exit(1)
	}

	files, err := discoverMigrations(filepath.Join("migrations", "*.sql"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "discover migrations failed: %v\n", err)
		os.Exit(1)
	}

	for _, item := range files {
		applied, err := isApplied(ctx, pool, item.Version)
		if err != nil {
			fmt.Fprintf(os.Stderr, "check migration %s failed: %v\n", item.Version, err)
			os.Exit(1)
		}
		if applied {
			logger.Info("skip migration", "version", item.Version)
			continue
		}

		if err := applyMigration(ctx, pool, item); err != nil {
			fmt.Fprintf(os.Stderr, "apply migration %s failed: %v\n", item.Version, err)
			os.Exit(1)
		}
		logger.Info("applied migration", "version", item.Version, "path", item.Path)
	}
}

func discoverMigrations(pattern string) ([]migration, error) {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}

	items := make([]migration, 0, len(matches))
	for _, match := range matches {
		base := filepath.Base(match)
		version := strings.TrimSuffix(base, filepath.Ext(base))
		items = append(items, migration{
			Version: version,
			Path:    match,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Version < items[j].Version
	})

	return items, nil
}

func ensureSchemaMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
		  version TEXT PRIMARY KEY,
		  applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

func isApplied(ctx context.Context, pool *pgxpool.Pool, version string) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`,
		version,
	).Scan(&exists)
	return exists, err
}

func applyMigration(ctx context.Context, pool *pgxpool.Pool, item migration) error {
	content, err := os.ReadFile(item.Path)
	if err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, string(content)); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version) VALUES ($1)`,
		item.Version,
	); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

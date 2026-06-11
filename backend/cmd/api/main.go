package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	httpapi "dianzhu/backend/api/http"
	localfoodhandler "dianzhu/backend/internal/localfood/handler"
	localfoodrepository "dianzhu/backend/internal/localfood/repository"
	localfoodservice "dianzhu/backend/internal/localfood/service"
	profilehandler "dianzhu/backend/internal/profile/handler"
	profileservice "dianzhu/backend/internal/profile/service"
	"dianzhu/backend/internal/shared/cache"
	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/db"
	"dianzhu/backend/internal/shared/deps"
	"dianzhu/backend/internal/shared/logging"
	"dianzhu/backend/internal/user"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg)
	if err := cfg.ValidateRuntime(); err != nil {
		logger.Error("invalid runtime configuration", "error", err)
		os.Exit(1)
	}
	ctx := context.Background()

	pgPool, postgresStatus, err := db.Open(ctx, cfg, logger)
	if err != nil {
		logger.Error("failed to initialize postgres", "error", err)
		os.Exit(1)
	}
	if pgPool != nil {
		defer pgPool.Close()
	}

	redisClient, redisStatus, err := cache.Open(ctx, cfg, logger)
	if err != nil {
		logger.Error("failed to initialize redis", "error", err)
		os.Exit(1)
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	var localFoodRepository localfoodservice.Repository
	if pgPool != nil {
		localFoodRepository = localfoodrepository.NewPostgresRepository(pgPool)
	} else {
		localFoodRepository = localfoodrepository.NewDefaultMemoryRepository()
	}
	localFoodHandler := localfoodhandler.New(localfoodservice.New(localFoodRepository))

	userStore := user.NewStore()
	profileHandler := profilehandler.New(profileservice.New(userStore))

	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           cfg,
		Logger:           logger,
		PostgresStatus:   deps.Status(postgresStatus),
		RedisStatus:      deps.Status(redisStatus),
		LocalFoodHandler: localFoodHandler,
		ProfileHandler:   profileHandler,
	})

	server := &http.Server{
		Addr:           ":" + cfg.Port,
		Handler:        router,
		ReadTimeout:    cfg.ReadTimeout,
		WriteTimeout:   cfg.WriteTimeout,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		logger.Info("starting http server", "addr", server.Addr, "env", cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	logger.Info("shutting down http server")
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}

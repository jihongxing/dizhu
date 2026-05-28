package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	httpapi "dianzhu/backend/api/http"
	arrivalhandler "dianzhu/backend/internal/arrival/handler"
	arrivalservice "dianzhu/backend/internal/arrival/service"
	contenthandler "dianzhu/backend/internal/content/handler"
	contentservice "dianzhu/backend/internal/content/service"
	opsadminhandler "dianzhu/backend/internal/ops_admin/handler"
	opsadminservice "dianzhu/backend/internal/ops_admin/service"
	"dianzhu/backend/internal/place/handler"
	"dianzhu/backend/internal/place/repository"
	"dianzhu/backend/internal/place/service"
	profilehandler "dianzhu/backend/internal/profile/handler"
	profileservice "dianzhu/backend/internal/profile/service"
	"dianzhu/backend/internal/runtime/state"
	"dianzhu/backend/internal/shared/cache"
	"dianzhu/backend/internal/shared/config"
	"dianzhu/backend/internal/shared/db"
	"dianzhu/backend/internal/shared/deps"
	"dianzhu/backend/internal/shared/logging"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg)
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

	store := state.New()
	placeRepository := repository.NewMemoryRepository(store)
	placeService := service.New(placeRepository)
	placeHandler := handler.New(placeService)
	arrivalHandler := arrivalhandler.New(arrivalservice.New(store))
	contentHandler := contenthandler.New(contentservice.New(store))
	profileHandler := profilehandler.New(profileservice.New(store))
	opsAdminHandler := opsadminhandler.New(opsadminservice.New(store))

	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:          cfg,
		Logger:          logger,
		PostgresStatus:  deps.Status(postgresStatus),
		RedisStatus:     deps.Status(redisStatus),
		PlaceHandler:    placeHandler,
		ArrivalHandler:  arrivalHandler,
		ContentHandler:  contentHandler,
		ProfileHandler:  profileHandler,
		OpsAdminHandler: opsAdminHandler,
	})

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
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

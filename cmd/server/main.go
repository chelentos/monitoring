package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chelentos/monitoring/internal/config"
	"github.com/chelentos/monitoring/internal/handler"
	"github.com/chelentos/monitoring/internal/middleware"
	"github.com/chelentos/monitoring/internal/repository"
	"github.com/chelentos/monitoring/internal/service"
	"github.com/go-chi/chi/v5"
	chimiddlware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatal(err)
	}

	defer logger.Sync()

	cfg, parseErr := config.ParseServerConfig(os.Args[1:])
	if parseErr != nil {
		logger.Fatal(parseErr.Error())
	}

	pool, err := pgxpool.New(ctx, cfg.Dsn)
	if err != nil {
		logger.Fatal(err.Error())
	}
	defer pool.Close()

	r := chi.NewRouter()

	storage, err := repository.LoadStorage(cfg.FileStoragePath, cfg.Restore)
	if err != nil {
		logger.Fatal(err.Error())
	}

	var metricsService *service.MetricsService
	if cfg.StoreSeconds == 0 {
		metricsService = service.NewMetricsService(storage, cfg.FileStoragePath)
	} else {
		metricsService = service.NewMetricsService(storage, "")
	}

	r.Use(middleware.WithLogger(logger))
	r.Use(chimiddlware.StripSlashes)
	r.Use(middleware.WithCompress(logger))
	r.Use(middleware.WithDecompress)

	r.Post("/update/{type}/{name}/{value}", handler.UpdateMetricHandler(metricsService))
	r.Post("/update", handler.UpdateMetricJSONHandler(metricsService))
	r.Get("/value/{type}/{name}", handler.GetMetricHandler(metricsService))
	r.Post("/value", handler.GetMetricJSONHandler(metricsService))
	r.Get("/", handler.GetAllMetricHandler(metricsService, logger))
	r.Get("/ping", handler.Ping(pool))

	logger.Info("Running server on", zap.String("address", cfg.Address))

	var snapshotDone chan struct{}
	if cfg.StoreSeconds > 0 {
		snapshotDone = make(chan struct{})
		go func() {
			defer close(snapshotDone)
			storeTicker := time.NewTicker(time.Duration(cfg.StoreSeconds) * time.Second)
			defer storeTicker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-storeTicker.C:
					if snapshotErr := metricsService.Snapshot(cfg.FileStoragePath); snapshotErr != nil {
						logger.Error("failed to save metrics", zap.Error(snapshotErr))
					}
				}
			}
		}()
	}

	server := &http.Server{Addr: cfg.Address, Handler: r}

	shutdownDone := make(chan error, 1)
	go func() {
		<-ctx.Done()
		stop()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		shutdownDone <- server.Shutdown(shutdownCtx)
	}()

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal("failed to serve HTTP", zap.Error(err))
	}
	if err := <-shutdownDone; err != nil {
		logger.Fatal("failed to shut down HTTP server", zap.Error(err))
	}
	if snapshotDone != nil {
		<-snapshotDone
	}
	if cfg.FileStoragePath != "" {
		if err := metricsService.Snapshot(cfg.FileStoragePath); err != nil {
			logger.Fatal("failed to save final metrics snapshot", zap.Error(err))
		}
	}
}

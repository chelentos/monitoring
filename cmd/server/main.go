package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/chelentos/monitoring/internal/config"
	"github.com/chelentos/monitoring/internal/handler"
	"github.com/chelentos/monitoring/internal/middleware"
	"github.com/chelentos/monitoring/internal/repository"
	"github.com/chelentos/monitoring/internal/service"
	"github.com/go-chi/chi/v5"
	chimiddlware "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatal(err)
	}

	defer logger.Sync()

	cfg, parseErr := config.ParseServerConfig(os.Args[1:])
	if parseErr != nil {
		log.Fatal(parseErr)
		return
	}

	r := chi.NewRouter()

	var storage *repository.MemStorage
	if cfg.Restore {
		initMetrics, err := repository.ReadFromFile(cfg.FileStoragePath)
		if err != nil && errors.Is(err, os.ErrNotExist) == false {
			log.Fatal(err)
		}

		storage = repository.InitMemStorage(initMetrics)
	} else {
		storage = repository.InitMemStorage(nil)
	}

	var metricsService *service.MetricsService
	if cfg.StoreSeconds == 0 {
		metricsService = service.NewMetricsService(storage, cfg.FileStoragePath)
	} else {
		metricsService = service.NewMetricsService(storage, "")
	}

	r.Use(middleware.WithLogger(logger))
	r.Use(chimiddlware.StripSlashes)
	r.Use(middleware.WithCompress)
	r.Use(middleware.WithDecompress)

	r.Post("/update/{type}/{name}/{value}", handler.UpdateMetricHandler(metricsService))
	r.Post("/update", handler.UpdateMetricJSONHandler(metricsService))
	r.Get("/value/{type}/{name}", handler.GetMetricHandler(metricsService))
	r.Post("/value", handler.GetMetricJSONHandler(metricsService))
	r.Get("/", handler.GetAllMetricHandler(metricsService))

	log.Println("Running server on", cfg.Address)

	if cfg.StoreSeconds > 0 {
		go func() {
			storeTicker := time.NewTicker(time.Duration(cfg.StoreSeconds) * time.Second)

			defer storeTicker.Stop()

			for range storeTicker.C {
				if snapshotErr := metricsService.Snapshot(cfg.FileStoragePath); snapshotErr != nil {
					logger.Error("failed to save metrics", zap.Error(snapshotErr))
				}
			}
		}()
	}

	err = http.ListenAndServe(cfg.Address, r)
	if err != nil {
		log.Fatal(err)
	}
}

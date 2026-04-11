package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/shun-ideguchi/hls-mini-platform/internal/adapter/ffmpeg"
	"github.com/shun-ideguchi/hls-mini-platform/internal/config"
	"github.com/shun-ideguchi/hls-mini-platform/internal/database"
	"github.com/shun-ideguchi/hls-mini-platform/internal/repository/postgres"
	"github.com/shun-ideguchi/hls-mini-platform/internal/usecase"
	"github.com/shun-ideguchi/hls-mini-platform/internal/worker"
)

func main() {
	// Load shared runtime settings for the worker and ffmpeg adapter.
	cfg := config.Load()

	db, err := database.OpenPostgres(cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer db.Close()

	videoRepository := postgres.NewVideoRepository(db)
	jobRepository := postgres.NewTranscodeJobRepository(db)
	transcodeService := usecase.NewTranscodeService(
		videoRepository,
		jobRepository,
		ffmpeg.NewAdapter(cfg.FFmpegBinary),
		cfg.InputDir,
		cfg.OutputDir,
	)

	// Stop the worker gracefully when the container receives a termination signal.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Compose the polling worker with repositories and ffmpeg execution.
	service := worker.NewService(cfg.WorkerPollIntervalSeconds, transcodeService)

	log.Printf("worker starting with poll interval %ss", cfg.WorkerPollIntervalSeconds)
	if err := service.Start(ctx); err != nil {
		log.Fatalf("worker error: %v", err)
	}
}

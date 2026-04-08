package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/shun-ideguchi/hls-mini-platform/internal/adapter/ffmpeg"
	"github.com/shun-ideguchi/hls-mini-platform/internal/config"
	"github.com/shun-ideguchi/hls-mini-platform/internal/worker"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	service := worker.NewService(
		cfg,
		ffmpeg.NewAdapter(cfg.FFmpegBinary),
	)

	log.Printf("worker starting with poll interval %ss", cfg.WorkerPollIntervalSeconds)
	if err := service.Start(ctx); err != nil {
		log.Fatalf("worker error: %v", err)
	}
}

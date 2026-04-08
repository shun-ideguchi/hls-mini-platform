package worker

import (
	"context"
	"log"
	"strconv"
	"time"

	"github.com/shun-ideguchi/hls-mini-platform/internal/config"
	"github.com/shun-ideguchi/hls-mini-platform/internal/usecase"
)

type Service struct {
	config     config.Config
	transcoder usecase.Transcoder
}

func NewService(cfg config.Config, transcoder usecase.Transcoder) Service {
	return Service{
		config:     cfg,
		transcoder: transcoder,
	}
}

func (s Service) Start(ctx context.Context) error {
	interval := parsePollInterval(s.config.WorkerPollIntervalSeconds)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("worker scaffold ready: dsn=%s ffmpeg=%s", s.config.PostgresDSN(), s.transcoder.Binary())

	for {
		select {
		case <-ctx.Done():
			log.Println("worker shutting down")
			return nil
		case <-ticker.C:
			log.Println("worker poll tick: transcode_jobs polling scaffold is ready")
		}
	}
}

func parsePollInterval(raw string) time.Duration {
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		return 5 * time.Second
	}

	return time.Duration(seconds) * time.Second
}

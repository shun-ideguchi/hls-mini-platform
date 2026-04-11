package worker

import (
	"context"
	"log"
	"strconv"
	"time"

	"github.com/shun-ideguchi/hls-mini-platform/internal/usecase"
)

type Service struct {
	pollInterval time.Duration
	transcode    usecase.TranscodeService
}

func NewService(pollInterval string, transcode usecase.TranscodeService) Service {
	return Service{
		pollInterval: parsePollInterval(pollInterval),
		transcode:    transcode,
	}
}

func (s Service) Start(ctx context.Context) error {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("worker shutting down")
			return nil
		case <-ticker.C:
			// 一定間隔で DB を確認し、未処理の transcode_jobs があれば1件ずつ処理する。
			if err := s.transcode.ProcessNextQueued(ctx); err != nil {
				log.Printf("worker process error: %v", err)
			}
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

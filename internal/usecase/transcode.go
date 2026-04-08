package usecase

import (
	"context"

	"github.com/shun-ideguchi/hls-mini-platform/internal/domain"
	"github.com/shun-ideguchi/hls-mini-platform/internal/repository"
)

type Transcoder interface {
	Binary() string
	BuildHLSCommand(inputPath, outputDir string) []string
}

type TranscodeService struct {
	Videos     repository.VideoRepository
	Jobs       repository.TranscodeJobRepository
	Transcoder Transcoder
}

func NewTranscodeService(
	videos repository.VideoRepository,
	jobs repository.TranscodeJobRepository,
	transcoder Transcoder,
) TranscodeService {
	return TranscodeService{
		Videos:     videos,
		Jobs:       jobs,
		Transcoder: transcoder,
	}
}

func (s TranscodeService) Enqueue(ctx context.Context, video domain.Video, job domain.TranscodeJob) error {
	_ = ctx
	_ = video
	_ = job

	return nil
}

func (s TranscodeService) ProcessNextQueued(ctx context.Context) error {
	_ = ctx

	return nil
}

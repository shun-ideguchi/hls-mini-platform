package repository

import (
	"context"

	"github.com/shun-ideguchi/hls-mini-platform/internal/domain"
)

type TranscodeJobRepository interface {
	Create(ctx context.Context, job domain.TranscodeJob) error
	FetchNextQueued(ctx context.Context) (domain.TranscodeJob, error)
	MarkProcessing(ctx context.Context, jobID string) error
	MarkSucceeded(ctx context.Context, jobID string) error
	MarkFailed(ctx context.Context, jobID string, reason string) error
}

package repository

import (
	"context"

	"github.com/shun-ideguchi/hls-mini-platform/internal/domain"
)

type VideoRepository interface {
	Create(ctx context.Context, video domain.Video) error
	Delete(ctx context.Context, videoID string) error
	UpdateStatus(ctx context.Context, videoID string, status domain.VideoStatus, hlsPath string) error
	FindByID(ctx context.Context, videoID string) (domain.Video, error)
}

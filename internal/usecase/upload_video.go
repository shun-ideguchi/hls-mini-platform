package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shun-ideguchi/hls-mini-platform/internal/domain"
	"github.com/shun-ideguchi/hls-mini-platform/internal/repository"
	"github.com/shun-ideguchi/hls-mini-platform/internal/storage"
)

var ErrInvalidVideoUpload = errors.New("invalid video upload")

type VideoUploader interface {
	Upload(ctx context.Context, file io.Reader, originalName string) (UploadVideoResult, error)
}

type UploadVideoResult struct {
	VideoID   string                    `json:"video_id"`
	JobID     string                    `json:"job_id"`
	Status    domain.VideoStatus        `json:"status"`
	JobStatus domain.TranscodeJobStatus `json:"job_status"`
}

type UploadVideoService struct {
	Videos  repository.VideoRepository
	Jobs    repository.TranscodeJobRepository
	Storage storage.FileStorage
}

func NewUploadVideoService(
	videos repository.VideoRepository,
	jobs repository.TranscodeJobRepository,
	fileStorage storage.FileStorage,
) UploadVideoService {
	return UploadVideoService{
		Videos:  videos,
		Jobs:    jobs,
		Storage: fileStorage,
	}
}

func (s UploadVideoService) Upload(
	ctx context.Context,
	file io.Reader,
	originalName string,
) (UploadVideoResult, error) {
	if strings.TrimSpace(originalName) == "" {
		return UploadVideoResult{}, ErrInvalidVideoUpload
	}

	if strings.ToLower(filepath.Ext(originalName)) != ".mp4" {
		return UploadVideoResult{}, fmt.Errorf("%w: only .mp4 files are supported", ErrInvalidVideoUpload)
	}

	videoID := uuid.NewString()

	savedFile, err := s.Storage.SaveVideo(ctx, file, videoID, originalName)
	if err != nil {
		return UploadVideoResult{}, fmt.Errorf("save uploaded video: %w", err)
	}

	now := time.Now().UTC()
	video := domain.Video{
		ID:           videoID,
		OriginalName: originalName,
		SourcePath:   savedFile.RelativePath,
		Status:       domain.VideoStatusQueued,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.Videos.Create(ctx, video); err != nil {
		_ = s.Storage.Delete(ctx, savedFile.AbsolutePath)
		return UploadVideoResult{}, fmt.Errorf("create video record: %w", err)
	}

	job := domain.TranscodeJob{
		ID:        uuid.NewString(),
		VideoID:   video.ID,
		Status:    domain.TranscodeJobStatusQueued,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.Jobs.Create(ctx, job); err != nil {
		_ = s.Videos.Delete(ctx, video.ID)
		_ = s.Storage.Delete(ctx, savedFile.AbsolutePath)
		return UploadVideoResult{}, fmt.Errorf("create transcode job record: %w", err)
	}

	return UploadVideoResult{
		VideoID:   video.ID,
		JobID:     job.ID,
		Status:    video.Status,
		JobStatus: job.Status,
	}, nil
}

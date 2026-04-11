package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/shun-ideguchi/hls-mini-platform/internal/domain"
	"github.com/shun-ideguchi/hls-mini-platform/internal/repository"
)

type VideoRepository struct {
	db *sql.DB
}

func NewVideoRepository(db *sql.DB) repository.VideoRepository {
	return VideoRepository{db: db}
}

func (r VideoRepository) Create(ctx context.Context, video domain.Video) error {
	const query = `
		INSERT INTO videos (id, original_name, source_path, hls_path, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	if _, err := r.db.ExecContext(
		ctx,
		query,
		video.ID,
		video.OriginalName,
		video.SourcePath,
		video.HLSPath,
		video.Status,
		video.CreatedAt,
		video.UpdatedAt,
	); err != nil {
		return fmt.Errorf("insert video: %w", err)
	}

	return nil
}

func (r VideoRepository) Delete(ctx context.Context, videoID string) error {
	const query = `DELETE FROM videos WHERE id = $1`

	if _, err := r.db.ExecContext(ctx, query, videoID); err != nil {
		return fmt.Errorf("delete video: %w", err)
	}

	return nil
}

func (r VideoRepository) UpdateStatus(
	ctx context.Context,
	videoID string,
	status domain.VideoStatus,
	hlsPath string,
) error {
	const query = `
		UPDATE videos
		SET status = $2, hls_path = $3, updated_at = NOW()
		WHERE id = $1
	`

	if _, err := r.db.ExecContext(ctx, query, videoID, status, nullableString(hlsPath)); err != nil {
		return fmt.Errorf("update video status: %w", err)
	}

	return nil
}

func (r VideoRepository) FindByID(ctx context.Context, videoID string) (domain.Video, error) {
	const query = `
		SELECT id, original_name, source_path, hls_path, status, created_at, updated_at
		FROM videos
		WHERE id = $1
	`

	var video domain.Video
	var hlsPath sql.NullString

	if err := r.db.QueryRowContext(ctx, query, videoID).Scan(
		&video.ID,
		&video.OriginalName,
		&video.SourcePath,
		&hlsPath,
		&video.Status,
		&video.CreatedAt,
		&video.UpdatedAt,
	); err != nil {
		return domain.Video{}, fmt.Errorf("find video by id: %w", err)
	}

	video.HLSPath = hlsPath.String

	return video, nil
}

func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return value
}

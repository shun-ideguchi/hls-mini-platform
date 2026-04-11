package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/shun-ideguchi/hls-mini-platform/internal/domain"
	"github.com/shun-ideguchi/hls-mini-platform/internal/repository"
)

type TranscodeJobRepository struct {
	db *sql.DB
}

func NewTranscodeJobRepository(db *sql.DB) repository.TranscodeJobRepository {
	return TranscodeJobRepository{db: db}
}

func (r TranscodeJobRepository) Create(ctx context.Context, job domain.TranscodeJob) error {
	const query = `
		INSERT INTO transcode_jobs (id, video_id, status, error_reason, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	if _, err := r.db.ExecContext(
		ctx,
		query,
		job.ID,
		job.VideoID,
		job.Status,
		nullableString(job.ErrorReason),
		job.CreatedAt,
		job.UpdatedAt,
	); err != nil {
		return fmt.Errorf("insert transcode job: %w", err)
	}

	return nil
}

func (r TranscodeJobRepository) FetchNextQueued(ctx context.Context) (domain.TranscodeJob, error) {
	const query = `
		SELECT id, video_id, status, error_reason, created_at, updated_at
		FROM transcode_jobs
		WHERE status = 'queued'
		ORDER BY created_at ASC
		LIMIT 1
	`

	var job domain.TranscodeJob
	var errorReason sql.NullString

	if err := r.db.QueryRowContext(ctx, query).Scan(
		&job.ID,
		&job.VideoID,
		&job.Status,
		&errorReason,
		&job.CreatedAt,
		&job.UpdatedAt,
	); err != nil {
		return domain.TranscodeJob{}, fmt.Errorf("fetch next queued transcode job: %w", err)
	}

	job.ErrorReason = errorReason.String

	return job, nil
}

func (r TranscodeJobRepository) MarkProcessing(ctx context.Context, jobID string) error {
	const query = `
		UPDATE transcode_jobs
		SET status = $2, error_reason = NULL, updated_at = NOW()
		WHERE id = $1 AND status = 'queued'
	`

	result, err := r.db.ExecContext(ctx, query, jobID, domain.TranscodeJobStatusProcessing)
	if err != nil {
		return fmt.Errorf("mark transcode job processing: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r TranscodeJobRepository) MarkSucceeded(ctx context.Context, jobID string) error {
	return r.updateStatus(ctx, jobID, domain.TranscodeJobStatusSucceeded, "")
}

func (r TranscodeJobRepository) MarkFailed(ctx context.Context, jobID string, reason string) error {
	return r.updateStatus(ctx, jobID, domain.TranscodeJobStatusFailed, reason)
}

func (r TranscodeJobRepository) updateStatus(
	ctx context.Context,
	jobID string,
	status domain.TranscodeJobStatus,
	reason string,
) error {
	const query = `
		UPDATE transcode_jobs
		SET status = $2, error_reason = $3, updated_at = NOW()
		WHERE id = $1
	`

	if _, err := r.db.ExecContext(ctx, query, jobID, status, nullableString(reason)); err != nil {
		return fmt.Errorf("update transcode job status: %w", err)
	}

	return nil
}

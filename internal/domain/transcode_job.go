package domain

import "time"

type TranscodeJobStatus string

const (
	TranscodeJobStatusQueued     TranscodeJobStatus = "queued"
	TranscodeJobStatusProcessing TranscodeJobStatus = "processing"
	TranscodeJobStatusSucceeded  TranscodeJobStatus = "succeeded"
	TranscodeJobStatusFailed     TranscodeJobStatus = "failed"
)

type TranscodeJob struct {
	ID          string
	VideoID     string
	Status      TranscodeJobStatus
	ErrorReason string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

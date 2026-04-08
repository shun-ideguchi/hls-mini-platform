package domain

import "time"

type VideoStatus string

const (
	VideoStatusUploaded   VideoStatus = "uploaded"
	VideoStatusQueued     VideoStatus = "queued"
	VideoStatusProcessing VideoStatus = "processing"
	VideoStatusReady      VideoStatus = "ready"
	VideoStatusFailed     VideoStatus = "failed"
)

type Video struct {
	ID           string
	OriginalName string
	SourcePath   string
	HLSPath      string
	Status       VideoStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

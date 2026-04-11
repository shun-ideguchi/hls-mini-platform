package storage

import (
	"context"
	"io"
)

type SavedFile struct {
	OriginalName string
	StoredName   string
	AbsolutePath string
	RelativePath string
}

type FileStorage interface {
	SaveVideo(ctx context.Context, file io.Reader, videoID string, originalName string) (SavedFile, error)
	Delete(ctx context.Context, absolutePath string) error
}

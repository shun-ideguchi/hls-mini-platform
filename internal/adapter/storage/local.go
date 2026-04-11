package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/shun-ideguchi/hls-mini-platform/internal/storage"
)

type LocalFileStorage struct {
	baseDir string
}

func NewLocalFileStorage(baseDir string) storage.FileStorage {
	return LocalFileStorage{baseDir: baseDir}
}

func (s LocalFileStorage) SaveVideo(
	ctx context.Context,
	file io.Reader,
	videoID string,
	originalName string,
) (storage.SavedFile, error) {
	_ = ctx

	targetDir := filepath.Join(s.baseDir, videoID)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return storage.SavedFile{}, fmt.Errorf("create input dir: %w", err)
	}

	storedName := "source" + strings.ToLower(filepath.Ext(originalName))
	absolutePath := filepath.Join(targetDir, storedName)

	dst, err := os.Create(absolutePath)
	if err != nil {
		return storage.SavedFile{}, fmt.Errorf("create destination file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return storage.SavedFile{}, fmt.Errorf("copy uploaded file: %w", err)
	}

	return storage.SavedFile{
		OriginalName: originalName,
		StoredName:   storedName,
		AbsolutePath: absolutePath,
		RelativePath: filepath.ToSlash(filepath.Join(filepath.Base(s.baseDir), videoID, storedName)),
	}, nil
}

func (s LocalFileStorage) Delete(ctx context.Context, absolutePath string) error {
	_ = ctx

	if absolutePath == "" {
		return nil
	}

	if err := os.Remove(absolutePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove local file: %w", err)
	}

	_ = os.Remove(filepath.Dir(absolutePath))

	return nil
}

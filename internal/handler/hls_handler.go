package handler

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
)

type HLSHandler struct {
	baseDir string
}

func NewHLSHandler(baseDir string) HLSHandler {
	return HLSHandler{baseDir: baseDir}
}

func (h HLSHandler) Serve(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	fileName := chi.URLParam(r, "fileName")
	if videoID == "" || fileName == "" {
		http.NotFound(w, r)
		return
	}

	cleanVideoID := filepath.Clean(videoID)
	cleanFileName := filepath.Clean(fileName)
	if cleanVideoID == "." || cleanFileName == "." {
		http.NotFound(w, r)
		return
	}

	if strings.Contains(cleanVideoID, "..") || strings.Contains(cleanFileName, "..") {
		http.NotFound(w, r)
		return
	}

	targetPath := filepath.Join(h.baseDir, cleanVideoID, cleanFileName)
	relativeTarget, err := filepath.Rel(h.baseDir, targetPath)
	if err != nil || strings.HasPrefix(relativeTarget, "..") {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.NotFound(w, r)
			return
		}

		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}

	if info.IsDir() {
		http.NotFound(w, r)
		return
	}

	switch strings.ToLower(filepath.Ext(targetPath)) {
	case ".m3u8":
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	case ".ts":
		w.Header().Set("Content-Type", "video/mp2t")
	}

	http.ServeFile(w, r, targetPath)
}

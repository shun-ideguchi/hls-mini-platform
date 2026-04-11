package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/shun-ideguchi/hls-mini-platform/internal/usecase"
)

type VideoHandler struct {
	uploader usecase.VideoUploader
}

func NewVideoHandler(uploader usecase.VideoUploader) VideoHandler {
	return VideoHandler{uploader: uploader}
}

func (h VideoHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(1 << 30); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart form"})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file field is required"})
		return
	}
	defer file.Close()

	result, err := h.uploader.Upload(r.Context(), file, header.Filename)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, usecase.ErrInvalidVideoUpload) {
			status = http.StatusBadRequest
		}

		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

package ffmpeg

import (
	"path/filepath"

	"github.com/shun-ideguchi/hls-mini-platform/internal/usecase"
)

type Adapter struct {
	binary string
}

func NewAdapter(binary string) Adapter {
	return Adapter{binary: binary}
}

func (a Adapter) Binary() string {
	return a.binary
}

func (a Adapter) BuildHLSCommand(inputPath, outputDir string) []string {
	playlistPath := filepath.Join(outputDir, "index.m3u8")

	return []string{
		"-i", inputPath,
		"-c:v", "libx264",
		"-c:a", "aac",
		"-hls_time", "6",
		"-hls_playlist_type", "vod",
		"-f", "hls",
		playlistPath,
	}
}

var _ usecase.Transcoder = Adapter{}

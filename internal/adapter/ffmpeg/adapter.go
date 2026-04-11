package ffmpeg

import (
	"context"
	"fmt"
	"os"
	"os/exec"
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

func (a Adapter) Transcode(ctx context.Context, inputPath, playlistPath string) error {
	outputDir := filepath.Dir(playlistPath)

	// 同じ videoId の再実行時に古い HLS 断片が残らないよう、出力先を一度掃除する。
	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("remove previous hls output: %w", err)
	}

	// master.m3u8 と segment ファイルを書き出すディレクトリを作る。
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create hls output dir: %w", err)
	}

	// mp4 を HLS へ変換し、master.m3u8 と ts セグメントを生成する。
	args := []string{
		"-y",
		"-i", inputPath,
		"-c:v", "libx264",
		"-c:a", "aac",
		"-hls_time", "6",
		"-hls_segment_filename", filepath.Join(outputDir, "segment_%03d.ts"),
		"-hls_playlist_type", "vod",
		"-f", "hls",
		playlistPath,
	}

	// ffmpeg の標準出力と標準エラーをまとめて受け取り、失敗時の調査に使う。
	cmd := exec.CommandContext(ctx, a.binary, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("run ffmpeg: %w: %s", err, string(output))
	}

	return nil
}

var _ usecase.Transcoder = Adapter{}

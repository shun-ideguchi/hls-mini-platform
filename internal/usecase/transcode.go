package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/shun-ideguchi/hls-mini-platform/internal/domain"
	"github.com/shun-ideguchi/hls-mini-platform/internal/repository"
)

type Transcoder interface {
	Binary() string
	Transcode(ctx context.Context, inputPath, playlistPath string) error
}

type TranscodeService struct {
	Videos     repository.VideoRepository
	Jobs       repository.TranscodeJobRepository
	Transcoder Transcoder
	InputDir   string
	OutputDir  string
}

func NewTranscodeService(
	videos repository.VideoRepository,
	jobs repository.TranscodeJobRepository,
	transcoder Transcoder,
	inputDir string,
	outputDir string,
) TranscodeService {
	return TranscodeService{
		Videos:     videos,
		Jobs:       jobs,
		Transcoder: transcoder,
		InputDir:   inputDir,
		OutputDir:  outputDir,
	}
}

func (s TranscodeService) Enqueue(ctx context.Context, video domain.Video, job domain.TranscodeJob) error {
	_ = ctx
	_ = video
	_ = job

	return nil
}

func (s TranscodeService) ProcessNextQueued(ctx context.Context) error {
	// transcode_jobs テーブルから queued のジョブを1件取得する。
	job, err := s.Jobs.FetchNextQueued(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// 未処理ジョブがない場合はエラーにせず、そのまま次回ポーリングを待つ。
			return nil
		}

		return fmt.Errorf("fetch queued job: %w", err)
	}

	// 取得したジョブを processing に更新し、他の worker が同じジョブを拾いにくくする。
	if err := s.Jobs.MarkProcessing(ctx, job.ID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// すでに他の worker が先に処理を開始した可能性があるため、静かに抜ける。
			return nil
		}

		return fmt.Errorf("mark job processing: %w", err)
	}

	// ジョブが指している動画レコードを取得し、入力ファイルの場所を特定する。
	video, err := s.Videos.FindByID(ctx, job.VideoID)
	if err != nil {
		_ = s.Jobs.MarkFailed(ctx, job.ID, "video not found")
		return fmt.Errorf("find video: %w", err)
	}

	// 変換処理に入る前に、動画自体の状態も processing に更新する。
	if err := s.Videos.UpdateStatus(ctx, video.ID, domain.VideoStatusProcessing, ""); err != nil {
		_ = s.Jobs.MarkFailed(ctx, job.ID, "failed to update video status")
		return fmt.Errorf("mark video processing: %w", err)
	}

	// videos.source_path から元動画の絶対パスを組み立てる。
	inputPath := filepath.Join(filepath.Dir(s.InputDir), filepath.FromSlash(video.SourcePath))
	// HLS の配信パスとして DB に保存する相対パスを作る。
	playlistRelativePath := filepath.ToSlash(filepath.Join("hls", video.ID, "master.m3u8"))
	// ffmpeg が実際に出力する先の絶対パスを作る。
	playlistAbsolutePath := filepath.Join(s.OutputDir, video.ID, "master.m3u8")

	// ffmpeg を実行して mp4 から HLS を生成する。
	if err := s.Transcoder.Transcode(ctx, inputPath, playlistAbsolutePath); err != nil {
		// 変換に失敗した場合は、ジョブと動画の両方を failed に寄せる。
		_ = s.Jobs.MarkFailed(ctx, job.ID, err.Error())
		_ = s.Videos.UpdateStatus(ctx, video.ID, domain.VideoStatusFailed, "")
		return fmt.Errorf("transcode video: %w", err)
	}

	// 変換成功後、まずジョブを succeeded にする。
	if err := s.Jobs.MarkSucceeded(ctx, job.ID); err != nil {
		return fmt.Errorf("mark job succeeded: %w", err)
	}

	// 最後に動画を ready に更新し、master.m3u8 の相対パスを記録する。
	if err := s.Videos.UpdateStatus(ctx, video.ID, domain.VideoStatusReady, playlistRelativePath); err != nil {
		_ = s.Jobs.MarkFailed(ctx, job.ID, "failed to update video ready status")
		return fmt.Errorf("mark video ready: %w", err)
	}

	return nil
}

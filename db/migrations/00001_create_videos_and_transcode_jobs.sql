-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE videos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_name TEXT NOT NULL,
    source_path TEXT NOT NULL,
    hls_path TEXT,
    status TEXT NOT NULL CHECK (status IN ('uploaded', 'queued', 'processing', 'ready', 'failed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE transcode_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    video_id UUID NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('queued', 'processing', 'succeeded', 'failed')),
    error_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_videos_status ON videos (status);
CREATE INDEX idx_transcode_jobs_status_created_at ON transcode_jobs (status, created_at);
CREATE INDEX idx_transcode_jobs_video_id ON transcode_jobs (video_id);

-- +goose Down
DROP TABLE IF EXISTS transcode_jobs;
DROP TABLE IF EXISTS videos;

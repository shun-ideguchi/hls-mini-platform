# Architecture

## Container responsibilities

### API container

- Receive video uploads
- Register video metadata
- Create `transcode_jobs`
- Return video and job status

### Worker container

- Poll queued `transcode_jobs`
- Execute `ffmpeg` for HLS conversion
- Store generated files under `storage/output`
- Update job and video status

## Minimum job flow

1. API stores the uploaded mp4 under `storage/input`
2. API creates a `videos` record with `uploaded` or `queued`
3. API creates a `transcode_jobs` record with `queued`
4. Worker polls PostgreSQL and picks the next queued job
5. Worker marks the job and video as `processing`
6. Worker runs `ffmpeg` to generate HLS output
7. Worker updates the job and video to `succeeded/ready` or `failed`

## Planned package boundaries

- `internal/routes`: HTTP routing only
- `internal/usecase`: application flow and orchestration
- `internal/repository`: database access interfaces
- `internal/adapter/ffmpeg`: ffmpeg command construction and execution adapter
- `internal/worker`: polling loop and worker bootstrap
- `internal/domain`: entities and status definitions

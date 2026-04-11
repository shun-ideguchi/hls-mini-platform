# hls-mini-platform

Go で作る HLS 変換配信ミニプラットフォームのバックエンドです。

このリポジトリは動画再生アプリではなく、mp4 を受け付けて HLS を生成し、ジョブと動画状態を管理し、生成物を配信するバックエンドを対象にしています。

## 目的

- API コンテナはアップロード受付と状態参照に集中する
- worker コンテナは `ffmpeg` を使った非同期変換に集中する
- PostgreSQL の `transcode_jobs` をジョブキュー代わりに使う
- 将来的に worker だけをスケールできる構成にする

## ディレクトリ構成

```text
.
├── build/dev/                 # 開発用 Dockerfile
├── cmd/api/                   # API entrypoint
├── cmd/migrate/               # goose 実行用 entrypoint
├── cmd/worker/                # worker entrypoint
├── db/migrations/             # goose 形式の SQL migration
├── docs/architecture.md       # 役割分担と最小フロー
├── internal/adapter/ffmpeg/   # ffmpeg adapter
├── internal/adapter/storage/  # ローカルストレージ adapter
├── internal/config/           # 環境変数ロード
├── internal/database/         # DB 接続
├── internal/domain/           # Video / TranscodeJob モデル
├── internal/handler/          # HTTP handler
├── internal/repository/       # DB repository interface
├── internal/repository/postgres/ # PostgreSQL 実装
├── internal/routes/           # HTTP ルーティング
├── internal/storage/          # ストレージ interface
├── internal/usecase/          # ユースケース層
├── internal/worker/           # worker のポーリングループ
├── storage/input/             # 元動画の保存先
├── storage/hls/               # HLS 出力先
├── docker-compose.yml
└── Makefile
```

## コンテナ構成

- `api`
  - 動画アップロード受付
  - 動画メタデータ登録
  - `transcode_jobs` 登録
  - 動画とジョブ状態の参照 API
- `worker`
  - `queued` な `transcode_jobs` のポーリング
  - `ffmpeg` による mp4 から HLS への変換
  - `storage/hls` への出力保存
  - jobs と videos の状態更新
- `postgres`
  - メタデータとジョブ管理

## migration 運用

このリポジトリでは `goose` を使います。migration ファイルは [db/migrations/00001_create_videos_and_transcode_jobs.sql](C:/Users/syste/my_project/hls-mini-platform/db/migrations/00001_create_videos_and_transcode_jobs.sql) のように `-- +goose Up` / `-- +goose Down` 形式で管理します。

実行方法は 2 つあります。

```bash
go run ./cmd/migrate up
go run ./cmd/migrate status
go run ./cmd/migrate down
```

または `Makefile` を使います。

```bash
make migrate-up
make migrate-status
make migrate-down
```

`cmd/migrate` は `goose` ライブラリをラップした最小 CLI で、現時点では `up` `down` `status` `redo` `reset` をサポートしています。

## 起動手順

1. 必要に応じて `.env.example` を `.env` としてコピーして調整する
2. PostgreSQL を起動する

```bash
docker compose up -d postgres
```

3. migration を適用する

```bash
go run ./cmd/migrate up
```

4. API と worker を起動する

```bash
docker compose up --build api worker
```

5. API ヘルスチェックを確認する

```bash
curl http://localhost:8080/healthz
```

## 動画アップロード API

`multipart/form-data` の `file` フィールドで mp4 ファイルを受け付けます。アップロードされたファイルは `storage/input/{videoId}/source.mp4` に保存され、`videos` と `transcode_jobs` に `queued` 状態のレコードが作成されます。worker が処理すると HLS は `storage/hls/{videoId}/master.m3u8` を基準に生成されます。

```bash
curl -X POST http://localhost:8080/api/v1/videos \
  -F "file=@./sample.mp4"
```

## 最小ジョブ実行フロー

1. API が mp4 を受け付ける
2. API が `storage/input/{videoId}/source.mp4` に保存する
3. API が `videos` を `queued` で登録する
4. API が `transcode_jobs` を `queued` で作成する
5. worker が DB をポーリングして次のジョブを取得する
6. worker が `ffmpeg` で `storage/hls/{videoId}/master.m3u8` を生成する
7. worker が jobs と videos の状態を更新する

## HLS 配信エンドポイント

生成済み HLS は認証なしで以下の URL から取得できます。

```text
GET /hls/{videoId}/master.m3u8
GET /hls/{videoId}/segment_000.ts
```

## 次に実装する対象

- worker による `queued` ジョブ取得と排他制御
- ffmpeg 実行本体
- HLS 出力保存と `videos.hls_path` 更新
- 動画一覧とジョブ状態参照 API

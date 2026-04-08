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
├── cmd/worker/                # worker entrypoint
├── db/migrations/             # DB マイグレーション置き場
├── docs/architecture.md       # 役割分担と最小フロー
├── internal/adapter/ffmpeg/   # ffmpeg adapter の土台
├── internal/config/           # 環境変数ロード
├── internal/domain/           # Video / TranscodeJob モデル
├── internal/repository/       # DB repository interface
├── internal/routes/           # HTTP ルーティング
├── internal/usecase/          # API/worker 共通のユースケース層
├── internal/worker/           # worker のポーリングループ
├── storage/input/             # 元動画の保存先
├── storage/output/            # HLS 出力先
├── .env.example               # 環境変数雛形
├── docker-compose.yml         # api / worker / postgres 起動定義
└── go.mod
```

## コンテナ構成

- `api`
  - 動画アップロード受付
  - 動画メタデータ登録
  - `transcode_jobs` 登録
  - 動画/ジョブ状態の参照 API
- `worker`
  - `queued` な `transcode_jobs` のポーリング
  - `ffmpeg` による mp4 から HLS への変換
  - `storage/output` への出力保存
  - jobs / videos の状態更新
- `postgres`
  - メタデータとジョブ管理

## 現時点の土台

- `cmd/api/main.go`
  - API サーバ起動のみを担当
- `cmd/worker/main.go`
  - worker 起動とポーリングループの入口を担当
- `internal/routes`
  - `chi` ベースの API ルーティング
- `internal/domain`
  - `videos` と `transcode_jobs` の状態モデル
- `internal/repository`
  - DB アクセスの interface
- `internal/usecase`
  - API でジョブを作り、worker で処理するためのユースケース境界
- `internal/adapter/ffmpeg`
  - ffmpeg 実行引数を組み立てる adapter の土台
- `internal/worker`
  - DB ポーリング型 worker の土台

まだ実際のアップロード保存、DB 接続、SQL 実行、ffmpeg 実行本体は未実装です。今回は責務分離と拡張しやすい骨格までを整えています。

## 最小ジョブ実行フロー

1. API が mp4 を受け付ける
2. API が `videos` を登録する
3. API が `transcode_jobs` を `queued` で作成する
4. worker が DB をポーリングして `queued` ジョブを取る
5. worker が job/video を `processing` に更新する
6. worker が `ffmpeg` で HLS を生成する
7. worker が成功時に `succeeded` / `ready`、失敗時に `failed` を反映する

## 起動方法

1. 必要に応じて `.env.example` を `.env` としてコピーして調整する
2. 以下を実行する

```bash
docker compose up --build
```

3. API ヘルスチェックを確認する

```bash
curl http://localhost:8080/healthz
```

## 次に実装する対象

- `videos` / `transcode_jobs` テーブル定義
- アップロード API と動画メタデータ保存
- `transcode_jobs` 作成処理
- worker によるジョブ取得と排他制御
- ffmpeg 実行と HLS 出力保存
- HLS プレイリストとセグメントの配信 API

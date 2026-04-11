# アーキテクチャ

このドキュメントは、現在の HLS 変換配信ミニプラットフォームの責務分離と処理の流れを整理したものです。

## 構成概要

- `api`
  - 動画アップロード受付
  - `videos` レコード作成
  - `transcode_jobs` レコード作成
  - HLS ファイル配信
  - 簡易プレイヤーページ配信
- `worker`
  - `queued` 状態の `transcode_jobs` をポーリング
  - `ffmpeg` を使った mp4 から HLS への変換
  - `jobs` / `videos` の status 更新
- `postgres`
  - 動画メタデータとジョブ状態の管理
- `storage/input`
  - アップロード直後の元動画保存先
- `storage/hls`
  - 変換後の HLS 出力先

## 全体構成図

```mermaid
flowchart LR
    Client["クライアント"]
    Browser["ブラウザプレイヤー"]
    API["API コンテナ"]
    Worker["worker コンテナ"]
    DB["PostgreSQL"]
    Input["storage/input"]
    HLS["storage/hls"]

    Client -->|"multipart/form-data で動画アップロード"| API
    API -->|"videos / transcode_jobs 登録"| DB
    API -->|"source.mp4 保存"| Input

    Worker -->|"queued ジョブ取得"| DB
    Worker -->|"元動画参照"| Input
    Worker -->|"ffmpeg で HLS 生成"| HLS
    Worker -->|"jobs / videos の status 更新"| DB

    Browser -->|"master.m3u8 / ts 取得"| API
    API -->|"HLS ファイル返却"| Browser
    API -->|"storage/hls 配下参照"| HLS
```

## コンテナごとの責務

### API コンテナ

- `POST /api/v1/videos` で mp4 を受け付ける
- 動画を `storage/input/{videoId}/source.mp4` に保存する
- `videos.status = queued` のレコードを作成する
- `transcode_jobs.status = queued` のレコードを作成する
- `GET /hls/{videoId}/master.m3u8` などで生成済み HLS を返す
- `GET /player/{videoId}` で最小プレイヤーページを返す

### worker コンテナ

- 一定間隔で `transcode_jobs` をポーリングする
- `queued` のジョブを1件取得する
- ジョブを `processing` に更新する
- 対象動画を `processing` に更新する
- `storage/input/{videoId}/source.mp4` を入力として `ffmpeg` を実行する
- `storage/hls/{videoId}/master.m3u8` と `segment_*.ts` を生成する
- 完了時にジョブを `succeeded`、動画を `ready` に更新する
- 失敗時にジョブと動画を `failed` に更新する

## アップロード処理フロー

```mermaid
sequenceDiagram
    participant C as クライアント
    participant API as API
    participant FS as storage/input
    participant DB as PostgreSQL

    C->>API: POST /api/v1/videos
    API->>API: multipart/form-data を解析
    API->>API: videoId を採番
    API->>FS: storage/input/{videoId}/source.mp4 を保存
    API->>DB: videos に queued で INSERT
    API->>DB: transcode_jobs に queued で INSERT
    API-->>C: video_id / job_id を返却
```

## worker の変換処理フロー

```mermaid
sequenceDiagram
    participant W as worker
    participant DB as PostgreSQL
    participant IN as storage/input
    participant FF as ffmpeg
    participant OUT as storage/hls

    loop ポーリング
        W->>DB: queued の transcode_jobs を取得
        alt queued ジョブなし
            W-->>W: 次のポーリングまで待機
        else queued ジョブあり
            W->>DB: job.status = processing
            W->>DB: video.status = processing
            W->>IN: storage/input/{videoId}/source.mp4 を参照
            W->>FF: ffmpeg 実行
            FF->>OUT: master.m3u8 / segment_*.ts 出力
            alt 成功
                W->>DB: job.status = succeeded
                W->>DB: video.status = ready, hls_path 更新
            else 失敗
                W->>DB: job.status = failed
                W->>DB: video.status = failed
            end
        end
    end
```

## HLS 配信フロー

```mermaid
sequenceDiagram
    participant B as ブラウザ
    participant API as API
    participant HLS as storage/hls

    B->>API: GET /player/{videoId}
    API-->>B: hls.js を含む最小プレイヤーページ
    B->>API: GET /hls/{videoId}/master.m3u8
    API->>HLS: master.m3u8 を読み込み
    API-->>B: master.m3u8 を返却
    B->>API: GET /hls/{videoId}/segment_000.ts
    API->>HLS: segment を読み込み
    API-->>B: ts を返却
```

## データモデル

### videos

- `id`
  - 動画ID
- `original_name`
  - 元ファイル名
- `source_path`
  - 例: `input/{videoId}/source.mp4`
- `hls_path`
  - 例: `hls/{videoId}/master.m3u8`
- `status`
  - `uploaded`
  - `queued`
  - `processing`
  - `ready`
  - `failed`

### transcode_jobs

- `id`
  - ジョブID
- `video_id`
  - 対象動画ID
- `status`
  - `queued`
  - `processing`
  - `succeeded`
  - `failed`
- `error_reason`
  - 失敗理由

## パッケージ分割

- `cmd/api`
  - API サーバ起動
- `cmd/worker`
  - worker 起動
- `cmd/migrate`
  - goose 実行
- `internal/handler`
  - HTTP 入出力
- `internal/routes`
  - `chi` ルーティング
- `internal/usecase`
  - アプリケーションの処理フロー
- `internal/repository`
  - repository interface
- `internal/repository/postgres`
  - PostgreSQL 実装
- `internal/adapter/storage`
  - ローカルファイル保存
- `internal/adapter/ffmpeg`
  - ffmpeg 実行
- `internal/worker`
  - ポーリングループ
- `internal/domain`
  - エンティティと status 定義

## 現時点の前提と制約

- 入力動画は mp4 のみ
- 1本の mp4 から 1系統の HLS を生成する
- 認証や signed URL は未対応
- 複数ビットレートや ABR は未対応
- worker のジョブ取得は DB ポーリング方式
- HLS 配信は API コンテナ経由でそのまま返す

## 今後の拡張候補

- worker の排他制御強化
- 動画一覧 API / ジョブ状態 API の追加
- HLS 配信前の動画 `status=ready` 確認
- マルチビットレート対応
- 認証付き配信
- オブジェクトストレージ対応

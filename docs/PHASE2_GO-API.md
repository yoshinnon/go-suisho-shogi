# Phase 2: Go APIサーバー実装

---
## 📖 システム設計書

[システム設計書](./system-design.md) ：アーキテクチャ・ER図・API仕様・マッチングフロー
---

## Phase 2 生成ファイル（13ファイル）

|ファイル|内容|
|--|--|
|`backend/pkg/shogi/types.go`|駒・盤面・手番・指し手の全型定義|
|`backend/pkg/shogi/rules.go`|合法手判定（二歩・打ち歩詰め・王手放置・強制成り・詰み判定）|
|`backend/pkg/shogi/sfen.go`|SFEN文字列のパース・生成（双方向変換）|
|`backend/pkg/shogi/rules_test.go`|ルール判定のユニットテスト|
|`backend/internal/auth/middleware.go`|Firebase JWT検証ミドルウェア|
|`backend/internal/db/postgres.go`|PostgreSQL接続プール・ユーザー/対局/棋譜のCRUD|
|`backend/internal/db/migrations/001_initial_schema.sql`|初期スキーマDDL（全7テーブル・インデックス・トリガー）|
|`backend/internal/handler/rest/handler.go`|REST APIハンドラー（7エンドポイント）|
|`backend/cmd/api/main.go`|APIサーバーエントリポイント（ルーティング・CORS・グレースフルシャットダウン）|
|`backend/Dockerfile.api`|APIサーバー用（distrolessベースで軽量）|
|`backend/Dockerfile.game`|ゲームサーバー用（水匠バイナリ同梱・検証付き）|
|`backend/docker-compose.yml`|ローカル開発環境（PostgreSQL込み）go.modモジュール定義|

---

## 次のステップ

Phase 2 完了後、**Phase 3: WebSocket対局サーバー・水匠AI連携** へ進む。

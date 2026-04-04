# Phase 3: WebSocket対局サーバー・水匠AI連携

---
## 📖 システム設計書

[システム設計書](./system-design.md) ：アーキテクチャ・ER図・API仕様・マッチングフロー
---

## Phase 3 生成ファイル（9ファイル）

|ファイル|内容|
|--|--|
|`backend/internal/engine/usi.go`|水匠（やねうら王）USIプロトコル通信。プロセス起動・usi/isreadyハンドシェイク・BestMove()・タイムアウト時のstop送信|
|`backend/internal/engine/config.go`|レベル1〜10の思考時間・深さ設定テーブルを公開|
|`backend/internal/game/session.go`|対局セッション本体。指し手検証・盤面更新・持ち駒管理・詰み判定・時計消費・AI手要求・投了/タイムアウト処理|
|`backend/internal/game/hub.go`|全セッションの管理。オンライン/AI対局のセッション作成・取得・削除|
|`backend/internal/game/lobby.go`| Firestoreロビー操作。待機部屋の入退室・マッチング申請・ゲームセッション作成・TTL付きドキュメント管理|
|`backend/internal/handler/ws/client.go`|WebSocketクライアント接続管理。Ping/Pong keepalive・切断検知・メッセージルーティング|
|`backend/internal/handler/rest/matching.go`|マッチング関連REST API。ロビー入退室・申請送信・対局開始（両者合意後にゲームURL発行）|
|`backend/cmd/game/main.go`|ゲームサーバーエントリポイント。/ws/game/{gameID}エンドポイント・グレースフルシャットダウン|
|`backend/internal/game/session_test.go`|セッション・USIパーサーのユニットテスト|

---

## 次のステップ

Phase 3 完了後、**Phase 4: Firestoreロビー** へ進む。

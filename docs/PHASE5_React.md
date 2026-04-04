# Phase 5: Reactフロントエンド

---
## 📖 システム設計書

[システム設計書](./system-design.md) ：アーキテクチャ・ER図・API仕様・マッチングフロー
---

## Phase 5 生成ファイル（8ファイル）

|ファイル|内容|
|--|--|
|`frontend/src/components/board/ShogiBoard.tsx`|将棋盤（駒アニメーション・移動ガイド・後手反転表示）|
|`frontend/src/components/board/GameInfo.tsx`|持ち駒・対局時計・プレイヤー情報|
|`frontend/src/pages/GamePage.tsx`|対局画面（レスポンシブ・成りダイアログ・終局オーバーレイ）|
|`frontend/src/pages/LobbyPage.tsx`|ロビー画面（待機部屋・ユーザー一覧・マッチングダイアログ）|
|`frontend/src/pages/HomePage.tsx`|ホーム画面（メニュー）＋ ログイン画面|
|`frontend/src/App.tsx`|ルーティング・認証ガード|
|`frontend/.env.local.example`|環境変数テンプレート|
|`frontend/vite.config.ts`|Vite設定（コード分割・開発プロキシ）|

---

## 次のステップ

Phase 5 完了後、**Phase 6: 詰将棋モード・戦績機能** へ進む。

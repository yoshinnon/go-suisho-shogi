# Phase 4: Firestoreロビー

---
## 📖 システム設計書

[システム設計書](./system-design.md) ：アーキテクチャ・ER図・API仕様・マッチングフロー
---

## Phase 4 生成ファイル（8ファイル）

|ファイル|内容|
|--|--|
|`frontend/src/types/index.ts`|全TypeScript型定義（駒・盤面・ユーザー・対局・Firestore・WebSocket）|
|`frontend/src/lib/firebase.ts`|Firebase初期化（Auth・Firestore）|
|`frontend/src/lib/api.ts`|REST APIクライアント（全エンドポイント）|
|`frontend/src/stores/authStore.ts`|認証ストア（ログイン・登録・onAuthStateChanged）|
|`frontend/src/stores/gameStore.ts`|対局ストア（盤面・WebSocket・成りダイアログ・SFENパース）|
|`frontend/src/stores/lobbyStore.ts`|ロビーストア（Firestoreリアルタイムリスナー・待機入退室・申請送受信）|
|`firebase.json`|Firebase Hosting設定（SPAリライト・セキュリティヘッダー）|
|`firestore.rules`|Firestore Security Rules（コレクションごとに最小権限）|

---

## 次のステップ

Phase 4 完了後、**Phase 5: React フロントエンド実装** へ進む。

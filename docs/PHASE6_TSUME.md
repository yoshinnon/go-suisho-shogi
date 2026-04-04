# Phase 6: 詰将棋モード・戦績機能

---
## 📖 システム設計書

[システム設計書](./system-design.md) ：アーキテクチャ・ER図・API仕様・マッチングフロー
---

## Phase 6 生成ファイル（7ファイル）

|ファイル|内容|
|--|--|
|`backend/internal/db/tsume.go`|詰将棋問題・結果・ユーザー総合成績のDB操作。GetUserStatsで勝率・詰将棋正解数を集計|
|`backend/internal/db/raw.go`|ランキング用汎用クエリメソッド|
|`backend/internal/handler/rest/tsume.go`|詰将棋一覧・問題取得・結果登録・成績取得・ランキングの5エンドポイント|
|`backend/internal/db/migrations/002_tsume_seed.sql`|3/5/7/9手詰の計9問のサンプルデータ|
|`frontend/src/pages/TsumePage.tsx`|問題一覧（難易度フィルター）＋対局画面（タイマー・正誤判定・解答表示）|
|`frontend/src/pages/MyPage.tsx`|勝率の円グラフ・勝敗内訳・詰将棋進捗バー・対局履歴ページネーション|
|`backend/pkg/shogi/sfen_test.go`|持ち駒・成り駒・初期配置の追加テスト|

---

## 次のステップ

Phase 6 完了後、**Phase 7: CI/CDパイプライン整備・ユニットテスト充実** へ進む。

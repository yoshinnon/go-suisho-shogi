# Go-Suisho-Shogi Serverless システム設計書

**バージョン:** 2.1  
**作成日:** 2026-04-02  
**前バージョンからの主な変更点:** DB構成変更（PostgreSQL + Firestore ハイブリッド）/ 待機部屋システム追加 / マッチングフロー刷新 / nicknameフィールド追加 / 水匠5.7評価関数のURL確定 / CI/CDパイプライン追加 / AVX2懸念解消

---

## 目次

1. [システム概要](#1-システム概要)
2. [アーキテクチャ設計](#2-アーキテクチャ設計)
3. [データベース設計](#3-データベース設計)
4. [ロビー・マッチング設計](#4-ロビー・マッチング設計)
5. [API設計](#5-api設計)
6. [認証・セキュリティ設計](#6-認証・セキュリティ設計)
7. [AIエンジン連携設計（水匠）](#7-aiエンジン連携設計水匠)
8. [フロントエンド設計](#8-フロントエンド設計)
9. [インフラ構成](#9-インフラ構成)
10. [CI/CDパイプライン](#10-cicdパイプライン)
11. [開発Phase](#11-開発phase)

---

## 1. システム概要

### 1.1 目的

Go言語によるバックエンドと React/TypeScript によるフロントエンドを組み合わせた、GCP上で動作するオンライン将棋アプリケーション。

### 1.2 主要機能

| 機能 | 概要 |
|------|------|
| オンライン対戦 | 待機部屋システムによるリアルタイムマッチング |
| AI対戦 | 水匠（やねうら王）を使った10段階レベル調整AI |
| 詰将棋モード | 3/5/7/9手詰の問題演習 |
| 戦績管理 | 棋譜保存・成績表示 |
| 認証 | Firebase Authentication + 2FA対応 |

### 1.3 非機能要件

| 項目 | 目標値 |
|------|--------|
| 同時接続数 | 最大500対局 |
| WebSocket通知 | < 200ms |
| AI応答時間 | レベル1〜5: < 1秒 / レベル6〜10: < 10秒 |
| 可用性 | 99.5%以上 |
| 待機リストTTL | 登録から10分で自動削除 |

---

## 2. アーキテクチャ設計

### 2.1 全体構成図

```
[ユーザーブラウザ]
    │
    │ HTTPS
    ▼
[Firebase Hosting] ── React/TypeScript SPA
    │
    │ HTTPS / WebSocket (wss://)
    ▼
[Cloud Load Balancer]
    │
    ├── /api/*  ──────────────▶ [Cloud Run: go-suisho-shogi-api]
    │                                  │
    │                                  ├── Firebase Admin SDK（認証検証）
    │                                  ├── Cloud SQL / PostgreSQL（永続データ）
    │                                  └── Firestore Admin SDK（待機部屋）
    │
    └── /ws/*   ──────────────▶ [Cloud Run: go-suisho-shogi-game]
                                       │
                                       ├── Cloud SQL（棋譜書き込み）
                                       ├── Firestore（対局セッション状態）
                                       └── 水匠バイナリ（AI対戦時）

[Firestore] ◀──── リアルタイムリスナー ────▶ [React フロントエンド]
  ├── /waiting_users/      (待機中ユーザー、TTL: 10分)
  ├── /match_requests/     (対戦申請、TTL: 60秒)
  └── /game_sessions/      (対局セッション状態)
```

### 2.2 データベース使い分け方針

| データ種別 | 使用DB | 理由 |
|-----------|--------|------|
| ユーザー情報・プロフィール | Cloud SQL (PostgreSQL) | 厳密な整合性が必要 |
| 累計成績・レーティング | Cloud SQL (PostgreSQL) | 複雑な統計クエリが必要 |
| 全棋譜データ | Cloud SQL (PostgreSQL) | 永続性・参照整合性が必要 |
| 対戦待ちリスト | Firestore | リアルタイム同期・TTL設定・一時データ |
| マッチング申請 | Firestore | リアルタイム通知・短命データ |
| 対局セッション状態 | Firestore | 頻繁な更新・低レイテンシ |

---

## 3. データベース設計

### 3.1 Cloud SQL（PostgreSQL）テーブル設計

#### 3.1.1 ER図

```
┌──────────────────────┐         ┌──────────────────────────┐
│        users         │         │      user_settings        │
├──────────────────────┤         ├──────────────────────────┤
│ id (PK, UUID)        │◀────────│ user_id (FK, UNIQUE)     │
│ firebase_uid (UNIQUE)│  1   1  │ two_fa_enabled (BOOL)    │
│ nickname (VARCHAR50) │         │ preferred_time_limit (INT)│
│ email (UNIQUE)       │         │ sound_enabled (BOOL)      │
│ avatar_url           │         │ created_at                │
│ rating (INT)         │         │ updated_at                │
│ created_at           │         └──────────────────────────┘
│ updated_at           │
└──────┬───────────────┘
       │1
       ├────────────────────────────────────────────┐
       │N (sente)                                   │N (gote)
┌──────▼───────────────┐         ┌──────────────────────────┐
│        games         │         │       game_moves          │
├──────────────────────┤         ├──────────────────────────┤
│ id (PK, UUID)        │◀────────│ id (PK, BIGSERIAL)       │
│ sente_id (FK)        │  1   N  │ game_id (FK)             │
│ gote_id (FK)         │         │ move_number (INT)         │
│ mode (ENUM)          │         │ sfen_before (TEXT)        │
│   ONLINE/AI/TSUME    │         │ sfen_after (TEXT)         │
│ status (ENUM)        │         │ move_usi (VARCHAR10)      │
│   WAITING/PLAYING    │         │ elapsed_ms (INT)          │
│   FINISHED/ABORTED   │         │ created_at                │
│ winner (ENUM)        │         └──────────────────────────┘
│   SENTE/GOTE/DRAW    │
│ time_limit_sec (INT) │         ┌──────────────────────────┐
│ sente_time_left(INT) │         │   tsumeshogi_problems     │
│ gote_time_left (INT) │         ├──────────────────────────┤
│ ai_level (SMALLINT)  │         │ id (PK, UUID)            │
│ final_sfen (TEXT)    │         │ title (TEXT)              │
│ created_at           │         │ difficulty (SMALLINT)     │
│ ended_at             │         │   3/5/7/9 (手詰め数)     │
└──────────────────────┘         │ sfen (TEXT)               │
                                  │ answer_moves (TEXT[])     │
┌──────────────────────┐         │ created_at                │
│       ratings        │         └───────────┬──────────────┘
├──────────────────────┤                     │1
│ id (PK, UUID)        │                     │N
│ user_id (FK)         │         ┌───────────▼──────────────┐
│ game_id (FK)         │         │   tsumeshogi_results      │
│ rating_before (INT)  │         ├──────────────────────────┤
│ rating_after (INT)   │         │ id (PK, UUID)            │
│ delta (INT)          │         │ user_id (FK)             │
│ created_at           │         │ problem_id (FK)          │
└──────────────────────┘         │ solved (BOOL)            │
                                  │ elapsed_sec (INT)        │
                                  │ solved_at                │
                                  └──────────────────────────┘
```

#### 3.1.2 主要テーブル DDL

```sql
-- ユーザーテーブル（nicknameフィールド追加）
CREATE TABLE users (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firebase_uid VARCHAR(128) UNIQUE NOT NULL,
    nickname     VARCHAR(50)  NOT NULL,           -- 重複可能、表示優先
    email        VARCHAR(255) UNIQUE NOT NULL,
    avatar_url   TEXT,
    rating       INTEGER NOT NULL DEFAULT 1500,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- ※ nicknameは重複可能（UNIQUE制約なし）
-- ※ 表示優先度: nickname > firebase_uid

-- ユーザー設定
CREATE TABLE user_settings (
    user_id            UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    two_fa_enabled     BOOLEAN NOT NULL DEFAULT FALSE,
    preferred_time_limit INTEGER NOT NULL DEFAULT 1800,
    sound_enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 対局テーブル
CREATE TYPE game_mode   AS ENUM ('ONLINE', 'AI', 'TSUME');
CREATE TYPE game_status AS ENUM ('WAITING', 'PLAYING', 'FINISHED', 'ABORTED');
CREATE TYPE game_winner AS ENUM ('SENTE', 'GOTE', 'DRAW');

CREATE TABLE games (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sente_id        UUID REFERENCES users(id),
    gote_id         UUID REFERENCES users(id),
    mode            game_mode   NOT NULL,
    status          game_status NOT NULL DEFAULT 'WAITING',
    winner          game_winner,
    time_limit_sec  INTEGER NOT NULL DEFAULT 1800,
    sente_time_left INTEGER NOT NULL,
    gote_time_left  INTEGER NOT NULL,
    ai_level        SMALLINT CHECK (ai_level BETWEEN 1 AND 10),
    final_sfen      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at        TIMESTAMPTZ
);

-- 棋譜テーブル
CREATE TABLE game_moves (
    id          BIGSERIAL PRIMARY KEY,
    game_id     UUID REFERENCES games(id) ON DELETE CASCADE,
    move_number INTEGER NOT NULL,
    sfen_before TEXT NOT NULL,
    sfen_after  TEXT NOT NULL,
    move_usi    VARCHAR(10) NOT NULL,
    elapsed_ms  INTEGER NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (game_id, move_number)
);

-- レーティング履歴
CREATE TABLE ratings (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id),
    game_id      UUID NOT NULL REFERENCES games(id),
    rating_before INTEGER NOT NULL,
    rating_after  INTEGER NOT NULL,
    delta         INTEGER NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 詰将棋テーブル
CREATE TABLE tsumeshogi_problems (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title      TEXT NOT NULL,
    difficulty SMALLINT NOT NULL CHECK (difficulty IN (3, 5, 7, 9)),
    sfen       TEXT NOT NULL,
    answer_moves TEXT[] NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE tsumeshogi_results (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id),
    problem_id UUID NOT NULL REFERENCES tsumeshogi_problems(id),
    solved     BOOLEAN NOT NULL,
    elapsed_sec INTEGER NOT NULL,
    solved_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, problem_id)
);

-- インデックス
CREATE INDEX idx_games_sente     ON games(sente_id);
CREATE INDEX idx_games_gote      ON games(gote_id);
CREATE INDEX idx_games_status    ON games(status);
CREATE INDEX idx_game_moves_game ON game_moves(game_id, move_number);
CREATE INDEX idx_ratings_user    ON ratings(user_id, created_at DESC);
```

### 3.2 Firestore コレクション設計

#### コレクション: `waiting_users`

**TTL: 登録から10分で自動削除（Firestore TTLポリシーまたはバックエンドで管理）**

```
waiting_users/{user_id}
├── user_id       : string   (Firebase UID)
├── nickname      : string   (表示名)
├── rating        : number   (レーティング)
├── avatar_url    : string   (アバターURL)
├── time_limit_sec: number   (希望持ち時間)
├── status        : string   "WAITING" | "MATCHED"
├── created_at    : timestamp (TTL基準、古い順でソート)
└── expires_at    : timestamp (created_at + 10分、TTL用)
```

**クエリ:**
```javascript
// 待機中ユーザー一覧（古い順）
db.collection('waiting_users')
  .where('status', '==', 'WAITING')
  .orderBy('created_at', 'asc')
  .limit(50)
```

#### コレクション: `match_requests`

**TTL: 60秒**

```
match_requests/{request_id}
├── request_id    : string   (自動生成)
├── from_user_id  : string   (申請者 Firebase UID)
├── to_user_id    : string   (申請先 Firebase UID)
├── from_nickname : string
├── status        : string   "PENDING" | "ACCEPTED" | "DECLINED" | "EXPIRED"
├── time_limit_sec: number
├── created_at    : timestamp
└── expires_at    : timestamp (created_at + 60秒)
```

#### コレクション: `game_sessions`

```
game_sessions/{game_id}
├── game_id       : string   (PostgreSQL の games.id と同一)
├── sente_uid     : string
├── gote_uid      : string
├── current_sfen  : string   (現在の局面)
├── current_turn  : string   "SENTE" | "GOTE"
├── sente_time_left: number  (ms)
├── gote_time_left : number  (ms)
├── status        : string   "PLAYING" | "FINISHED"
└── updated_at    : timestamp
```

---

## 4. ロビー・マッチング設計

### 4.1 ロビーメニュー構成

```
ホーム画面 (/)
├── 1. CPU対戦          → レベル選択 (1〜10) → 即対局開始
├── 2. 対戦待機部屋に入室 → Firestoreに自分を登録 → 待機画面
├── 3. 対戦待機部屋ユーザー一覧 → ユーザー選択 → 対戦申し込み
├── 4. 詰将棋           → 手数選択 (3/5/7/9手) → 問題一覧
└── 5. 成績管理         → 戦績・棋譜一覧
```

### 4.2 待機部屋システムフロー

```
[ユーザーA（待機登録）]          [Firestore]           [ユーザーB（一覧参照）]
        │                           │                          │
        │─── 入室ボタン押下 ─────▶  │                           │
        │    waiting_users/{A}      │                          │
        │    を作成 (TTL=10分)      │                           │
        │                           │─── リアルタイム更新 ────▶ │
        │                           │    (一覧に A が表示)      │
        │                           │                          │
        │  ※ブラウザを閉じた場合     │                          │
        │  WebSocket切断を検知 →     │                          │
        │  waiting_users/{A}削除    │                           │
        │                           │                          │
        │  ※10分経過した場合        │                           │
        │  Firestore TTLで自動削除   │                          │
```

### 4.3 マッチング（対戦申込）フロー

```
[ユーザーA（申請者）]        [Firestore]         [ユーザーB（被申請者）]     [Go APIサーバー]
        │                        │                        │                        │
        │ Bを選択して「対戦申込」  │                        │                        │
        │──────────────────────▶│                        │                         │
        │  match_requests/{id}   │─ リアルタイム通知 ───▶ │                         │
        │  を作成 (TTL=60秒)      │  (確認ダイアログ表示)   │                         │
        │                        │                        │                        │
        │ 確認ダイアログ表示      │                        │                         │
        │  (「Yes」/「No」)        │       「Yes」押下       │                        │
        │                        │ ◀─────────────────────│                        │
        │                        │  status="ACCEPTED"     │                        │
        │                        │─ 更新通知 ────────────▶│                        │
        │◀───────────────────── │                        │                         │
        │  (両者が「Yes」を確認)  │                        │                         │
        │                        │                        │                        │
        │─── POST /api/v1/games/start ────────────────────────────────────────────▶│
        │    { match_request_id }│                        │                        │
        │                        │                        │   game_id, token 発行   │
        │                        │                        │   game_sessions 作成    │
        │                        │                        │   waiting_users 両者削除│
        │◀───────────────────────────────────────────────────────────── game_token │
        │                        │                        │◀─────────── game_token │
        │                        │                        │                        │
        │ /game/{game_id}?token= へリダイレクト            │ 同URLへリダイレクト      │
```

### 4.4 セッション切断時のクリーンアップ

```go
// WebSocket接続切断時の処理 (Go)
func (h *GameHub) handleDisconnect(client *Client) {
    // 1. waiting_users から即座に削除
    h.firestoreClient.Collection("waiting_users").
        Doc(client.UserID).Delete(ctx)

    // 2. 対局中なら時間切れ扱いで処理
    if session := h.getActiveSession(client.UserID); session != nil {
        session.HandleTimeout(client.Side)
    }
}
```

---

## 5. API設計

### 5.1 REST API エンドポイント

| メソッド | パス | 説明 | 認証 |
|---------|------|------|------|
| POST | /api/v1/auth/verify | Firebaseトークン検証・ユーザー初期化 | - |
| GET | /api/v1/users/me | 自分のプロフィール取得 | 必須 |
| PUT | /api/v1/users/me | プロフィール更新（nickname等） | 必須 |
| GET | /api/v1/users/me/games | 対局履歴一覧 | 必須 |
| GET | /api/v1/games/:id | 対局詳細・棋譜取得 | 必須 |
| POST | /api/v1/games/ai | AI対戦開始 | 必須 |
| POST | /api/v1/games/start | マッチング成立→対局開始 | 必須 |
| GET | /api/v1/tsumeshogi | 詰将棋問題一覧（手数でフィルタ） | 必須 |
| GET | /api/v1/tsumeshogi/:id | 詰将棋問題詳細 | 必須 |
| POST | /api/v1/tsumeshogi/:id/result | 詰将棋結果送信 | 必須 |
| GET | /api/v1/rankings | ランキング取得 | 必須 |

### 5.2 WebSocket メッセージ仕様

**接続:** `wss://<host>/ws/game/:game_id?token=<game_token>`

```jsonc
// クライアント → サーバー
{ "type": "MOVE",    "move": "7g7f", "elapsed_ms": 1200 }
{ "type": "RESIGN" }
{ "type": "PROMOTE", "choice": true }

// サーバー → クライアント
{ "type": "GAME_START",  "sente": {...}, "gote": {...}, "time_limit": 1800 }
{ "type": "MOVE_ACK",    "move": "7g7f", "sfen": "...", "next_turn": "GOTE",
  "sente_time_left": 1750000, "gote_time_left": 1800000 }
{ "type": "PROMOTE_REQ", "piece": "FU", "to": "1a" }
{ "type": "CHECK",       "king_pos": "5i" }
{ "type": "GAME_END",    "winner": "SENTE", "reason": "CHECKMATE" }
{ "type": "ERROR",       "code": "INVALID_MOVE", "message": "二歩です" }
```

---

## 6. 認証・セキュリティ設計

### 6.1 認証フロー

```
[React App]              [Firebase Auth]        [Go API Server]
    │                          │                      │
    │─── メール+パスワード ───▶│                      │
    │◀──── idToken ────────── │                      │
    │                          │                      │
    │─── Authorization: Bearer {idToken} ────────────▶│
    │                          │◀── VerifyIDToken() ──│
    │                          │─── decoded claims ──▶│
    │◀─── 200 OK + response ───────────────────────── │
```

### 6.2 2FA（TOTP）フロー

Firebase Authentication の TOTP MFA を使用。ユーザーが設定画面から有効/無効を切り替え可能。有効時はGoogle Authenticator等でワンタイムコードが必要。

### 6.3 セキュリティ対策

| 対策 | 実装 |
|------|------|
| JWT検証 | Firebase Admin SDK `auth.VerifyIDToken()` |
| HTTPS強制 | Cloud Load Balancer + Cloud Run |
| CORS | Goミドルウェア（許可ドメイン限定） |
| レートリミット | Cloud Armor |
| SQLインジェクション | プリペアドステートメント |
| 不正手の検証 | サーバー側で全手の合法性を検証 |
| Firestore アクセス制御 | Security Rules でユーザー本人のみ書き込み可 |

---

## 7. AIエンジン連携設計（水匠）

### 7.1 水匠評価関数について

本プロジェクトでは、**やねうら王**の探索エンジンに**水匠の評価関数ファイル（NNUE形式）**を組み合わせて使用する。

**⚠️ 重要: 評価関数ファイルの入手方法**

**本プロジェクトでは水匠5.7（nn.bin）を使用する。**

| ファイル | 入手方法 | 費用 |
|---------|---------|------|
| **やねうら王 v8.30git**（探索エンジン）| GitHubタグのソースをDockerfile内でビルド | 無料 |
| **水匠5.7 nn.bin**（評価関数）| https://github.com/yaneurao/YaneuraOu/releases/download/suisho5/Suisho5.7z | 無料 |

**⚠️ やねうら王 v8.30git の Linux バイナリ配布は存在しない。**  
Dockerfileのビルドステージ内でソースコードをダウンロード・コンパイルして取得する（後述 9.2 のDockerfileを参照）。

**ローカル動作確認手順（WSL2 Ubuntu 24.04 LTS で検証済み）**

```bash
# 1. ビルド環境を準備
sudo apt update && sudo apt install -y build-essential wget

# 2. ソースコードを取得・展開
mkdir -p ~/shogi-dev && cd ~/shogi-dev
wget https://github.com/yaneurao/YaneuraOu/archive/refs/tags/v8.30git.tar.gz
tar -zxvf v8.30git.tar.gz
cd YaneuraOu-8.30git/source

# 3. AVX2 指定でビルド（g++ を明示・Cloud Run は AVX2 対応済み）
make clean
make -j$(nproc) TARGET_CPU=AVX2 COMPILER=g++
# -> 同ディレクトリに YaneuraOu-by-gcc が生成される

# 4. 水匠5.7 評価関数を配置
mkdir eval
wget https://github.com/yaneurao/YaneuraOu/releases/download/suisho5/Suisho5.7z
7z e Suisho5.7z -oeval nn.bin   # eval/nn.bin に展開（フラット構造・確認済み）

# 5. 動作確認（USIプロトコルテスト）
echo -e "usi\nisready\nquit" | ./YaneuraOu-by-gcc
# -> "usiok" と "readyok" が出力されれば成功
```

**⚠️ Cloud RunはAVX2対応済み（確認済み）**  
参考: https://cloud.google.com/run/docs/container-contract?hl=ja#cpu

### 7.2 Cloud Run スペック設定

水匠の評価関数はメモリ・CPU集約型のため、game-serverには高スペックを割り当てる。

```yaml
# cloud-run-game-server.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: go-suisho-shogi-game
spec:
  template:
    spec:
      containerConcurrency: 4
      timeoutSeconds: 3600
      containers:
        - image: REGION-docker.pkg.dev/PROJECT/shogi/game-server:latest
          resources:
            limits:
              cpu: "4"          # 4 vCPU
              memory: "8Gi"     # 8GB RAM（水匠のHash用）
          env:
            - name: ENGINE_HASH_MB
              value: "4096"     # 評価関数Hash: 4GB
            - name: ENGINE_THREADS
              value: "2"
```

### 7.3 USIプロトコル通信フロー

```
[Go game-server]                    [水匠プロセス (os/exec)]
    │                                        │
    │──── "usi\n" ──────────────────────────▶│
    │◀─── "usiok\n" ─────────────────────── │
    │──── "setoption name Hash value 4096\n"▶│
    │──── "setoption name Threads value 2\n"▶│
    │──── "setoption name Depth_Limit value 5\n"▶│  ← レベル調整
    │──── "isready\n" ──────────────────────▶│
    │◀─── "readyok\n" ───────────────────── │
    │──── "position sfen {SFEN} moves ...\n"▶│
    │──── "go btime 0 wtime 0 byoyomi 3000\n"▶│
    │◀─── "bestmove 7g7f\n" ──────────────  │
```

### 7.4 AIレベルとエンジン設定の対応

| レベル | Depth_Limit | 思考時間(ms) | 想定棋力 |
|--------|-------------|-------------|--------|
| 1 | 1 | 100 | 入門 |
| 2 | 2 | 300 | 初級 |
| 3 | 3 | 500 | 初級+ |
| 4 | 4 | 1000 | 中級 |
| 5 | 5 | 2000 | 中級+ |
| 6 | 7 | 3000 | 上級 |
| 7 | 9 | 5000 | 上級+ |
| 8 | 12 | 7000 | 強い |
| 9 | 15 | 10000 | 非常に強い |
| 10 | 無制限 | 15000 | 最強 |

---

## 8. フロントエンド設計

### 8.1 画面一覧

| 画面 | パス | 概要 |
|------|------|------|
| ログイン | `/login` | Firebase Auth UI |
| ホーム（ロビー） | `/` | メニュー選択 |
| 待機部屋 | `/lobby/waiting` | 自分の待機登録・一覧表示 |
| 対局確認ダイアログ | （モーダル） | 対戦申込の Yes/No |
| 対局画面 | `/game/:id` | メイン将棋盤 |
| CPU対戦設定 | `/game/ai` | レベル選択 |
| 詰将棋選択 | `/tsume` | 手数・問題選択 |
| マイページ | `/mypage` | 戦績・棋譜一覧 |
| 棋譜再生 | `/game/:id/replay` | 棋譜再生 |
| 設定 | `/settings` | 2FA・サウンド等 |

### 8.2 状態管理（Zustand）

```typescript
// stores/lobbyStore.ts
interface LobbyState {
  waitingUsers: WaitingUser[];     // Firestoreリアルタイム同期
  pendingRequest: MatchRequest | null;
  myStatus: 'IDLE' | 'WAITING' | 'MATCHED';
  
  enterWaitingRoom: (timeLimitSec: number) => Promise<void>;
  leaveWaitingRoom: () => Promise<void>;
  requestMatch: (targetUserId: string) => Promise<void>;
  acceptMatch: (requestId: string) => Promise<void>;
  declineMatch: (requestId: string) => Promise<void>;
}

// stores/gameStore.ts
interface GameState {
  gameId: string | null;
  board: Board;                  // 9x9 盤面
  hands: { sente: PieceCount; gote: PieceCount };
  currentTurn: 'SENTE' | 'GOTE';
  selectedCell: Position | null;
  legalMoves: Position[];        // ガイド表示用
  timeLeft: { sente: number; gote: number };
  status: GameStatus;
  promoteDialog: { open: boolean; piece: Piece; to: Position } | null;
}
```

### 8.3 ニックネーム表示ロジック

```typescript
// utils/displayName.ts
export function getDisplayName(user: User): string {
  return user.nickname || user.firebaseUid;  // nickname優先
}
```

### 8.4 盤面レスポンシブ設計

```
PC (≥ 768px):                      スマホ (< 768px):
┌───────────────────────────────┐   ┌──────────────────┐
│  後手情報  │      将棋盤       │   │   後手情報        │
│  持ち駒    │   (450px固定)     │   │   持ち駒         │
│           ├────────────────-──│   ├──────────────────┤
│           │  操作ボタン        │   │   将棋盤 (100vw) │
│           │  対局時計          │   ├──────────────────┤
│  先手情報 │                    │   │   先手情報       │
│  持ち駒   │                    │   │   持ち駒         │
└───────────────────────────────┘   └──────────────────┘
```

---

## 9. インフラ構成

### 9.1 GCPサービス構成

```
GCP Project: go-suisho-shogi-prod
│
├── Firebase Hosting          ← React SPA (CDN配信)
├── Firebase Authentication   ← ユーザー認証 + 2FA (TOTP)
├── Firestore                 ← 待機部屋・マッチング・セッション状態
│
├── Cloud Run
│   ├── go-suisho-shogi-api          ← REST APIサーバー (Go) [CPU: 1, Mem: 512Mi]
│   └── go-suisho-shogi-game         ← WebSocket+AIサーバー (Go) [CPU: 4, Mem: 8Gi]
│                               ※ 水匠のHash用に大容量メモリが必要
│
├── Cloud SQL (PostgreSQL 15)
│   ├── Instance: go-suisho-shogi-db
│   └── DB: shogi_production
│
├── Artifact Registry         ← Dockerイメージ管理
├── Cloud Build               ← CI/CDパイプライン
├── Cloud Load Balancer       ← HTTPS終端・ルーティング
├── Cloud Armor               ← WAF・DDoS対策
├── Cloud Storage             ← 棋譜ファイル・アバター画像
├── Secret Manager            ← DB接続情報・APIキー
└── Cloud Monitoring          ← ログ・メトリクス監視
```

### 9.2 Dockerfile（game-server）

マルチステージビルドを採用。やねうら王 v8.30git はバイナリ配布がないためソースビルド。
ビルドに使用したソース・アーカイブ・ビルドツールは最終イメージに含まれない。

```dockerfile
# ステージ1: Go アプリビルド
FROM golang:1.23-bookworm AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /game-server ./cmd/game

# ステージ2: やねうら王 ソースビルド
FROM debian:bookworm-slim AS engine-builder
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential wget ca-certificates p7zip-full && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build
# ソースをダウンロード・AVX2 指定でビルド
RUN wget -q https://github.com/yaneurao/YaneuraOu/archive/refs/tags/v8.30git.tar.gz \
    -O v8.30git.tar.gz && tar -zxf v8.30git.tar.gz && rm v8.30git.tar.gz
WORKDIR /build/YaneuraOu-8.30git/source
RUN make clean && make -j$(nproc) TARGET_CPU=AVX2 COMPILER=g++

# 水匠5.7 評価関数をダウンロード・展開
RUN mkdir -p /build/eval && \
    wget -q https://github.com/yaneurao/YaneuraOu/releases/download/suisho5/Suisho5.7z \
        -O /tmp/Suisho5.7z && \
    7z e /tmp/Suisho5.7z -o/build/eval nn.bin && rm /tmp/Suisho5.7z

# USI 動作確認（usiok・readyok の両方を確認）
RUN echo -e "usi\nisready\nquit" | timeout 30 ./YaneuraOu-by-gcc 2>/dev/null \
    | tee /tmp/usi_check.txt && \
    grep -q "usiok"   /tmp/usi_check.txt && \
    grep -q "readyok" /tmp/usi_check.txt

# ステージ3: 実行イメージ（ソース・ビルドツールを含まない軽量イメージ）
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=go-builder     /game-server .
COPY --from=engine-builder /build/YaneuraOu-8.30git/source/YaneuraOu-by-gcc ./engine/YaneuraOu
COPY --from=engine-builder /build/eval/nn.bin ./engine/eval/nn.bin
RUN chmod +x ./engine/YaneuraOu
ENV PORT=8080
ENV ENGINE_PATH=/app/engine/YaneuraOu
ENV ENGINE_EVAL_DIR=/app/engine/eval
EXPOSE 8080
ENTRYPOINT ["/app/game-server"]
```

---

## 10. CI/CDパイプライン

### 10.1 パイプライン全体像

```
[開発者] git push origin main
    │
    ▼
[GitHub: mainブランチ]
    │ Webhook
    ▼
[Cloud Build Trigger]
    │
    ├── Step 1: go test（ユニットテスト）
    │     └── テストレポートをCloud Storageへ保存
    │
    ├── Step 2: Dockerfile ソースビルド設定チェック
    │     └── Dockerfile にソースビルド・動作確認の記述があるか検証
    │
    ├── Step 3: Docker イメージビルド
    │     └── Dockerfile に基づきビルド
    │
    ├── Step 4: Artifact Registry へ push
    │     └── REGION-docker.pkg.dev/PROJECT/shogi/game-server:SHA
    │
    └── Step 5: Cloud Run へデプロイ
          └── go-suisho-shogi-api & go-suisho-shogi-game を新リビジョンで更新
```

### 10.2 Terraform 管理リソース

Terraform で以下を手動 `terraform apply` にて構築・管理する。

```hcl
# main.tf（概要）
resource "google_cloud_run_v2_service" "game_server" { ... }
resource "google_cloud_run_v2_service" "api_server"  { ... }
resource "google_sql_database_instance" "main"        { ... }
resource "google_artifact_registry_repository" "shogi"{ ... }
resource "google_cloudbuild_trigger" "main_push"      { ... }
resource "google_firestore_database" "default"        { ... }
resource "google_secret_manager_secret" "db_password" { ... }
```

### 10.3 Cloud Build 設定ファイル

```yaml
# cloudbuild.yaml
steps:
  # Step 1: ユニットテスト実行
  - name: 'golang:1.23'
    entrypoint: 'bash'
    args:
      - '-c'
      - |
        go test ./... -v -coverprofile=coverage.out 2>&1 | tee test-report.txt
        go tool cover -html=coverage.out -o coverage.html

  # テストレポートをGCSへ保存
  - name: 'gcr.io/cloud-builders/gsutil'
    args:
      - cp
      - test-report.txt
      - coverage.html
      - gs://${PROJECT_ID}-test-reports/${BUILD_ID}/

  # Step 2: Dockerfile ソースビルド設定チェック
  # やねうら王はバイナリ配布がないためDockerfile内でソースビルドする。
  # ここではDockerfileにソースビルド・USI動作確認の記述が含まれるか検証する。
  - name: 'debian:bookworm-slim'
    entrypoint: 'bash'
    args:
      - '-c'
      - |
        grep -q "v8.30git.tar.gz"   backend/Dockerfile.game \
          || (echo "❌ やねうら王ソースビルドの記述がありません" && exit 1)
        grep -q "TARGET_CPU=AVX2"   backend/Dockerfile.game \
          || (echo "❌ AVX2 ビルド指定がありません" && exit 1)
        grep -q "readyok"           backend/Dockerfile.game \
          || (echo "❌ USI 動作確認ステップがありません" && exit 1)
        grep -q "Suisho5.7z"        backend/Dockerfile.game \
          || (echo "❌ 水匠5.7 ダウンロード設定がありません" && exit 1)
        echo "✅ Dockerfile ソースビルド設定チェック OK"

  # Step 3: Dockerビルド
  - name: 'gcr.io/cloud-builders/docker'
    args:
      - build
      - -t
      - '${_REGION}-docker.pkg.dev/${PROJECT_ID}/shogi/game-server:${SHORT_SHA}'
      - .

  # Step 4: Artifact Registryへpush
  - name: 'gcr.io/cloud-builders/docker'
    args:
      - push
      - '${_REGION}-docker.pkg.dev/${PROJECT_ID}/shogi/game-server:${SHORT_SHA}'

  # Step 5: Cloud Runへデプロイ
  - name: 'gcr.io/google.com/cloudsdktool/cloud-sdk'
    entrypoint: 'gcloud'
    args:
      - run
      - deploy
      - go-suisho-shogi-game
      - --image
      - '${_REGION}-docker.pkg.dev/${PROJECT_ID}/shogi/game-server:${SHORT_SHA}'
      - --region
      - ${_REGION}

substitutions:
  _REGION: asia-northeast1

options:
  logging: CLOUD_LOGGING_ONLY
```

### 10.4 テストレポートの確認方法

```bash
# Cloud Storageからテストレポートをダウンロード
gsutil cp gs://${PROJECT_ID}-test-reports/${BUILD_ID}/test-report.txt .
gsutil cp gs://${PROJECT_ID}-test-reports/${BUILD_ID}/coverage.html .

# ブラウザでカバレッジ確認
open coverage.html
```

---

## 11. 開発Phase

| フェーズ |  内容 |
|---------|------|
| [Phase 1](./PHASE1_SETUP.md) | Terraform構築・Firebase/Firestore設定・DB構築 |
| [Phase 2](./PHASE2_GO-API.md) |  Go APIサーバー・将棋ルール実装・認証連携 |
| [Phase 3](./PHASE3_WebSocket.md) |  WebSocket対局サーバー・水匠AI連携 |
| [Phase 4](./PHASE4_Firestore.md) |  Firestoreロビー・マッチングシステム |
| [Phase 5](./PHASE5_React.md) |  React フロントエンド実装 |
| [Phase 6](./PHASE6_TSUME.md) |  詰将棋モード・戦績機能 |
| [Phase 7](./PHASE7_CICD.md) |  CI/CDパイプライン整備・ユニットテスト充実 |
| [Phase 8](./PHASE8_DEPLOY.md) |  本番デプロイ・監視設定 |

---

*本設計書は仕様変更に伴い随時更新します。 v2.1 (2026-04-02)*

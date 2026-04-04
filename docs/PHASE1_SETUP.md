# Phase 1: インフラ構築 セットアップ手順

## 前提条件

- GCP プロジェクトが作成済みであること
- `gcloud` CLI がインストール済みであること
- `terraform` >= 1.7.0 がインストール済みであること
- GitHub リポジトリが作成済みであること

---
## 📖 システム設計書

[システム設計書](./system-design.md) ：アーキテクチャ・ER図・API仕様・マッチングフロー

---

## 手順

### 1. gcloud 認証

```bash
gcloud auth login
gcloud auth application-default login
gcloud config set project YOUR_PROJECT_ID
```

---

### 2. Terraform ステート用 GCS バケットを作成

```bash
PROJECT_ID=$(gcloud config get-value project)
gsutil mb -l asia-northeast1 gs://${PROJECT_ID}-tfstate
gsutil versioning set on gs://${PROJECT_ID}-tfstate
```

---

### 3. provider.tf のバケット名を修正

```hcl
# terraform/provider.tf
backend "gcs" {
  bucket = "${PROJECT_ID}-tfstate"  # ← 実際のプロジェクトIDに変更
  prefix = "go-suisho-shogi/prod"
}
```

---

### 4. terraform.tfvars を設定

```bash
cp terraform/environments/prod/terraform.tfvars terraform/terraform.tfvars
# エディタで project_id 等を実際の値に変更
```

---

### 5. Terraform 初期化・適用

```bash
cd terraform

# 初期化
terraform init

# 実行計画を確認
terraform plan -var="db_password=$(openssl rand -base64 32)"

# 適用（DB パスワードはランダム生成）
DB_PASSWORD=$(openssl rand -base64 32)
terraform apply -var="db_password=${DB_PASSWORD}"

# DB パスワードは安全な場所に保管すること
echo "DB_PASSWORD: ${DB_PASSWORD}"
```

---

### 6. Firebase サービスアカウントキーを Secret Manager に登録

```bash
# Firebase コンソールからサービスアカウントキーをダウンロード
# [プロジェクト設定] > [サービスアカウント] > [新しい秘密鍵を生成]

gcloud secrets versions add go-suisho-shogi-firebase-credentials \
  --data-file=serviceAccountKey.json
```

---

### 7. Cloud Build と GitHub リポジトリを接続

```bash
# GCP コンソール > Cloud Build > リポジトリ > 接続
# GitHub アカウントと go-suisho-shogi リポジトリを接続する
# (terraform/cloud_build.tf の owner と name を実際の値に変更)
```

---

### 8. Firestore Security Rules を設定

```
# firestore.rules
rules_version = '2';
service cloud.firestore {
  match /databases/{database}/documents {

    // 待機ユーザー: 本人のみ書き込み可
    match /waiting_users/{userId} {
      allow read: if request.auth != null;
      allow write: if request.auth != null && request.auth.uid == userId;
    }

    // マッチングリクエスト: 申請者が作成、当事者のみ更新可
    match /match_requests/{requestId} {
      allow read: if request.auth != null &&
        (request.auth.uid == resource.data.from_user_id ||
         request.auth.uid == resource.data.to_user_id);
      allow create: if request.auth != null;
      allow update: if request.auth != null &&
        (request.auth.uid == resource.data.from_user_id ||
         request.auth.uid == resource.data.to_user_id);
    }

    // ゲームセッション: 対局者のみ読み取り可
    match /game_sessions/{gameId} {
      allow read: if request.auth != null &&
        (request.auth.uid == resource.data.sente_uid ||
         request.auth.uid == resource.data.gote_uid);
      allow write: if false; // サーバー側（Admin SDK）のみ書き込み可
    }
  }
}
```

---

### 9. 動作確認

```bash
# Cloud Run サービスの URL を確認
terraform output api_server_url
terraform output game_server_url

# ヘルスチェック
curl $(terraform output -raw api_server_url)/healthz
# -> {"status":"ok"} が返れば成功

# Cloud SQL 接続確認（Cloud Run から）
gcloud run services describe go-suisho-shogi-api --region=asia-northeast1
```

---

## 完了チェックリスト

- [ ] GCP API が全て有効化されている
- [ ] VPC / サブネット / VPC コネクタが作成済み
- [ ] Cloud SQL インスタンスが起動している
- [ ] Firestore データベースが作成済み（TTLポリシー・インデックス含む）
- [ ] Artifact Registry リポジトリが作成済み
- [ ] Secret Manager にDB接続情報・Firebaseキーが登録済み
- [ ] Cloud Run サービスが起動している（api / game）
- [ ] Cloud Build トリガーが GitHub と連携済み
- [ ] `/healthz` エンドポイントが200を返す

---

## 次のステップ

Phase 1 完了後、**Phase 2: Go APIサーバー実装** へ進む。

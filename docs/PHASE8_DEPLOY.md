# Phase 8: 本番デプロイ手順書

## 前提条件チェックリスト

- [ ] Phase 2〜7 のコードがすべて `main` ブランチにマージ済み
- [ ] [水匠プログラムソースコードダウンロードURL](https://github.com/yaneurao/YaneuraOu/archive/refs/tags/v8.30git.tar.gz) が有効であること
- [ ] [水匠5.7評価関数ダウンロードURL](https://github.com/yaneurao/YaneuraOu/releases/download/suisho5/Suisho5.7z) が有効であること（やねうら王のソースビルドはDockerfile内で自動実行）
- [ ] GCPプロジェクトが作成済み（課金有効）
- [ ] `gcloud` CLI, `terraform`, `firebase` CLI がインストール済み

---
## 📖 システム設計書

[システム設計書](./system-design.md) ：アーキテクチャ・ER図・API仕様・マッチングフロー

---

## Step 1: インフラ構築（Terraform）

```bash
cd terraform

# GCS バケット（Terraformステート管理用）を作成
PROJECT_ID=$(gcloud config get-value project)
gsutil mb -l asia-northeast1 gs://${PROJECT_ID}-tfstate
gsutil versioning set on gs://${PROJECT_ID}-tfstate

# provider.tf の bucket 名を修正
sed -i "s/YOUR_PROJECT_ID/${PROJECT_ID}/" provider.tf

# terraform.tfvars を設定
cp environments/prod/terraform.tfvars terraform.tfvars
sed -i "s/YOUR_PROJECT_ID/${PROJECT_ID}/g" terraform.tfvars

# 初期化・デプロイ
terraform init
DB_PASSWORD=$(openssl rand -base64 32)
terraform apply -var="db_password=${DB_PASSWORD}"

# DB パスワードを安全に記録（Secret Manager にも自動登録済み）
echo "DB_PASSWORD=${DB_PASSWORD}" >> .secrets_local  # .gitignore に追加すること
```

---

## Step 2: Firebase サービスアカウントキー登録

```bash
# Firebase コンソール →「プロジェクトの設定」→「サービスアカウント」
# →「新しい秘密鍵を生成」→ serviceAccountKey.json をダウンロード

gcloud secrets versions add go-suisho-shogi-firebase-credentials \
  --data-file=serviceAccountKey.json

# ダウンロード後はローカルから削除
rm serviceAccountKey.json
```

---

## Step 3: DBマイグレーション実行

```bash
# Cloud SQL Auth Proxy を使ってローカルから接続
wget https://storage.googleapis.com/cloud-sql-connectors/cloud-sql-proxy/v2.11.0/cloud-sql-proxy.linux.amd64 \
  -O cloud-sql-proxy && chmod +x cloud-sql-proxy

INSTANCE=$(gcloud sql instances describe go-suisho-shogi-db \
  --format="value(connectionName)")
./cloud-sql-proxy ${INSTANCE} --port=5433 &

# マイグレーション実行
psql "host=127.0.0.1 port=5433 dbname=shogi_production \
      user=shogi_app password=${DB_PASSWORD} sslmode=disable" \
  -f backend/internal/db/migrations/001_initial_schema.sql

psql "host=127.0.0.1 port=5433 dbname=shogi_production \
      user=shogi_app password=${DB_PASSWORD} sslmode=disable" \
  -f backend/internal/db/migrations/002_tsume_seed.sql

# プロキシ停止
kill %1
```

---

## Step 4: GitHub ↔ Cloud Build 連携

```bash
# GCP コンソール →「Cloud Build」→「トリガー」→「リポジトリを接続」
# 以下の手順で GitHub リポジトリを接続:
# 1. [リポジトリを接続] をクリック
# 2. GitHub を選択し OAuth 認証
# 3. go-suisho-shogi リポジトリを選択
# 4. cloud_build.tf の owner・name を実際の値に修正後 terraform apply

# Terraform でトリガーを再適用
cd terraform
sed -i "s/YOUR_GITHUB_ORG/実際のGitHub組織名/" cloud_build.tf
sed -i "s/go-suisho-shogi/実際のリポジトリ名/" cloud_build.tf
terraform apply
```

---

## Step 5: 初回 Docker イメージをビルド・push

```bash
REGION="asia-northeast1"
REPO="${REGION}-docker.pkg.dev/${PROJECT_ID}/shogi"

# Docker 認証設定
gcloud auth configure-docker ${REGION}-docker.pkg.dev

# APIサーバーをビルド・push
docker build -t ${REPO}/api-server:latest -f backend/Dockerfile.api backend/
docker push ${REPO}/api-server:latest

# ゲームサーバーをビルド・push（水匠バイナリが必要）
docker build -t ${REPO}/game-server:latest -f backend/Dockerfile.game backend/
docker push ${REPO}/game-server:latest
```

---

## Step 6: フロントエンドをビルド・デプロイ

```bash
cd frontend

# .env.local を設定（Firebase Console の設定値を使用）
cp .env.local.example .env.local
# エディタで VITE_FIREBASE_* と VITE_API_BASE_URL・VITE_WS_BASE_URL を設定

# ビルド
npm install
npm run build

# Firebase Hosting へデプロイ
firebase login
firebase use ${PROJECT_ID}
firebase deploy --only hosting
```

---

## Step 7: Firestore Security Rules のデプロイ

```bash
firebase deploy --only firestore:rules
```

---

## Step 8: 動作確認

```bash
# APIサーバーのヘルスチェック
API_URL=$(gcloud run services describe go-suisho-shogi-api \
  --region=asia-northeast1 --format="value(status.url)")
curl ${API_URL}/healthz
# -> {"status":"ok"}

# ゲームサーバーのヘルスチェック
GAME_URL=$(gcloud run services describe go-suisho-shogi-game \
  --region=asia-northeast1 --format="value(status.url)")
curl ${GAME_URL}/healthz
# -> {"status":"ok","active_sessions":0}

# フロントエンドの確認
echo "https://${PROJECT_ID}.web.app"
```

---

## Step 9: CI/CDパイプライン動作確認

```bash
# main ブランチへ push して Cloud Build が起動することを確認
git add .
git commit -m "chore: initial deploy"
git push origin main

# Cloud Build コンソールでパイプラインの進行を確認
# https://console.cloud.google.com/cloud-build/builds

# テストレポートの確認
BUILD_ID=$(gcloud builds list --limit=1 --format="value(id)")
gsutil ls gs://${PROJECT_ID}-test-reports/${BUILD_ID}/
gsutil cp gs://${PROJECT_ID}-test-reports/${BUILD_ID}/coverage.html .
open coverage.html  # or xdg-open coverage.html (Linux)
```

---

## 完了チェックリスト

- [ ] `terraform apply` が成功している
- [ ] DBマイグレーションが完了している
- [ ] `curl /healthz` が `{"status":"ok"}` を返す
- [ ] Firebase Hosting にフロントエンドがデプロイされている
- [ ] Firestore Security Rules が適用されている
- [ ] ブラウザからログイン・ホーム画面表示ができる
- [ ] CPU対戦が起動し、水匠が指し手を返す
- [ ] Cloud Build が main push で自動起動する
- [ ] テストレポートが GCS に保存されている

---

## トラブルシューティング

### やねうら王が起動しない
```bash
# コンテナ内でバイナリを直接確認
gcloud run jobs execute debug-engine --region=asia-northeast1
# または docker run で確認
docker run --rm ${REPO}/game-server:latest \
  sh -c 'echo -e "usi\nisready\nquit" | ./engine/YaneuraOu'
```

### Cloud SQL に接続できない
```bash
# VPC コネクタのステータスを確認
gcloud compute networks vpc-access connectors describe go-suisho-shogi-connector \
  --region=asia-northeast1
# Cloud Run のサービスアカウントに cloudsql.client ロールがあるか確認
gcloud projects get-iam-policy ${PROJECT_ID} \
  --flatten="bindings[].members" \
  --filter="bindings.members:go-suisho-shogi-cloud-run@"
```

### Firestore TTL が動作しない
```bash
# TTL ポリシーの適用には最大24時間かかる場合がある
# 手動クリーンアップの確認:
firebase firestore:delete --all-collections  # 注意: 本番では使用しないこと
```

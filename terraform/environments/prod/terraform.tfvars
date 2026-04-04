# environments/prod/terraform.tfvars
# ── 実際の値に変更してから使用すること ──

project_id          = "YOUR_PROJECT_ID"       # ← GCPプロジェクトID
firebase_project_id = "YOUR_PROJECT_ID"       # ← GCPプロジェクトIDと同一
region              = "asia-northeast1"
zone                = "asia-northeast1-a"
env                 = "prod"

# db_password は Secret Manager で管理するため、
# 初回のみ以下のコマンドで渡す:
# terraform apply -var="db_password=$(openssl rand -base64 32)"

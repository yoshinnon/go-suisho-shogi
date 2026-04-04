# Cloud Run 用サービスアカウント
resource "google_service_account" "cloud_run" {
  account_id   = "go-suisho-shogi-cloud-run"
  display_name = "Go-Suisho-Shogi Cloud Run Service Account"
}

# Cloud Build 用サービスアカウント
resource "google_service_account" "cloud_build" {
  account_id   = "go-suisho-shogi-cloud-build"
  display_name = "Go-Suisho-Shogi Cloud Build Service Account"
}

# Cloud Run SA に必要な権限を付与
locals {
  cloud_run_roles = [
    "roles/cloudsql.client",           # Cloud SQL 接続
    "roles/secretmanager.secretAccessor", # Secret Manager 読み取り
    "roles/datastore.user",            # Firestore 読み書き
    "roles/storage.objectViewer",      # Cloud Storage 読み取り
    "roles/monitoring.metricWriter",   # Cloud Monitoring メトリクス書き込み
    "roles/logging.logWriter",         # Cloud Logging 書き込み
  ]
}

resource "google_project_iam_member" "cloud_run" {
  for_each = toset(local.cloud_run_roles)

  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.cloud_run.email}"
}

# Cloud Build SA に必要な権限を付与
locals {
  cloud_build_roles = [
    "roles/run.admin",                    # Cloud Run デプロイ
    "roles/artifactregistry.writer",      # Artifact Registry push
    "roles/secretmanager.secretAccessor", # Secret Manager 読み取り
    "roles/iam.serviceAccountUser",       # SA になりすます
    "roles/storage.admin",                # GCS テストレポート保存
    "roles/logging.logWriter",
  ]
}

resource "google_project_iam_member" "cloud_build" {
  for_each = toset(local.cloud_build_roles)

  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.cloud_build.email}"
}

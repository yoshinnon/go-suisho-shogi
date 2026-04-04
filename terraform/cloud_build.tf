# テストレポート保存用 GCS バケット
resource "google_storage_bucket" "test_reports" {
  name          = "${var.project_id}-test-reports"
  location      = var.region
  force_destroy = false

  uniform_bucket_level_access = true

  lifecycle_rule {
    action { type = "Delete" }
    condition { age = 90 } # 90日後に自動削除
  }
}

# Cloud Build SA に GCS バケットへの書き込み権限
resource "google_storage_bucket_iam_member" "cloud_build_test_reports" {
  bucket = google_storage_bucket.test_reports.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${google_service_account.cloud_build.email}"
}

# Cloud Build トリガー（GitHub main ブランチ push 時）
resource "google_cloudbuild_trigger" "main_push" {
  name            = "go-suisho-shogi-main-push"
  description     = "main ブランチへの push で CI/CD を起動"
  service_account = google_service_account.cloud_build.id

  github {
    owner = "YOUR_GITHUB_ORG"   # ← 実際の GitHub org/user に変更
    name  = "go-suisho-shogi"          # ← 実際のリポジトリ名に変更
    push {
      branch = "^main$"
    }
  }

  filename = "cloudbuild.yaml"

  substitutions = {
    _REGION     = var.region
    _PROJECT_ID = var.project_id
    _REPO       = "${var.region}-docker.pkg.dev/${var.project_id}/shogi"
  }

  depends_on = [
    google_project_service.apis,
    google_artifact_registry_repository.shogi,
  ]
}

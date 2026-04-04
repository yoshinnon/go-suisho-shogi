# Artifact Registry リポジトリ
resource "google_artifact_registry_repository" "shogi" {
  location      = var.region
  repository_id = "shogi"
  format        = "DOCKER"
  description   = "Go-Suisho-Shogi Docker イメージリポジトリ"

  cleanup_policies {
    id     = "keep-last-10"
    action = "KEEP"
    most_recent_versions {
      keep_count = 10
    }
  }

  depends_on = [google_project_service.apis]
}

# Cloud Build SA に Artifact Registry への書き込み権限
resource "google_artifact_registry_repository_iam_member" "cloud_build_writer" {
  location   = google_artifact_registry_repository.shogi.location
  repository = google_artifact_registry_repository.shogi.name
  role       = "roles/artifactregistry.writer"
  member     = "serviceAccount:${google_service_account.cloud_build.email}"
}

# Cloud Run SA に Artifact Registry からの読み取り権限
resource "google_artifact_registry_repository_iam_member" "cloud_run_reader" {
  location   = google_artifact_registry_repository.shogi.location
  repository = google_artifact_registry_repository.shogi.name
  role       = "roles/artifactregistry.reader"
  member     = "serviceAccount:${google_service_account.cloud_run.email}"
}

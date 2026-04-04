# アバター画像・棋譜ファイル用バケット
resource "google_storage_bucket" "assets" {
  name          = "${var.project_id}-shogi-assets"
  location      = var.region
  force_destroy = false

  uniform_bucket_level_access = true

  cors {
    origin          = ["https://${var.project_id}.web.app"]
    method          = ["GET", "HEAD"]
    response_header = ["Content-Type"]
    max_age_seconds = 3600
  }
}

# Cloud Run SA に assets バケットへの書き込み権限
resource "google_storage_bucket_iam_member" "cloud_run_assets_writer" {
  bucket = google_storage_bucket.assets.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${google_service_account.cloud_run.email}"
}

# 一般ユーザーはアバター画像を読み取り可能
resource "google_storage_bucket_iam_member" "public_read" {
  bucket = google_storage_bucket.assets.name
  role   = "roles/storage.objectViewer"
  member = "allUsers"
}

# Firestore データベース
resource "google_firestore_database" "main" {
  provider    = google-beta
  project     = var.project_id
  name        = "(default)"
  location_id = "asia-northeast1"
  type        = "FIRESTORE_NATIVE"

  # ポイントインタイムリカバリ有効
  point_in_time_recovery_enablement = "POINT_IN_TIME_RECOVERY_ENABLED"

  depends_on = [google_project_service.apis]
}

# waiting_users コレクションの TTL ポリシー（expires_at フィールド基準、10分）
resource "google_firestore_field" "waiting_users_ttl" {
  provider   = google-beta
  project    = var.project_id
  database   = google_firestore_database.main.name
  collection = "waiting_users"
  field      = "expires_at"

  ttl_config {}

  depends_on = [google_firestore_database.main]
}

# match_requests コレクションの TTL ポリシー（expires_at フィールド基準、60秒）
resource "google_firestore_field" "match_requests_ttl" {
  provider   = google-beta
  project    = var.project_id
  database   = google_firestore_database.main.name
  collection = "match_requests"
  field      = "expires_at"

  ttl_config {}

  depends_on = [google_firestore_database.main]
}

# Firestore インデックス: waiting_users を status + created_at でソート
resource "google_firestore_index" "waiting_users_status_created" {
  provider   = google-beta
  project    = var.project_id
  database   = google_firestore_database.main.name
  collection = "waiting_users"

  fields {
    field_path = "status"
    order      = "ASCENDING"
  }
  fields {
    field_path = "created_at"
    order      = "ASCENDING"
  }

  depends_on = [google_firestore_database.main]
}

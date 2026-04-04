# DB パスワード
resource "google_secret_manager_secret" "db_password" {
  secret_id = "go-suisho-shogi-db-password"

  replication {
    auto {}
  }

  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_version" "db_password" {
  secret      = google_secret_manager_secret.db_password.id
  secret_data = var.db_password
}

# DB 接続文字列（Cloud Run から参照）
resource "google_secret_manager_secret" "db_dsn" {
  secret_id = "go-suisho-shogi-db-dsn"

  replication {
    auto {}
  }

  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_version" "db_dsn" {
  secret = google_secret_manager_secret.db_dsn.id
  secret_data = format(
    "host=%s port=5432 dbname=shogi_production user=shogi_app password=%s sslmode=require",
    google_sql_database_instance.main.private_ip_address,
    var.db_password
  )
}

# Firebase サービスアカウントキー格納先
resource "google_secret_manager_secret" "firebase_credentials" {
  secret_id = "go-suisho-shogi-firebase-credentials"

  replication {
    auto {}
  }

  depends_on = [google_project_service.apis]
}
# ※ firebase_credentials の中身は terraform apply 後に手動で登録:
#    gcloud secrets versions add go-suisho-shogi-firebase-credentials --data-file=serviceAccountKey.json

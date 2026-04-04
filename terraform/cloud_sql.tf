# Cloud SQL インスタンス（PostgreSQL 15）
resource "google_sql_database_instance" "main" {
  name             = "go-suisho-shogi-db"
  database_version = "POSTGRES_15"
  region           = var.region

  settings {
    tier              = "db-custom-2-7680" # 2vCPU, 7.5GB RAM
    availability_type = "REGIONAL"          # 高可用性（フェイルオーバーレプリカあり）
    disk_autoresize   = true
    disk_size         = 20
    disk_type         = "PD_SSD"

    backup_configuration {
      enabled                        = true
      start_time                     = "03:00" # 毎日03:00 JST にバックアップ
      point_in_time_recovery_enabled = true
      transaction_log_retention_days = 7
      backup_retention_settings {
        retained_backups = 14
      }
    }

    ip_configuration {
      ipv4_enabled                                  = false  # パブリックIP無効
      private_network                               = google_compute_network.main.id
      enable_private_path_for_google_cloud_services = true
    }

    database_flags {
      name  = "max_connections"
      value = "200"
    }

    insights_config {
      query_insights_enabled  = true
      query_string_length     = 1024
      record_application_tags = true
      record_client_address   = false
    }

    maintenance_window {
      day          = 7   # 日曜日
      hour         = 4   # 04:00 UTC
      update_track = "stable"
    }
  }

  deletion_protection = true

  depends_on = [
    google_service_networking_connection.private_vpc_connection,
    google_project_service.apis,
  ]
}

# データベース作成
resource "google_sql_database" "shogi" {
  name     = "shogi_production"
  instance = google_sql_database_instance.main.name
}

# DBユーザー
resource "google_sql_user" "app" {
  name     = "shogi_app"
  instance = google_sql_database_instance.main.name
  password = var.db_password
}

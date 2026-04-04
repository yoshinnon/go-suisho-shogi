locals {
  image_api  = var.api_image  != "" ? var.api_image  : "${var.region}-docker.pkg.dev/${var.project_id}/shogi/api-server:latest"
  image_game = var.game_image != "" ? var.game_image : "${var.region}-docker.pkg.dev/${var.project_id}/shogi/game-server:latest"
}

# ── go-suisho-shogi-api（REST APIサーバー）─────────────────────────────────────────
resource "google_cloud_run_v2_service" "api" {
  name     = "go-suisho-shogi-api"
  location = var.region

  template {
    service_account = google_service_account.cloud_run.email

    scaling {
      min_instance_count = 0
      max_instance_count = 10
    }

    vpc_access {
      connector = google_vpc_access_connector.main.id
      egress    = "PRIVATE_RANGES_ONLY"
    }

    containers {
      image = local.image_api

      resources {
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
        cpu_idle          = true   # リクエストがない間はCPUを解放
        startup_cpu_boost = true   # コールドスタート時にCPUを増強
      }

      env {
        name  = "ENV"
        value = var.env
      }
      env {
        name  = "GCP_PROJECT_ID"
        value = var.project_id
      }

      # Secret Manager から DB接続文字列を注入
      env {
        name = "DATABASE_DSN"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.db_dsn.secret_id
            version = "latest"
          }
        }
      }

      # Secret Manager から Firebase認証情報を注入
      volume_mounts {
        name       = "firebase-credentials"
        mount_path = "/secrets"
      }

      ports {
        container_port = 8080
      }

      startup_probe {
        http_get { path = "/healthz" }
        initial_delay_seconds = 5
        period_seconds        = 5
        failure_threshold     = 3
      }

      liveness_probe {
        http_get { path = "/healthz" }
        period_seconds    = 30
        failure_threshold = 3
      }
    }

    volumes {
      name = "firebase-credentials"
      secret {
        secret = google_secret_manager_secret.firebase_credentials.secret_id
        items {
          version = "latest"
          path    = "serviceAccountKey.json"
          mode    = 0444
        }
      }
    }
  }

  depends_on = [
    google_project_service.apis,
    google_vpc_access_connector.main,
  ]
}

# ── go-suisho-shogi-game（WebSocket + AI サーバー）───────────────────────────────
resource "google_cloud_run_v2_service" "game" {
  name     = "go-suisho-shogi-game"
  location = var.region

  template {
    service_account = google_service_account.cloud_run.email

    scaling {
      min_instance_count = 1   # WebSocket維持のため最低1インスタンス常時起動
      max_instance_count = 20
    }

    vpc_access {
      connector = google_vpc_access_connector.main.id
      egress    = "PRIVATE_RANGES_ONLY"
    }

    # セッションアフィニティ: 同一対局のWebSocket接続を同一インスタンスへ
    session_affinity = true

    containers {
      image = local.image_game

      resources {
        limits = {
          cpu    = "4"     # 水匠エンジンのマルチスレッド処理用
          memory = "8Gi"   # 水匠 Hash 4GB + バッファ
        }
        cpu_idle          = false  # 対局中は常時CPUを確保
        startup_cpu_boost = true
      }

      env {
        name  = "ENV"
        value = var.env
      }
      env {
        name  = "GCP_PROJECT_ID"
        value = var.project_id
      }
      env {
        name  = "ENGINE_PATH"
        value = "/app/engine/YaneuraOu"
      }
      env {
        name  = "ENGINE_EVAL_DIR"
        value = "/app/engine/eval"
      }
      env {
        name  = "ENGINE_HASH_MB"
        value = "4096"
      }
      env {
        name  = "ENGINE_THREADS"
        value = "2"
      }

      env {
        name = "DATABASE_DSN"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.db_dsn.secret_id
            version = "latest"
          }
        }
      }

      volume_mounts {
        name       = "firebase-credentials"
        mount_path = "/secrets"
      }

      ports {
        container_port = 8080
      }

      startup_probe {
        http_get { path = "/healthz" }
        initial_delay_seconds = 10
        period_seconds        = 10
        failure_threshold     = 5
      }

      liveness_probe {
        http_get { path = "/healthz" }
        period_seconds    = 30
        failure_threshold = 3
      }
    }

    volumes {
      name = "firebase-credentials"
      secret {
        secret = google_secret_manager_secret.firebase_credentials.secret_id
        items {
          version = "latest"
          path    = "serviceAccountKey.json"
          mode    = 0444
        }
      }
    }
  }

  depends_on = [
    google_project_service.apis,
    google_vpc_access_connector.main,
  ]
}

# ── Cloud Run への一般公開アクセス許可 ────────────────────────────────────
# （Load Balancer 経由でのみアクセスを想定。本番では LB + Cloud Armor で制限）
resource "google_cloud_run_v2_service_iam_member" "api_public" {
  location = google_cloud_run_v2_service.api.location
  name     = google_cloud_run_v2_service.api.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}

resource "google_cloud_run_v2_service_iam_member" "game_public" {
  location = google_cloud_run_v2_service.game.location
  name     = google_cloud_run_v2_service.game.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}

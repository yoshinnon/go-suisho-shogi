output "cloud_sql_private_ip" {
  description = "Cloud SQL インスタンスのプライベートIP"
  value       = google_sql_database_instance.main.private_ip_address
  sensitive   = true
}

output "api_server_url" {
  description = "go-suisho-shogi-api の Cloud Run URL"
  value       = google_cloud_run_v2_service.api.uri
}

output "game_server_url" {
  description = "go-suisho-shogi-game の Cloud Run URL"
  value       = google_cloud_run_v2_service.game.uri
}

output "artifact_registry_repo" {
  description = "Artifact Registry リポジトリ URI"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/shogi"
}

output "assets_bucket_name" {
  description = "アセット用 GCS バケット名"
  value       = google_storage_bucket.assets.name
}

output "test_reports_bucket_name" {
  description = "テストレポート用 GCS バケット名"
  value       = google_storage_bucket.test_reports.name
}

output "vpc_connector_id" {
  description = "Serverless VPC Access コネクタ ID"
  value       = google_vpc_access_connector.main.id
}

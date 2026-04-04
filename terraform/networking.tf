# VPC ネットワーク
resource "google_compute_network" "main" {
  name                    = "go-suisho-shogi-vpc"
  auto_create_subnetworks = false
  depends_on              = [google_project_service.apis]
}

# サブネット（Cloud Run → Cloud SQL のプライベート通信用）
resource "google_compute_subnetwork" "main" {
  name          = "go-suisho-shogi-subnet"
  ip_cidr_range = "10.0.0.0/24"
  region        = var.region
  network       = google_compute_network.main.id

  private_ip_google_access = true
}

# Cloud Run → VPC へのサーバーレスコネクタ
resource "google_vpc_access_connector" "main" {
  name          = "go-suisho-shogi-connector"
  region        = var.region
  network       = google_compute_network.main.name
  ip_cidr_range = "10.8.0.0/28"
  min_instances = 2
  max_instances = 10

  depends_on = [google_project_service.apis]
}

# Cloud SQL 用プライベートIPアドレス範囲
resource "google_compute_global_address" "private_ip_range" {
  name          = "go-suisho-shogi-sql-private-ip"
  purpose       = "VPC_PEERING"
  address_type  = "INTERNAL"
  prefix_length = 16
  network       = google_compute_network.main.id
}

# VPC ピアリング（Cloud SQL プライベートIP用）
resource "google_service_networking_connection" "private_vpc_connection" {
  network                 = google_compute_network.main.id
  service                 = "servicenetworking.googleapis.com"
  reserved_peering_ranges = [google_compute_global_address.private_ip_range.name]

  depends_on = [google_project_service.apis]
}

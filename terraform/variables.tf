variable "project_id" {
  description = "GCP プロジェクトID"
  type        = string
}

variable "region" {
  description = "GCPリージョン"
  type        = string
  default     = "asia-northeast1"
}

variable "zone" {
  description = "GCPゾーン"
  type        = string
  default     = "asia-northeast1-a"
}

variable "env" {
  description = "環境名 (prod / staging)"
  type        = string
  default     = "prod"
}

variable "db_password" {
  description = "Cloud SQL の DBパスワード（Secret Manager で管理）"
  type        = string
  sensitive   = true
}

variable "firebase_project_id" {
  description = "Firebase プロジェクトID（GCPプロジェクトIDと同一）"
  type        = string
}

variable "api_image" {
  description = "go-suisho-shogi-api の Dockerイメージ URI"
  type        = string
  default     = ""
}

variable "game_image" {
  description = "go-suisho-shogi-game の Dockerイメージ URI"
  type        = string
  default     = ""
}

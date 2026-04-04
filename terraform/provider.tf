terraform {
  required_version = ">= 1.7.0"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
    google-beta = {
      source  = "hashicorp/google-beta"
      version = "~> 5.0"
    }
  }

  # Terraform のステートを GCS で管理
  # 初回のみ: gsutil mb gs://${PROJECT_ID}-tfstate でバケット作成が必要
  backend "gcs" {
    bucket = "YOUR_PROJECT_ID-tfstate" # ← 実際のプロジェクトIDに変更
    prefix = "go-suisho-shogi/prod"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

provider "google-beta" {
  project = var.project_id
  region  = var.region
}

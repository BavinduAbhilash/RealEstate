variable "project_id" {
  type = string
}

variable "region" {
  type    = string
  default = "asia-south1"
}

variable "db_tier" {
  type    = string
  default = "db-custom-2-7680"
}

locals {
  service_databases = [
    "user_service",
    "listing_service",
    "media_service",
    "tour_service",
    "reconstruction_service",
    "walking_point_service",
    "ai_metadata_service",
    "search_service",
    "lead_service",
    "payment_service",
    "verification_service",
    "notification_service",
    "admin_service",
    "analytics_service",
    "document_service",
    "billing_service"
  ]
}

resource "google_sql_database_instance" "realestate_mvp" {
  name             = "realestate-mvp-postgres"
  database_version = "POSTGRES_16"
  region           = var.region

  settings {
    tier              = var.db_tier
    availability_type = "ZONAL"
    disk_autoresize   = true
    backup_configuration {
      enabled                        = true
      point_in_time_recovery_enabled = true
    }
  }
}

resource "google_sql_database" "service_databases" {
  for_each = toset(local.service_databases)
  name     = each.value
  instance = google_sql_database_instance.realestate_mvp.name
}


resource "google_storage_bucket" "private_uploads" {
  name                        = "${var.project_id}-realestate-private"
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
}

resource "google_storage_bucket" "public_assets" {
  name                        = "${var.project_id}-realestate-public"
  location                    = var.region
  uniform_bucket_level_access = true
}


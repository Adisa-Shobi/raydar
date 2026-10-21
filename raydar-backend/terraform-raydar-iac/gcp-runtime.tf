# --- Runtime Service Account & Secrets for Compute Engine VM ---

locals {
  service_name   = "${var.app_name}-${var.environment}"
  runtime_member = "serviceAccount:${google_service_account.runtime.email}"
}

# --- Secrets: fetched securely during CI deployment and written to root-only files ---
resource "google_secret_manager_secret" "doppler" {
  secret_id = "${var.app_name}-doppler-token"
  replication {
    auto {}
  }
  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_version" "doppler" {
  secret      = google_secret_manager_secret.doppler.id
  secret_data = var.doppler_token
}

resource "google_secret_manager_secret_iam_member" "runtime_doppler" {
  secret_id = google_secret_manager_secret.doppler.id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.runtime_member
}

# Runtime service account attached to the Compute Engine VM.
resource "google_service_account" "runtime" {
  account_id   = "${var.app_name}-run"
  display_name = "raydar-api VM runtime"

  depends_on = [google_project_service.apis]
}

# Custom service accounts don't inherit logWriter by default -- without this,
# container stdout/stderr never reaches Cloud Logging.
resource "google_project_iam_member" "runtime_log_writer" {
  project = var.gcp_project_id
  role    = "roles/logging.logWriter"
  member  = local.runtime_member

  depends_on = [google_project_service.apis]
}



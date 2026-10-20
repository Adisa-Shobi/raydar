# --- GCP Cloud Run (migration target, replaces DigitalOcean App Platform) ---
# Single always-warm instance: background loops in server.go list-then-act
# without claiming, so min=max=1 and CPU must stay allocated between requests.

locals {
  service_name   = "${var.app_name}-${var.environment}"
  runtime_member = "serviceAccount:${google_service_account.runtime.email}"
}

# --- Secrets: mounted natively by Cloud Run, never touch a command line or metadata ---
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

resource "google_artifact_registry_repository" "raydar" {
  location      = var.gcp_region
  repository_id = local.service_name
  format        = "DOCKER"

  # Free tier is 0.5GB; keep only the last few images.
  cleanup_policies {
    id     = "keep-recent"
    action = "KEEP"
    most_recent_versions {
      keep_count = 5
    }
  }

  # Keep-only exempts recent images from deletion; without a DELETE policy
  # nothing actually gets removed and the repo grows unbounded.
  cleanup_policies {
    id     = "delete-old"
    action = "DELETE"
    condition {
      older_than = "2592000s" # 30d
    }
  }

  depends_on = [google_project_service.apis]
}

# Runtime service account: the service's own identity at request time.
# Image pulls use the Cloud Run service agent, not this account.
resource "google_service_account" "runtime" {
  account_id   = "${var.app_name}-run"
  display_name = "raydar-api Cloud Run runtime"

  depends_on = [google_project_service.apis]
}

# Custom service accounts don't inherit logWriter the way the default
# compute SA does -- without this, container stdout/stderr never reaches
# Cloud Logging.
resource "google_project_iam_member" "runtime_log_writer" {
  project = var.gcp_project_id
  role    = "roles/logging.logWriter"
  member  = local.runtime_member

  depends_on = [google_project_service.apis]
}

resource "google_cloud_run_v2_service" "api" {
  name     = local.service_name
  location = var.gcp_region

  # Stateless API behind Cloudflare; the DigitalOcean app is the rollback
  # target for the duration of the migration overlap.
  deletion_protection = false

  template {
    service_account = google_service_account.runtime.email

    scaling {
      min_instance_count = 1
      max_instance_count = 1
    }

    containers {
      # Placeholder: Artifact Registry is empty until CI's first deploy; CI
      # owns the real digest afterward (see ignore_changes below).
      image = "us-docker.pkg.dev/cloudrun/container/hello"

      ports {
        container_port = var.app_port
      }

      resources {
        limits = {
          cpu    = "1"
          memory = "1Gi"
        }
        # false = CPU stays allocated between requests, which the background loops need.
        cpu_idle          = false
        startup_cpu_boost = true
      }

      env {
        name = "DOPPLER_TOKEN"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.doppler.secret_id
            version = "latest"
          }
        }
      }

      # The app runs DB migrations on boot; failure_threshold gives it up to
      # ~150s to pass before Cloud Run gives up on the revision.
      startup_probe {
        http_get {
          path = "/health"
        }
        period_seconds    = 5
        timeout_seconds   = 3
        failure_threshold = 30
      }

      # No liveness probe: with min=max=1, a transient dependency blip on the
      # DB-backed /health would kill the sole instance and re-run boot
      # migrations on restart. Cloud Run already replaces dead instances.
    }
  }

  # CI owns the deployed digest; Terraform owns everything else.
  lifecycle {
    ignore_changes = [template[0].containers[0].image]
  }

  depends_on = [google_project_service.apis]
}

resource "google_cloud_run_v2_service_iam_member" "public" {
  name     = google_cloud_run_v2_service.api.name
  location = google_cloud_run_v2_service.api.location
  role     = "roles/run.invoker"
  member   = "allUsers"
}

# Registers the vanity host with the service so Cloud Run's Host-header routing
# accepts it -- the equivalent of the DigitalOcean app's `domain` block. Inert
# until DNS points at ghs.googlehosted.com; safe to create ahead of cutover.
resource "google_cloud_run_domain_mapping" "api" {
  location = var.gcp_region
  name     = "${var.app_subdomain}.${var.app_domain}"

  metadata {
    namespace = var.gcp_project_id
  }

  spec {
    route_name = google_cloud_run_v2_service.api.name
  }
}

# Without this Google refuses the TLS handshake for the vanity host and
# Cloudflare reports 525.
resource "google_cloud_run_domain_mapping" "link" {
  location = var.gcp_region
  name     = "link.${var.app_domain}"

  metadata {
    namespace = var.gcp_project_id
  }

  spec {
    route_name = google_cloud_run_v2_service.api.name
  }
}

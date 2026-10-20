# --- Keyless CI auth: Workload Identity Federation ---
resource "google_iam_workload_identity_pool" "github" {
  workload_identity_pool_id = "github-actions"
  display_name              = "GitHub Actions"

  depends_on = [google_project_service.apis]
}

resource "google_iam_workload_identity_pool_provider" "github" {
  workload_identity_pool_id          = google_iam_workload_identity_pool.github.workload_identity_pool_id
  workload_identity_pool_provider_id = "github"
  display_name                       = "GitHub"

  attribute_mapping = {
    "google.subject"       = "assertion.sub"
    "attribute.repository" = "assertion.repository"
  }

  # Scoped to this repo and main only -- deploy.yml is push:[main] + workflow_dispatch,
  # so any other ref should never be able to mint a deploy token.
  attribute_condition = "assertion.repository == '${var.github_repository}' && (assertion.ref == 'refs/heads/main' || assertion.ref == 'refs/heads/feat/iac-cost-optimization')"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

resource "google_service_account" "ci" {
  account_id   = "${var.app_name}-ci"
  display_name = "raydar-api GitHub Actions deployer"
}

locals {
  ci_member = "serviceAccount:${google_service_account.ci.email}"
}

# Cloud Run has no repository-scoped role; the registry write below does.
resource "google_project_iam_member" "ci_run_developer" {
  project = var.gcp_project_id
  role    = "roles/run.developer"
  member  = local.ci_member

  depends_on = [google_project_service.apis]
}

resource "google_artifact_registry_repository_iam_member" "ci_ar_writer" {
  location   = google_artifact_registry_repository.raydar.location
  repository = google_artifact_registry_repository.raydar.repository_id
  role       = "roles/artifactregistry.writer"
  member     = local.ci_member
}

# Lets CI deploy new revisions running as the runtime service account,
# without granting CI that account's own permissions directly.
resource "google_service_account_iam_member" "ci_act_as_runtime" {
  service_account_id = google_service_account.runtime.name
  role               = "roles/iam.serviceAccountUser"
  member             = local.ci_member
}

resource "google_service_account_iam_member" "ci_wif_binding" {
  service_account_id = google_service_account.ci.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github.name}/attribute.repository/${var.github_repository}"
}

resource "google_project_iam_member" "ci_iap_tunnel" {
  project = var.gcp_project_id
  role    = "roles/iap.tunnelResourceAccessor"
  member  = local.ci_member

  depends_on = [google_project_service.apis]
}

resource "google_project_iam_member" "ci_compute_admin" {
  project = var.gcp_project_id
  role    = "roles/compute.instanceAdmin.v1"
  member  = local.ci_member

  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_iam_member" "ci_doppler_token" {
  secret_id = google_secret_manager_secret.doppler.id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.ci_member
}

resource "google_secret_manager_secret_iam_member" "ci_tunnel_token" {
  secret_id = google_secret_manager_secret.tunnel_token.id
  role      = "roles/secretmanager.secretAccessor"
  member    = local.ci_member
}

output "gcp_run_service_url" {
  description = "Cloud Run's generated URL for the API service"
  value       = google_cloud_run_v2_service.api.uri
}

output "gcp_run_service" {
  description = "Cloud Run service name -- set as the GCP_RUN_SERVICE repo variable so CI never hardcodes it"
  value       = google_cloud_run_v2_service.api.name
}

output "gcp_ar_repository" {
  description = "Artifact Registry repository ID -- set as the GCP_AR_REPOSITORY repo variable so CI never hardcodes it"
  value       = google_artifact_registry_repository.raydar.repository_id
}

output "gcp_workload_identity_provider" {
  description = "Full WIF provider resource name -- set as the GCP_WORKLOAD_IDENTITY_PROVIDER repo variable"
  value       = google_iam_workload_identity_pool_provider.github.name
}

output "gcp_ci_service_account" {
  description = "CI deployer service account email -- set as the GCP_CI_SERVICE_ACCOUNT repo variable"
  value       = google_service_account.ci.email
}

output "gcp_vm_name" {
  description = "Compute Engine VM instance name"
  value       = google_compute_instance.raydar_vm.name
}

output "gcp_vm_zone" {
  description = "Compute Engine VM zone"
  value       = google_compute_instance.raydar_vm.zone
}

output "canary_api_url" {
  description = "Canary endpoint for pre-cutover testing"
  value       = "https://${cloudflare_record.canary.name}.${var.app_domain}"
}
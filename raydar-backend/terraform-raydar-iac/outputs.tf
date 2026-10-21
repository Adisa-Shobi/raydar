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
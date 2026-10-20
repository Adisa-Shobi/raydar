# ==========================================
# INFRASTRUCTURE CREDENTIALS
# ==========================================
variable "cloudflare_api_token" {
  description = "Cloudflare API token"
  type        = string
  sensitive   = true
}

variable "gcp_project_id" {
  description = "GCP project ID resources are created in"
  type        = string
}

variable "cloudflare_zone_id" {
  description = "Cloudflare zone ID for raydarhq.com"
  type        = string
}

variable "doppler_token" {
  description = "Doppler service token for the production config"
  type        = string
  sensitive   = true
}

variable "doppler_api_token" {
  description = "Doppler API token with write access — used by Terraform to manage secrets"
  type        = string
  sensitive   = true
}

variable "doppler_project" {
  description = "Doppler project name"
  type        = string
  default     = "raydar-backend"
}

variable "doppler_config" {
  description = "Doppler config name (e.g. production)"
  type        = string
  default     = "prd_do"
}

# ==========================================
# PROJECT CONFIGURATION
# ==========================================
variable "app_name" {
  description = "Name for the application. Used to name resources."
  type        = string
  default     = "raydar-api"
}

variable "app_domain" {
  description = "Domain for the api service"
  type        = string
  default     = "raydarhq.com"
}

variable "app_subdomain" {
  description = "Domain for the api service"
  type        = string
  default     = "api"
}

variable "environment" {
  description = "Deployment environment: development, staging, or production"
  type        = string
  default     = "production"

  validation {
    condition     = contains(["development", "staging", "production"], var.environment)
    error_message = "environment must be one of: development, staging, production"
  }
}

variable "app_port" {
  description = "The port your Go app listens on inside the container"
  type        = number
  default     = 8080
}

variable "ml_worker_url" {
  description = "Modal deployment URL for ml-worker (from `modal deploy` output, e.g. https://<workspace>--raydar-ml-worker-mlworker-serve.modal.run)"
  type        = string
  validation {
    condition     = startswith(var.ml_worker_url, "https://")
    error_message = "ml_worker_url must be https:// -- the ML_WORKER_SECRET_TOKEN is sent as a plain header over this URL."
  }
}

# ==========================================
# GCP (migration target)
# ==========================================
variable "gcp_region" {
  description = "GCP region for Cloud Run and Artifact Registry"
  type        = string
  default     = "europe-west1"
}

variable "gcp_billing_account_id" {
  description = "GCP billing account ID (for the budget alert)"
  type        = string
}

variable "github_repository" {
  description = "GitHub repo allowed to assume the CI identity, as \"owner/repo\""
  type        = string
  default     = "Adisa-Shobi/raydar"
}

variable "budget_alert_email" {
  description = "Email address for the GCP budget alert"
  type        = string
}

variable "gcp_vm_region" {
  description = "GCP region for the free-tier e2-micro VM"
  type        = string
  default     = "us-central1"
  validation {
    condition     = contains(["us-central1", "us-west1", "us-east1"], var.gcp_vm_region)
    error_message = "gcp_vm_region must be an eligible Always Free tier region: us-central1, us-west1, or us-east1."
  }
}

variable "gcp_vm_zone" {
  description = "GCP zone for the free-tier e2-micro VM"
  type        = string
  default     = "us-central1-a"
}

variable "gcp_vm_machine_type" {
  description = "Compute Engine machine type (e2-micro for Always Free tier)"
  type        = string
  default     = "e2-micro"
}

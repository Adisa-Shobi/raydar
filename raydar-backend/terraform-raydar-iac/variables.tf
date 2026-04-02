# ==========================================
# INFRASTRUCTURE CREDENTIALS
# ==========================================
variable "do_token" {
  description = "DigitalOcean personal access token"
  type        = string
  sensitive   = true
}

variable "cloudflare_api_token" {
  description = "Cloudflare API token"
  type        = string
  sensitive   = true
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

variable "region" {
  description = "DigitalOcean region slug"
  type        = string
  default     = "fra1"
}

variable "droplet_size" {
  description = "Droplet size slug"
  type        = string
  default     = "s-1vcpu-1gb"
}

variable "registry_tier" {
  description = "Container registry subscription tier"
  type        = string
  default     = "starter"

  validation {
    condition     = contains(["starter", "basic", "professional"], var.registry_tier)
    error_message = "registry_tier must be one of: starter, basic, professional"
  }
}

variable "enable_monitoring" {
  description = "Enable DigitalOcean monitoring agent on the droplet"
  type        = bool
  default     = true
}

variable "allowed_ssh_ips" {
  description = "List of IPs/CIDRs allowed to SSH into the droplet"
  type        = list(string)
  default     = ["0.0.0.0/0", "::/0"]
}

variable "app_port" {
  description = "The port your Go app listens on inside the container"
  type        = number
  default     = 8080
}

# ==========================================
# INFRASTRUCTURE SECRETS
# ==========================================
variable "ssh_public_key" {
  description = "SSH public key for droplet access"
  type        = string
}
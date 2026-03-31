# ==========================================
# INFRASTRUCTURE CREDENTIALS
# ==========================================
variable "do_token" {
  description = "DigitalOcean personal access token"
  type        = string
  sensitive   = true
}

variable "cloudflare_api_token" {
  description = "Cloudflare API Token"
  type        = string
  sensitive   = true
}

variable "cloudflare_zone_id" {
  description = "Cloudflare Zone ID for raydarhq.com"
  type        = string
}

# ==========================================
# PROJECT CONFIGURATION
# ==========================================
variable "app_name" {
  description = "Name for the application. Used to name resources."
  type        = string
  default     = "raydar-api"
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
  default     = "s-1vcpu-1gb" # The $6/mo tier
}

variable "registry_tier" {
  description = "Container registry subscription tier"
  type        = string
  default     = "starter" # The free tier

  validation {
    condition     = contains(["starter", "basic", "professional"], var.registry_tier)
    error_message = "registry_tier must be one of: starter, basic, professional"
  }
}

variable "enable_monitoring" {
  description = "Enable DigitalOcean monitoring agent on the Droplet"
  type        = bool
  default     = true
}

variable "allowed_ssh_ips" {
  description = "List of IPs/CIDRs allowed to SSH into the Droplet."
  type        = list(string)
  default     = ["0.0.0.0/0", "::/0"]
}

variable "ssh_public_key_path" {
  description = "Path to your SSH public key file"
  type        = string
  default     = "~/.ssh/id_rsa.pub"
}

variable "app_port" {
  description = "The port your Go app listens on inside the container"
  type        = number
  default     = 8080
}

variable "container_image_tag" {
  description = "Docker image tag to deploy"
  type        = string
  default     = "latest"
}

# ==========================================
# APPLICATION SECRETS (From .envrc)
# ==========================================
variable "local_fcm_file_path" { 
  description = "Absolute path on your local machine to the Firebase JSON credentials"
  type        = string 
}

variable "auth_google_client_id" { 
  type = string 
}

variable "auth_google_client_secret" { 
  type      = string
  sensitive = true 
}

variable "auth_jwt_private_key" { 
  type      = string
  sensitive = true 
}

variable "auth_jwt_public_key" { 
  type = string 
}

variable "auth_password_pepper" { 
  type      = string
  sensitive = true 
}

variable "base_url" { 
  type = string 
}

variable "database_url" { 
  type      = string
  sensitive = true 
}

variable "gmail_pubsub_topic" { 
  type = string 
}

variable "oauth_encryption_key" { 
  type      = string
  sensitive = true 
}

variable "openexchangerates_app_id" { 
  type      = string
  sensitive = true 
}

variable "redis_url" { 
  type      = string
  sensitive = true 
}

variable "resend_api_key" { 
  type      = string
  sensitive = true 
}

variable "resend_from_address" { 
  type = string 
}
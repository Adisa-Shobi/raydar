# --- REGISTRY & SSH KEY ---
resource "digitalocean_container_registry" "raydar" {
  name                   = "${var.app_name}-registry"
  subscription_tier_slug = var.registry_tier
}

resource "digitalocean_ssh_key" "default" {
  name       = "${var.app_name}-ssh-key-${var.environment}"
  public_key = var.ssh_public_key 
}

# --- RESERVED IP ---
resource "digitalocean_reserved_ip" "raydar_ip" {
  region = var.region 
}

# --- THE DROPLET ---
resource "digitalocean_droplet" "raydar_api" {
  image      = "ubuntu-24-04-x64"
  name       = "${var.app_name}-server-${var.environment}"
  region     = var.region
  size       = var.droplet_size
  monitoring = var.enable_monitoring
  ssh_keys   = [digitalocean_ssh_key.default.fingerprint]

  # Inject all variables into the cloud-init template
  user_data = templatefile("${path.module}/scripts/cloud-init.yaml", {
    app_name                  = var.app_name
    app_port                  = var.app_port
    registry_endpoint         = "registry.digitalocean.com/${var.app_name}-registry"
    image_tag                 = var.container_image_tag
    
    # Generates the Docker auth JSON using your DO Token
    docker_auth_config        = jsonencode({
      auths = {
        "registry.digitalocean.com" = {
          auth = base64encode("do-user:${var.do_token}")
        }
      }
    })
    
    # SQUASHES the local JSON file into a single-line string
    fcm_credentials_json      = jsonencode(jsondecode(var.local_fcm_file))
    
    # App Secrets
    auth_google_client_id     = var.auth_google_client_id
    auth_google_client_secret = var.auth_google_client_secret
    auth_jwt_private_key      = var.auth_jwt_private_key
    auth_jwt_public_key       = var.auth_jwt_public_key
    auth_password_pepper      = var.auth_password_pepper
    base_url                  = var.base_url
    database_url              = var.database_url
    gmail_pubsub_topic        = var.gmail_pubsub_topic
    oauth_encryption_key      = var.oauth_encryption_key
    openexchangerates_app_id  = var.openexchangerates_app_id
    redis_url                 = var.redis_url
    resend_api_key            = var.resend_api_key
    resend_from_address       = var.resend_from_address
    app_port                  = var.app_port
  })
}

# --- ATTACH IP ---
resource "digitalocean_reserved_ip_assignment" "raydar_assignment" {
  ip_address = digitalocean_reserved_ip.raydar_ip.ip_address
  droplet_id = digitalocean_droplet.raydar_api.id
}

# --- CLOUDFLARE DNS ---
resource "cloudflare_record" "api" {
  zone_id = var.cloudflare_zone_id
  name    = "api"
  content   = digitalocean_reserved_ip.raydar_ip.ip_address
  type    = "A"
  proxied = false 
}
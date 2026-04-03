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

  user_data = templatefile("${path.module}/scripts/cloud-init.yaml", {
    app_name              = var.app_name
    app_port              = var.app_port
    app_domain            = var.app_domain
    app_subdomain            = var.app_subdomain
    registry_endpoint     = "registry.digitalocean.com/${var.app_name}-registry"
    doppler_token         = var.doppler_token
    deploy_ssh_public_key = var.ssh_public_key

    docker_auth_config = jsonencode({
      auths = {
        "registry.digitalocean.com" = {
          auth = base64encode("do-registry:${var.do_registry_token}")
        }
      }
    })
  })

  depends_on = [digitalocean_container_registry.raydar]
}

# --- ATTACH RESERVED IP ---
resource "digitalocean_reserved_ip_assignment" "raydar_assignment" {
  ip_address = digitalocean_reserved_ip.raydar_ip.ip_address
  droplet_id = digitalocean_droplet.raydar_api.id
}

# --- CLOUDFLARE DNS ---
resource "cloudflare_record" "api" {
  zone_id = var.cloudflare_zone_id
  name    = var.app_subdomain
  content = digitalocean_reserved_ip.raydar_ip.ip_address
  type    = "A"
  proxied = true
  ttl     = 1
}
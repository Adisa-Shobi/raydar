# --- REGISTRY ---
resource "digitalocean_container_registry" "raydar" {
  name                   = "${var.app_name}-registry"
  subscription_tier_slug = var.registry_tier
}

resource "random_password" "cf_origin_token" {
  length  = 64
  special = false
}

# --- DIGITALOCEAN APP PLATFORM ---
resource "digitalocean_app" "raydar_api" {
  lifecycle {
    # CI pins the digest per deploy; registry and repository stay Terraform-managed.
    ignore_changes = [
      spec[0].service[0].image[0].tag,
      spec[0].service[0].image[0].digest,
    ]
  }

  spec {
    name   = "${var.app_name}-${var.environment}"
    region = var.region

    domain {
      name = "${var.app_subdomain}.${var.app_domain}"
    }

    service {
      name               = "api"
      http_port          = var.app_port
      instance_count     = 1
      instance_size_slug = var.app_instance_size

      log_destination {
        name = "betterstack-logs"
        logtail {
          token = var.logtail_token
        }
      }

      image {
        registry_type        = "GHCR"
        registry             = var.ghcr_owner
        repository           = var.ghcr_repository
        tag                  = "latest"
        registry_credentials = var.ghcr_credentials

        # Carried over from DOCR, where it was enabled. Omitting the block
        # leaves the old value in place, and DO rejects digest deploys while
        # it is on, so disable it explicitly.
        deploy_on_push {
          enabled = false
        }
      }

      health_check {
        http_path = "/health"
      }

      env {
        key   = "DOPPLER_TOKEN"
        value = var.doppler_token
        type  = "SECRET"
      }
    }

    ingress {
      rule {
        component {
          name = "api"
        }
        match {
          path {
            prefix = "/"
          }
        }
      }
    }
  }
}

resource "random_password" "ml_worker_token" {
  length  = 64
  special = false
}

resource "doppler_secret" "ml_worker_url" {
  project = var.doppler_project
  config  = var.doppler_config
  name    = "ML_WORKER_URL"
  value   = var.ml_worker_url
}

resource "doppler_secret" "ml_worker_secret_token" {
  project = var.doppler_project
  config  = var.doppler_config
  name    = "ML_WORKER_SECRET_TOKEN"
  value   = random_password.ml_worker_token.result
}

resource "doppler_secret" "cf_origin_token" {
  project = var.doppler_project
  config  = var.doppler_config
  name    = "CF_ORIGIN_TOKEN"
  value   = random_password.cf_origin_token.result
}

# --- CLOUDFLARE DNS ---
resource "cloudflare_record" "api" {
  zone_id = var.cloudflare_zone_id
  name    = var.app_subdomain
  content = replace(digitalocean_app.raydar_api.default_ingress, "https://", "")
  type    = "CNAME"
  proxied = true
  ttl     = 1
}

resource "cloudflare_ruleset" "origin_auth" {
  zone_id     = var.cloudflare_zone_id
  name        = "Origin Authentication"
  description = "Inject origin token header on forwarded requests"
  kind        = "zone"
  phase       = "http_request_late_transform"

  rules {
    ref         = "inject_origin_token"
    description = "Inject X-Raydar-Origin-Token"
    expression  = "(http.host eq \"${var.app_subdomain}.${var.app_domain}\")"
    enabled     = true
    action      = "rewrite"
    action_parameters {
      headers {
        name      = "X-Raydar-Origin-Token"
        operation = "set"
        value     = random_password.cf_origin_token.result
      }
    }
  }
}

# --- DATABASE ---
resource "random_password" "raydar_api_db_password" {
  length  = 32
  special = false
}

# raydar_api already exists (migration 000023); terraform import postgresql_role.raydar_api raydar_api before first apply.
resource "postgresql_role" "raydar_api" {
  name     = "raydar_api"
  login    = true
  password = random_password.raydar_api_db_password.result
}

resource "doppler_secret" "database_url" {
  # Force ordering -- avoids publishing a password the role rotation may not have applied yet.
  depends_on = [postgresql_role.raydar_api]

  project = var.doppler_project
  config  = var.doppler_config
  name    = "DATABASE_URL"
  value   = "postgresql://raydar_api.${var.supabase_project_ref}:${random_password.raydar_api_db_password.result}@${var.supabase_pooler_host}:5432/postgres?sslmode=require"
}
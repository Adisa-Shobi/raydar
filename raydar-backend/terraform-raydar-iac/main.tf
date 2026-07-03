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
  depends_on = [digitalocean_container_registry.raydar]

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
        registry_type = "DOCR"
        repository    = var.app_name
        tag           = "latest"

        deploy_on_push {
          enabled = true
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

    service {
      name               = "ml-worker"
      http_port          = 8763
      instance_count     = 1
      instance_size_slug = "apps-s-2vcpu-4gb" # ML inference requires more RAM

      log_destination {
        name = "betterstack-logs"
        logtail {
          token = var.logtail_token
        }
      }

      image {
        registry_type = "DOCR"
        repository    = "${var.app_name}-ml-worker"
        tag           = "latest"

        deploy_on_push {
          enabled = true
        }
      }

      health_check {
        http_path             = "/health"
        initial_delay_seconds = 120
        period_seconds        = 30
        timeout_seconds       = 10
        failure_threshold     = 5
      }

      env {
        key   = "ML_WORKER_SECRET_TOKEN"
        value = random_password.ml_worker_token.result
        type  = "SECRET"
      }
      env {
        key   = "GLINER_MODEL"
        value = "fastino/gliner2-base-v1"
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
      rule {
        component {
          name                 = "ml-worker"
          preserve_path_prefix = false
        }
        match {
          path {
            prefix = "/ml"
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
  value   = "http://ml-worker:8763"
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
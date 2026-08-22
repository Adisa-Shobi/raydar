terraform {
  required_version = ">= 1.0.0"

  cloud {
    organization = "Raydar"
    workspaces {
      name = "raydar-api"
    }
  }

  required_providers {
    digitalocean = {
      source  = "digitalocean/digitalocean"
      version = "~> 2.0"
    }
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "~> 4.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
    doppler = {
      source  = "DopplerHQ/doppler"
      version = "~> 1.0"
    }
    postgresql = {
      source  = "cyrilgdn/postgresql"
      version = "~> 1.25"
    }
  }
}

provider "digitalocean" {
  token = var.do_token
}

provider "cloudflare" {
  api_token = var.cloudflare_api_token
}

provider "doppler" {
  doppler_token = var.doppler_api_token
}

# Session pooler (IPv4, same as the app) — pooler usernames need the project-ref suffix.
provider "postgresql" {
  host      = var.supabase_pooler_host
  port      = 5432
  username  = "postgres.${var.supabase_project_ref}"
  password  = var.supabase_db_owner_password
  database  = "postgres"
  sslmode   = "require"
  superuser = false
}
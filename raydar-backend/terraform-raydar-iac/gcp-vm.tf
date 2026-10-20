data "cloudflare_zone" "current" {
  zone_id = var.cloudflare_zone_id
}

resource "random_id" "tunnel_secret" {
  byte_length = 35
}

resource "cloudflare_tunnel" "raydar_tunnel" {
  account_id = data.cloudflare_zone.current.account_id
  name       = "${var.app_name}-${var.environment}"
  secret     = random_id.tunnel_secret.b64_std
}

resource "cloudflare_tunnel_config" "raydar_tunnel_config" {
  account_id = data.cloudflare_zone.current.account_id
  tunnel_id  = cloudflare_tunnel.raydar_tunnel.id

  config {
    ingress_rule {
      hostname = "canary-api.${var.app_domain}"
      service  = "http://raydar-api:8080"
    }
    ingress_rule {
      hostname = "${var.app_subdomain}.${var.app_domain}"
      service  = "http://raydar-api:8080"
    }
    ingress_rule {
      hostname = "link.${var.app_domain}"
      service  = "http://raydar-api:8080"
    }
    ingress_rule {
      service = "http_status:404"
    }
  }
}

resource "cloudflare_record" "canary" {
  zone_id = var.cloudflare_zone_id
  name    = "canary-api"
  content = "${cloudflare_tunnel.raydar_tunnel.id}.cfargotunnel.com"
  type    = "CNAME"
  proxied = true
  ttl     = 1
}

resource "google_secret_manager_secret" "tunnel_token" {
  secret_id = "${var.app_name}-tunnel-token"
  replication {
    auto {}
  }
  depends_on = [google_project_service.apis]
}

resource "google_secret_manager_secret_version" "tunnel_token" {
  secret      = google_secret_manager_secret.tunnel_token.id
  secret_data = cloudflare_tunnel.raydar_tunnel.tunnel_token
}

resource "google_compute_network" "raydar_vpc" {
  name                    = "${var.app_name}-vpc"
  auto_create_subnetworks = false
  depends_on              = [google_project_service.apis]
}

resource "google_compute_subnetwork" "raydar_subnet" {
  name          = "${var.app_name}-subnet-${var.gcp_vm_region}"
  ip_cidr_range = "10.0.0.0/24"
  region        = var.gcp_vm_region
  network       = google_compute_network.raydar_vpc.id
}

resource "google_compute_firewall" "allow_iap_ssh" {
  name    = "${var.app_name}-allow-iap-ssh"
  network = google_compute_network.raydar_vpc.name

  allow {
    protocol = "tcp"
    ports    = ["22"]
  }

  source_ranges = ["35.235.240.0/20"]
  target_tags   = ["raydar-api-vm"]
}

resource "google_compute_instance" "raydar_vm" {
  name         = "${var.app_name}-vm"
  machine_type = var.gcp_vm_machine_type
  zone         = var.gcp_vm_zone
  tags         = ["raydar-api-vm"]

  boot_disk {
    initialize_params {
      image = "cos-cloud/cos-stable"
      size  = 30
      type  = "pd-standard"
    }
  }

  shielded_instance_config {
    enable_secure_boot          = true
    enable_vtpm                 = true
    enable_integrity_monitoring = true
  }

  network_interface {
    network    = google_compute_network.raydar_vpc.id
    subnetwork = google_compute_subnetwork.raydar_subnet.id
    access_config {
      network_tier = "STANDARD"
    }
  }

  service_account {
    email  = google_service_account.runtime.email
    scopes = ["cloud-platform"]
  }

  metadata = {
    user-data = <<-CLOUDCONFIG
      #cloud-config

      write_files:
        - path: /etc/sysctl.d/99-swap.conf
          permissions: '0644'
          content: |
            vm.disk_based_swap=1

        - path: /etc/systemd/system/create-network.service
          permissions: '0644'
          content: |
            [Unit]
            Description=Create Docker Bridge Network
            After=docker.service
            Requires=docker.service

            [Service]
            Type=oneshot
            RemainAfterExit=yes
            ExecStart=-/usr/bin/docker network create raydar-net

            [Install]
            WantedBy=multi-user.target

        - path: /etc/systemd/system/imds-block.service
          permissions: '0644'
          content: |
            [Unit]
            Description=Block Container SSRF to GCP Metadata Server
            After=docker.service
            Requires=docker.service

            [Service]
            Type=oneshot
            RemainAfterExit=yes
            ExecStart=/bin/sh -c '/sbin/iptables -C DOCKER-USER -d 169.254.169.254 -p tcp --dport 80 -j DROP 2>/dev/null || /sbin/iptables -I DOCKER-USER -d 169.254.169.254 -p tcp --dport 80 -j DROP'

            [Install]
            WantedBy=multi-user.target

        - path: /etc/systemd/system/cloudflared.service
          permissions: '0644'
          content: |
            [Unit]
            Description=Cloudflare Tunnel Daemon
            After=docker.service create-network.service
            Requires=docker.service create-network.service
            ConditionPathExists=/var/lib/raydar/tunnel.env

            [Service]
            Type=simple
            EnvironmentFile=/var/lib/raydar/tunnel.env
            ExecStartPre=-/usr/bin/docker rm -f cloudflared
            ExecStart=/usr/bin/docker run --rm --name cloudflared \
              --network=raydar-net \
              cloudflare/cloudflared:latest tunnel --no-autoupdate run --token $${TUNNEL_TOKEN}
            ExecStop=/usr/bin/docker stop -t 10 cloudflared
            Restart=always
            RestartSec=5s

            [Install]
            WantedBy=multi-user.target

        - path: /etc/systemd/system/raydar-api.service
          permissions: '0644'
          content: |
            [Unit]
            Description=Raydar API Container
            After=docker.service create-network.service imds-block.service
            Requires=docker.service create-network.service imds-block.service
            ConditionPathExists=/var/lib/raydar/api.env
            ConditionPathExists=/var/lib/raydar/image.env

            [Service]
            Type=simple
            TimeoutStopSec=45
            EnvironmentFile=/var/lib/raydar/image.env
            ExecStartPre=-/usr/bin/docker rm -f raydar-api
            ExecStart=/usr/bin/docker run --rm --name raydar-api \
              --network=raydar-net \
              --env-file=/var/lib/raydar/api.env \
              -e GOMEMLIMIT=700MiB \
              --memory=800m \
              --memory-swap=1600m \
              $${IMAGE}
            ExecStop=/usr/bin/docker stop -t 30 raydar-api
            Restart=always
            RestartSec=5s

            [Install]
            WantedBy=multi-user.target

      runcmd:
        - sysctl vm.disk_based_swap=1
        - |
          if [ ! -f /var/lib/swapfile ]; then
            dd if=/dev/zero of=/var/lib/swapfile bs=1M count=1024
            chmod 600 /var/lib/swapfile
            mkswap /var/lib/swapfile
          fi
        - swapon /var/lib/swapfile
        - mkdir -p /var/lib/raydar
        - systemctl daemon-reload
        - systemctl enable --now create-network.service
        - systemctl enable --now imds-block.service
        - systemctl enable cloudflared.service
        - systemctl enable raydar-api.service
    CLOUDCONFIG
  }

  depends_on = [google_project_service.apis]
}

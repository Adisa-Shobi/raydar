<div align="center">

<a href="https://raydarhq.com">
  <img src="raydar-landing/public/opengraph-image.png" alt="Raydar — Every transaction. Every currency. One app." width="100%" />
</a>

<br />

[![License: All Rights Reserved](https://img.shields.io/badge/License-All%20Rights%20Reserved-555555.svg?style=flat-square)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go&logoColor=white)
![Flutter](https://img.shields.io/badge/Flutter-iOS%20%26%20Android-02569B?style=flat-square&logo=flutter&logoColor=white)
![Python](https://img.shields.io/badge/Python-3.12%20FastAPI-3776AB?style=flat-square&logo=python&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-15%2F16-000000?style=flat-square&logo=nextdotjs&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16%20RLS-4169E1?style=flat-square&logo=postgresql&logoColor=white)
![Terraform](https://img.shields.io/badge/Terraform-GCP%20%2B%20Cloudflare-7B42BC?style=flat-square&logo=terraform&logoColor=white)

<p>
  <strong>Automated personal expense tracking from email receipts — no bank credentials or bank linking required.</strong>
</p>

<p>
  <a href="https://raydarhq.com">Website</a> •
  <a href="#getting-started">Quick Start</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#repository-structure">Repo Structure</a> •
  <a href="#documentation">Docs</a> •
  <a href="SECURITY.md">Security</a>
</p>

</div>

| | |
| :--- | :--- |
| **What it does** | Parses bank & payment receipt emails via Gmail OAuth + Pub/Sub into a multi-currency spending dashboard |
| **Platforms** | iOS & Android (`raydar_mobile`), Web Admin (`raydar-admin`), Marketing Site (`raydar-landing`) |
| **Core Stack** | Go (Fiber + Asynq), Flutter (Cubit), Python (FastAPI + GLiNER2), Next.js, PostgreSQL (RLS), Redis |
| **Website** | [raydarhq.com](https://raydarhq.com) |
| **License** | [All Rights Reserved](LICENSE) |

---

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
  - [Tech Stack](#tech-stack)
- [Repository Structure](#repository-structure)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [1. Backend API](#1-backend-api)
  - [2. ML Worker](#2-ml-worker)
  - [3. Mobile App](#3-mobile-app)
  - [4. Admin Portal](#4-admin-portal)
  - [5. Landing Page](#5-landing-page)
- [Testing & Code Quality](#testing--code-quality)
- [Infrastructure & Deployment](#infrastructure--deployment)
- [Documentation](#documentation)
- [Security](#security)
- [License](#license)

---

## Overview

Raydar tracks digital and cash spending across multiple accounts and currencies without requiring bank credentials or Open Banking aggregators. Instead of connecting to financial institutions directly, Raydar listens for transaction alert emails via OAuth (Gmail + Google Cloud Pub/Sub), parses amounts, merchants, currencies, and categories using a hybrid template + ML pipeline, and consolidates everything into a unified mobile dashboard.

<p align="center">
  <img src="raydar-landing/public/screenshots/dashboard.webp" alt="Spending Dashboard" width="22%" />
  &nbsp;
  <img src="raydar-landing/public/screenshots/scan.webp" alt="Inbox Scan" width="22%" />
  &nbsp;
  <img src="raydar-landing/public/screenshots/inbox.webp" alt="Review Queue" width="22%" />
  &nbsp;
  <img src="raydar-landing/public/screenshots/templates.webp" alt="Bank Templates" width="22%" />
</p>

## Features

- **Zero Bank Sync:** Captures transactions from bank and payment receipt emails using scoped Gmail OAuth and push webhooks.
- **Hybrid Parsing & PII Redaction:** Combines deterministic bank templates with a GLiNER2 ML extraction service (`ml-worker`) and hybrid PII redaction for community-submitted bank templates.
- **Multi-Currency Consolidation:** Converts foreign-currency spending into your base currency using cached exchange rates while preserving original transaction amounts.
- **Budgets, Pace & Alerts:** Tracks spending pace against baselines, sends push notifications via FCM, and delivers weekly briefs and transactional emails.
- **Quick Manual Logging:** Native iOS App Intents, Control Center widgets, and Shortcuts support for fast cash/offline expense entry.
- **Transaction Review Queue:** Surfaces uncertain extractions for quick confirmation or correction.
- **Defense-in-Depth Security:** PostgreSQL Row-Level Security (RLS), AES-256 encrypted OAuth tokens, Argon2id + ES256 JWT authentication, Redis rate limiting, and Cloudflare Zero Trust Tunnel ingress.

---

## Architecture

```mermaid
flowchart LR
    Mobile["raydar_mobile<br/>(Flutter iOS / Android)"] -->|HTTPS| CF["Cloudflare Edge<br/>+ Origin Auth"]
    Admin["raydar-admin<br/>(Next.js / Cloudflare Workers)"] -->|HTTPS| CF
    Gmail["Gmail API<br/>(Cloud Pub/Sub Push)"] -->|OIDC Push| CF
    CF -->|Zero Trust Tunnel| API["raydar-backend<br/>(Go / Fiber + Asynq)"]
    API --> PG[("PostgreSQL 16<br/>(RLS Enabled)")]
    API --> Redis[("Redis 7<br/>(Queues & Rate Limits)")]
    API -->|X-Internal-Token| ML["ml-worker<br/>(FastAPI + GLiNER2 on Modal)"]
```

### Tech Stack

| Component | Stack | Purpose |
| :--- | :--- | :--- |
| **`raydar-backend`** | Go 1.25, Fiber, pgx, Asynq, PostgreSQL 16, Redis 7 | Core REST API, auth, email ingestion workers, billing, notifications, RLS migrations |
| **`raydar_mobile`** | Flutter (Dart 3.11), `flutter_bloc` (Cubit), `go_router`, Swift | Cross-platform iOS & Android app with native iOS App Intents and Control widgets |
| **`ml-worker`** | Python 3.12, FastAPI, GLiNER2, PyTorch CPU, Modal | Zero-shot transaction extraction and PII redaction microservice |
| **`raydar-admin`** | Next.js 16, React 19, Tailwind CSS 4, OpenNext, Cloudflare Workers | Internal portal for reviewing bank template submissions and parsing failures |
| **`raydar-landing`** | Next.js 15, React 19, TypeScript | Public product website (`raydarhq.com`) |
| **Infrastructure** | Terraform, GCP Compute Engine (COS), Cloudflare Tunnel, Doppler | Always-free GCP VM runtime, keyless GitHub Actions WIF deploys, secret management |

---

## Repository Structure

```text
raydar/
├── .github/
│   └── workflows/               # CI (backend, mobile, ml-worker, admin) & CD pipelines
├── docs/                        # Shared engineering docs & feature-flag registry
│   ├── feature-flags.md
│   ├── feature-flags.yaml       # Single source of truth synced across Go & Dart
│   └── log-spend-shortcut.md
├── ml-worker/                   # Python FastAPI + GLiNER2 extraction & PII redaction service
│   ├── app/                     # API routes, extractor, preprocessing, zero-trust auth
│   ├── scripts/                 # Model download utility
│   ├── tests/                   # Pytest suite
│   └── modal_app.py             # Modal serverless deployment definition
├── raydar-admin/                # Next.js + OpenNext admin dashboard (Cloudflare Workers)
│   ├── app/                     # App Router pages & BFF auth/proxy routes
│   ├── components/              # Admin UI components
│   └── wrangler.jsonc           # Cloudflare Workers config (prod & staging)
├── raydar-backend/              # Go API server, workers, and Terraform IaC
│   ├── cmd/api/                 # Service entrypoint
│   ├── docs/                    # Notification category schema
│   ├── internal/                # Domain, handlers, middleware, providers, repos, services, workers
│   ├── scripts/                 # GCP Pub/Sub & IAM setup scripts
│   ├── terraform-raydar-iac/    # Terraform config for GCP VM, WIF CI/CD, Cloudflare, Doppler
│   ├── tests/                   # Unit & build-tagged PostgreSQL integration tests
│   └── docker-compose.yaml      # Local Postgres, Redis, and Air hot-reload API
├── raydar-landing/              # Next.js public marketing site
│   ├── app/
│   ├── components/
│   └── public/
├── raydar_mobile/               # Flutter mobile app (dev / staging / production flavors)
│   ├── android/                 # Android Gradle project
│   ├── ios/                     # Xcode project, Fastlane, RaydarControls widget extension
│   ├── lib/                     # Core utilities & feature-first Cubit modules
│   ├── docs/                    # Mobile-specific engineering docs
│   └── test/                    # Unit, Cubit, and widget tests
├── .pre-commit-config.yaml      # Multi-language lint & typecheck hooks
├── CLAUDE.md                    # Project & coding-agent reference
├── LICENSE                      # All Rights Reserved
└── SECURITY.md                  # Vulnerability disclosure policy
```

---

## Getting Started

### Prerequisites

- **Backend:** [Go 1.25+](https://go.dev/), [Docker & Docker Compose](https://www.docker.com/)
- **ML Worker:** [Python 3.12+](https://www.python.org/), [uv](https://docs.astral.sh/uv/)
- **Mobile:** [Flutter SDK](https://docs.flutter.dev/get-started/install) (Dart `^3.11.3`), Xcode (iOS) / Android Studio (Android)
- **Web (`raydar-admin` / `raydar-landing`):** [Node.js LTS](https://nodejs.org/), [pnpm 9+](https://pnpm.io/)

### 1. Backend API

```bash
cd raydar-backend
cp .env.example .env
# Populate required secrets in .env (JWT keys, OAUTH_ENCRYPTION_KEY, etc.)

docker compose up --build
```

This starts PostgreSQL 16 (`localhost:5432`), Redis 7 (`localhost:6379`), and the Go API with Air hot-reload. Migrations can be applied automatically (`DATABASE_AUTO_MIGRATE=true`) or manually with `golang-migrate`.

### 2. ML Worker

```bash
cd ml-worker
uv sync --all-extras --dev
uv run python scripts/download_model.py
ML_WORKER_SECRET_TOKEN=local-dev-token make run
```

The FastAPI service listens on `http://localhost:8763`.

### 3. Mobile App

The Flutter app uses three build flavors (`dev`, `staging`, `production`), each wired to its own `--dart-define-from-file` config JSON via [`raydar_mobile/Makefile`](raydar_mobile/Makefile):

| Flavor | Env Config File | Run Target |
| :--- | :--- | :--- |
| `dev` | `env.json` | `make run` |
| `staging` | `env.staging.json` | `make run-staging` |
| `production` | `env.production.json` | `make run-production` |

```bash
cd raydar_mobile
cp env.example.json env.json            # or env.staging.json / env.production.json
# Populate BASE_URL and any optional SDK keys in the flavor's env file
# Run `flutterfire configure` locally to generate Firebase platform configs

flutter pub get
make run                                # dev flavor (env.json)
# make run-staging                      # staging flavor (env.staging.json)
# make run-production                   # production flavor (env.production.json)
```

See [`raydar_mobile/README.md`](raydar_mobile/README.md) for all `make` build, test, analyze, and TestFlight deploy targets.

### 4. Admin Portal

```bash
cd raydar-admin
cp .env.local.example .env.local
pnpm install --frozen-lockfile
pnpm dev
```

### 5. Landing Page

```bash
cd raydar-landing
pnpm install --frozen-lockfile
pnpm dev
```

---

## Testing & Code Quality

Each service has its own CI workflow and pre-commit hook defined in [`.pre-commit-config.yaml`](.pre-commit-config.yaml):

```bash
# Backend (unit tests + linter)
cd raydar-backend && go test -count=1 ./... && golangci-lint run

# Backend (PostgreSQL integration & RLS tests; requires migrated DATABASE_URL)
cd raydar-backend && go test -count=1 -tags=integration ./...

# Mobile (format, static analysis, tests)
cd raydar_mobile && dart format --set-exit-if-changed --line-length 80 . && make analyze && make test

# ML Worker (lint, format check, pytest)
cd ml-worker && uv run ruff check . && uv run ruff format --check . && ML_WORKER_SECRET_TOKEN=ci_test_token_secret PYTHONPATH=. uv run pytest tests/

# Admin Portal (Biome + TypeScript)
cd raydar-admin && pnpm exec biome check . && pnpm exec tsc --noEmit
```

---

## Infrastructure & Deployment

- **Backend API:** Deployed to a Google Cloud Compute Engine (Container-Optimized OS) VM behind a Cloudflare Zero Trust Tunnel with zero open public ports, keyless GitHub Actions Workload Identity Federation (WIF), and automated `/health` verification + rollback. See [`raydar-backend/terraform-raydar-iac/README.md`](raydar-backend/terraform-raydar-iac/README.md).
- **ML Worker:** Deployed as a memory-snapshotted serverless ASGI app on Modal via [`ml-worker/modal_app.py`](ml-worker/modal_app.py) and [`.github/workflows/deploy-ml-worker.yml`](.github/workflows/deploy-ml-worker.yml).
- **Admin Portal:** Deployed to Cloudflare Workers via OpenNext (`pnpm run deploy`).
- **Mobile iOS Releases:** Automated TestFlight builds for `staging` and `production` via Fastlane ([`raydar_mobile/ios/fastlane/Fastfile`](raydar_mobile/ios/fastlane/Fastfile)).

---

## Documentation

| Document | Description |
| :--- | :--- |
| [`docs/feature-flags.md`](docs/feature-flags.md) | GrowthBook feature-flag workflow and Go/Dart parity enforcement |
| [`docs/feature-flags.yaml`](docs/feature-flags.yaml) | Canonical feature-flag registry |
| [`docs/log-spend-shortcut.md`](docs/log-spend-shortcut.md) | Authoring per-flavor iOS Log Spend Shortcuts |
| [`raydar_mobile/README.md`](raydar_mobile/README.md) | Flutter mobile setup, flavors, and development guide |
| [`raydar_mobile/docs/conversion-triggers.md`](raydar_mobile/docs/conversion-triggers.md) | Adding paywall conversion triggers in the mobile client |
| [`raydar-backend/terraform-raydar-iac/README.md`](raydar-backend/terraform-raydar-iac/README.md) | GCP + Cloudflare Terraform infrastructure guide |
| [`raydar-backend/docs/notification-categories.yaml`](raydar-backend/docs/notification-categories.yaml) | Notification category definitions |

---

## Security

If you discover a security vulnerability in Raydar, please **do not** open a public GitHub issue. Follow the responsible disclosure process in [`SECURITY.md`](SECURITY.md).

## License

Copyright © 2026 Shobi Ola-Adisa. All rights reserved. This repository is publicly visible for transparency; see [`LICENSE`](LICENSE) for full terms.

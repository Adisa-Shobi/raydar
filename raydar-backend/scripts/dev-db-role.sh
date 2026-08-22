#!/usr/bin/env bash
set -euo pipefail

# Migration 000023 creates raydar_api with PASSWORD NULL (no working
# credential in git). Run this once against local dev after migrating up so
# raydar_api can actually log in; DATABASE_URL then points at raydar_api
# instead of the owner role. Never run this against staging/prod — ops sets
# the real password out-of-band via the secrets manager.

OWNER_URL="${OWNER_DATABASE_URL:-postgres://raydar:raydar_local@localhost:5432/raydar?sslmode=disable}"

psql "$OWNER_URL" -c "ALTER ROLE raydar_api PASSWORD 'raydar_api_local_only';"

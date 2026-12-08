# Raydar

Repository guidance for contributors and coding agents.

## Monorepo Layout

- `raydar-backend/` — Go (Fiber) REST API, background workers (Asynq), PostgreSQL + RLS migrations, Redis rate limiting/caching, and Terraform IaC (`terraform-raydar-iac/`).
- `raydar_mobile/` — Flutter (iOS & Android) client using `flutter_bloc` (Cubit), `go_router`, `get_it`, and native iOS App Intents / Control Center widgets. See `raydar_mobile/.claude/CLAUDE.md` for mobile-specific UI and testing conventions.
- `ml-worker/` — Python (FastAPI + GLiNER2) microservice deployed on Modal for zero-shot transaction extraction and PII redaction.
- `raydar-admin/` — Next.js + OpenNext (Cloudflare Workers) internal admin portal for reviewing bank template submissions and parsing failures.
- `raydar-landing/` — Next.js public marketing site (`raydarhq.com`).
- `docs/` — Engineering documentation (`feature-flags.md`, `feature-flags.yaml`, `log-spend-shortcut.md`).

## Build, Lint & Test Commands

### Backend (`raydar-backend/`)
```bash
go build ./...
go vet ./...
go test -count=1 ./...
go test -count=1 -tags=integration ./...   # requires PostgreSQL with migrations applied
golangci-lint run
```

### Mobile (`raydar_mobile/`)
```bash
flutter pub get
dart format --set-exit-if-changed --line-length 80 .
dart analyze --fatal-infos
flutter test
```

### ML Worker (`ml-worker/`)
```bash
uv sync --all-extras --dev
uv run ruff check .
uv run ruff format --check .
ML_WORKER_SECRET_TOKEN=ci_test_token_secret PYTHONPATH=. uv run pytest tests/
```

### Admin Portal (`raydar-admin/`)
```bash
pnpm install --frozen-lockfile
pnpm exec biome check .
pnpm exec tsc --noEmit
```

## Key Conventions

- **Feature flags:** `docs/feature-flags.yaml` is the single source of truth shared between `raydar-backend/internal/core/featureflags/flags.go` and `raydar_mobile/lib/core/feature_flags/flag.dart`. Parity is enforced by `TestFlagRegistryDrift`.
- **Database security:** Tenant tables use PostgreSQL Row-Level Security (RLS) migrations under `raydar-backend/internal/core/database/migrations/`.
- **Commits:** Use single-line Conventional Commits headers (e.g., `fix(auth): validate pubsub service account email`).
- **Pre-commit:** Install hooks from `.pre-commit-config.yaml` before opening PRs.

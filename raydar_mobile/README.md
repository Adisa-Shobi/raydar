# Raydar Mobile

Cross-platform Flutter application (iOS & Android) for Raydar — automated personal expense tracking without bank sync.

## Architecture

- **State management:** `flutter_bloc` (Cubit) scoped per feature screen
- **Routing:** `go_router` with deep link & OAuth callback handling
- **Dependency injection:** `get_it` (`lib/core/di/service_locator.dart`)
- **Networking:** `dio` with JWT refresh interceptors
- **Native iOS extensions:** Swift App Intents (`LogSpendIntent.swift`) and Control Center widget (`ios/RaydarControls/`)

```text
raydar_mobile/
├── android/           # Android project & flavor configuration
├── ios/               # Xcode project, Fastlane, and RaydarControls extension
├── lib/
│   ├── core/          # Auth storage, billing, conversion bus, DI, feature flags, networking, routing, theme, shared widgets
│   └── features/      # Feature modules (auth, budget, dashboard, lock, onboarding, plus, senders, settings, transaction_review, transactions, welcome)
├── docs/              # Mobile engineering docs (e.g., conversion-triggers.md)
└── test/              # Unit, Cubit, and widget tests mirroring lib/
```

## Local Setup

### 1. Install dependencies

```bash
flutter pub get
```

### 2. Environment variables (per flavor)

Each flavor reads its own gitignored `--dart-define-from-file` JSON config created from [`env.example.json`](env.example.json):

| Flavor | Config File | Run Target |
| :--- | :--- | :--- |
| `dev` | `env.json` | `make run` |
| `staging` | `env.staging.json` | `make run-staging` |
| `production` | `env.production.json` | `make run-production` |

```bash
cp env.example.json env.json             # dev
cp env.example.json env.staging.json     # staging
cp env.example.json env.production.json  # production
```

### 3. Firebase configuration

Firebase platform files (`android/app/src/*/google-services.json`, `ios/Runner/Firebase/*/GoogleService-Info.plist`) are gitignored. Configure them locally with FlutterFire:

```bash
dart pub global activate flutterfire_cli
flutterfire configure
```

## Running & Building

All flavor runs, builds, checks, and TestFlight deploys go through the [`Makefile`](Makefile):

```bash
# Run per flavor (loads env.json / env.staging.json / env.production.json)
make run
make run-staging
make run-production

# Build Android APKs per flavor
make build-android-dev
make build-android-staging
make build-android-production

# Build iOS IPAs per flavor
make build-ios-dev
make build-ios-staging
make build-ios-production

# Deploy to TestFlight via Fastlane (requires ASC_*/MATCH_* env vars)
make deploy-ios-staging
make deploy-ios-production
```

## Testing & Analysis

```bash
dart format --set-exit-if-changed --line-length 80 .
make analyze
make test
```

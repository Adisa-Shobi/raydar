# Feature flags

Raydar uses [GrowthBook](https://growthbook.io) for remote feature flags. The single source of truth is [`feature-flags.yaml`](./feature-flags.yaml). Both the Go backend and the Flutter mobile app expose constants that match every row in that file. A CI test enforces parity.

## Adding a new flag

1. **GrowthBook UI** — create the feature. Key in snake_case. Boolean. Default `false` unless this is a kill-switch (then default `true` so the safe state is "kill-switch on" when the SDK is unreachable).

2. **`docs/feature-flags.yaml`** — add a row:
   ```yaml
   - key: enable_my_feature
     default: false
     status: rollout
     owner: github-handle
     consumer_ticket: "#NNN"
     removal_target: "2026-12-01"
   ```

3. **Backend** — add a Go constant in `raydar-backend/internal/core/featureflags/flags.go`:
   ```go
   var FlagMyFeature = Flag{Key: "enable_my_feature", Default: false}
   ```

4. **Mobile** — add a Dart constant in `raydar_mobile/lib/core/feature_flags/flag.dart`:
   ```dart
   static const myFeature = Flag(key: 'enable_my_feature', defaultValue: false);
   ```

5. **Verify** — `go test ./internal/core/featureflags/...` will fail with a clear message if any of (2)/(3)/(4) drifts.

## Reading a flag — backend

```go
import "github.com/shobi/raydar-backend/internal/core/featureflags"

func (h *PaywallHandler) Show(c *fiber.Ctx) error {
    session := auth.SessionFrom(c)
    evalCtx := featureflags.EvalContext{
        UserHash:           session.UserHash,
        CountryOfResidence: session.User.CountryOfResidence,
        PlanTier:           session.PlanTier,
    }
    if h.ff.IsEnabled(c.Context(), featureflags.FlagPlusPaywall, evalCtx) {
        return c.Render("paywall", nil)
    }
    return c.SendStatus(fiber.StatusNotFound)
}
```

Build `EvalContext` from the authenticated session at the call site. A request-scoped helper can land alongside the first consumer if the boilerplate becomes annoying.

## Reading a flag — mobile

```dart
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';

class PaywallCubit extends Cubit<PaywallState> {
  PaywallCubit({required this.featureFlags}) : super(PaywallState.initial());
  final FeatureFlagsService featureFlags;

  void load() {
    if (!featureFlags.isEnabled(Flag.plusPaywall)) {
      emit(state.copyWith(visible: false));
      return;
    }
    // ... rest of paywall logic
  }
}
```

`FeatureFlagsService` auto-applies the last-set `EvalContext` (set after auth resolves). Pre-auth reads return the flag's registered default — that's correct for any pre-auth gated UI.

## Local override

For testing a flag locally without flipping it in the dev environment for everyone:

**Backend:**
```bash
FEATURE_FLAGS_OVERRIDE=enable_my_feature=true go run ./cmd/api
```

**Mobile:**
```bash
flutter run --flavor dev --dart-define-from-file=env.json --dart-define=FEATURE_FLAGS_OVERRIDE=enable_my_feature=true
```

Or use the debug screen at `/debug/feature-flags` (only available when `kDebugMode == true`) for per-flag toggles.

## Removing a flag

When a feature is fully launched and the gate is no longer needed:

1. Remove the call sites (`if ff.IsEnabled(...)` blocks)
2. Remove the Go constant
3. Remove the Dart constant
4. Remove the row from `feature-flags.yaml`
5. Archive the feature in GrowthBook UI (keep history, prevents accidental flips)

Don't skip step 5 — archiving (vs deleting) lets you tell the difference between "flag was removed because feature shipped" and "flag was removed because feature was killed."

## Conventions

- **Naming**: `enable_*` for on/off gates, `*_readonly` or `*_killswitch` for fail-closed kill-switches, `<feature>_variant_<n>` for A/B variants.
- **Defaults**: usually `false`. For kill-switches whose "off" state is dangerous, default `true` (fail-closed).
- **Owners**: pick the engineer who's most likely to need to flip this flag in an incident.
- **Removal target**: when the rollout is complete and the flag is no longer load-bearing. Quarterly grep for past-due flags.

## How drift detection works

`raydar-backend/internal/core/featureflags/drift_test.go` reads this YAML and asserts:
- Every entry has a matching `Flag{Key: ...}` Go constant in `flags.go`
- Every entry has a matching `Flag(key: ...)` Dart constant in `raydar_mobile/lib/core/feature_flags/flag.dart`
- No Go or Dart constant exists without a corresponding YAML row

If you see `TestFlagRegistryDrift` failing in CI, the message names the missing flag and which side. Add the missing entry and re-run.

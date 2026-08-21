# raydar_mobile

## First-time setup

Firebase credentials are gitignored per-platform (`android/app/google-services.json`, `ios/Runner/GoogleService-Info.plist`, `lib/firebase_options.dart`). Each developer generates them locally once:

```bash
cd raydar_mobile
dart pub global activate flutterfire_cli   # one-time install
flutterfire configure                       # select the shared Firebase project
```


iOS push notifications additionally require an APNs `.p8` auth key uploaded to Firebase Console → Cloud Messaging → iOS app, and the Push Notifications capability enabled in Xcode.

## How to Add a New Screen

1. **Create the screen** in `lib/features/<name>/<name>_screen.dart`
2. **Add a route constant** in `lib/core/routing/routes.dart`
3. **Add a GoRoute** in `lib/core/routing/app_router.dart`
4. **Wrap your screen** in `AppScaffold(...)` with the parameters it needs (title, back button, actions, etc.)

## How to Add a New Shared Widget

1. Create the widget in `lib/core/widgets/`
2. Export it from `lib/core/widgets/widgets.dart`
3. Always use theme tokens for colors, typography, and spacing — never hardcode values

## Extensions

`BuildContext` extensions in `core/extensions/` provide shorthand getters for theme/colorScheme/textTheme/mediaQuery/screenSize. Import via `import 'package:raydar_mobile/core/extensions/extensions.dart';`

## Logging

Use `AppLogger` (`core/utils/app_logger.dart`) for structured logging via `dart:developer`. Global error handlers in `main.dart` automatically log uncaught Flutter framework errors, platform errors, and unhandled zone errors.

## Theme Tokens

### Colors
Two ways to access colors:
- **Themed widgets**: `Theme.of(context).colorScheme.<role>` — theme-aware
- **Direct access**: `AppColors.<role>` (e.g. `AppColors.primary`) — static constants, useful for custom components without `BuildContext`

Both are defined in `app_colors.dart`. The palette constants feed into the light `ColorScheme`, so editing a constant updates both access paths. There is no dark mode.

To customize the palette:
- **Quick full-palette change**: set the `seed` color — all roles regenerate automatically
- **Change specific colors**: edit the `static const` palette values in `app_colors.dart` — the light scheme references them directly

Role groups: primary (deep navy), secondary (slate gray), tertiary (muted teal accent), error, surface (cool gray tonal range), outline, inverse

### Typography
Use `Theme.of(context).textTheme.<style>`. To change the font, swap `GoogleFonts.interTextTheme()` in `app_typography.dart`.

### Spacing
Use `AppSpacing` constants (`app_spacing.dart`) — 4dp grid values plus `SizedBox` shortcuts.

## State Management

This project uses **Cubit** (from flutter_bloc) for state management.

Pattern:
- Each feature that needs state gets its own `cubit/` directory
- Cubit is provided at the screen level via `BlocProvider`, not at the app level
- UI rebuilds use `BlocBuilder<MyCubit, MyState>`

See `features/home/` for the reference implementation.

## Conventions

- Never hardcode colors — use `context.colorScheme` (via extensions) or `AppColors` constants
- Never hardcode text styles — use `context.textTheme` (via extensions)
- Never hardcode spacing — use `AppSpacing` constants
- Each feature is self-contained in its own directory under `features/`
- Shared widgets go in `core/widgets/`, feature-specific widgets stay in the feature directory

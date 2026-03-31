---
name: raydar-ui
description: >
  Raydar's "Editorial Financial Excellence" design system for building Flutter UI.
  Use this skill whenever the user asks to create, modify, or style any widget, screen,
  component, layout, or UI element in the raydar_mobile Flutter app. Also trigger when
  the user mentions colors, typography, spacing, cards, buttons, inputs, lists, shadows,
  elevation, or anything visual — even if they don't say "design system." If the task
  touches how anything looks or is laid out, use this skill.
---

# Raydar UI — Editorial Financial Excellence

This skill encodes Raydar's design language. The philosophy is **Editorial Precision** — every screen should feel like a page from a high-end financial journal. Think Swiss private banking meets modern SaaS: clean, expansive, tonally layered, and quietly authoritative.

---

## 1. Core Principles

1. **Quiet Authority** — The interface earns trust through restraint, not decoration. Fewer elements, more whitespace, precise typography.
2. **Tonal Layering over Borders** — Separation comes from background color shifts between nested surfaces, not from lines or heavy shadows.
3. **Intentional Asymmetry** — Not every grid cell needs filling. Rhythmic voids guide the eye toward the numbers that matter (balances, totals).
4. **Bold is Functional** — Bold weight is reserved for currency totals and critical numeric data. Everything else uses Regular or Thin.
5. **Closure-scoped Builders** — Inside `BlocConsumer.builder`, define local `Widget buildXxx()` functions for each visual section. This keeps the build tree flat and readable without extracting a full widget for every piece.
6. **Feature Widget Extraction** — When a UI chunk is reusable across screens or exceeds ~30 lines with its own parameters, extract it into `features/<name>/widgets/`. Shared widgets go in `core/widgets/`.

---

## 2. Screen Architecture Pattern

Every screen follows a two-tier widget pattern:

```dart
class XxxScreen extends StatelessWidget {
  const XxxScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => XxxCubit(
        repository: context.read<XxxRepository>(),
      ),
      child: const _XxxView(),
    );
  }
}

class _XxxView extends StatelessWidget {
  const _XxxView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocConsumer<XxxCubit, XxxState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == XxxStatus.success) {
            context.go(Routes.xxx);
          }
        },
        builder: (context, state) {
          final cubit = context.read<XxxCubit>();
          final isLoading = state.status == XxxStatus.loading;

          Widget buildSectionA() { ... }
          Widget buildSectionB() { ... }

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    buildSectionA(),
                    AppSpacing.verticalLg,
                    buildSectionB(),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}
```

### Key rules

- **Outer widget** (`XxxScreen`) — `StatelessWidget`, provides the `BlocProvider`, passes `const _XxxView()` as child.
- **Inner widget** (`_XxxView`) — `StatelessWidget`, wraps body in `AppScaffold` → `BlocConsumer`.
- **`listenWhen`** — guards side-effects (navigation, snackbars) so they only fire on status transitions.
- **Inside `builder:`** — declare `cubit` and derived booleans (`isLoading`, etc.), then define local `Widget buildXxx()` functions, then return the widget tree.
- **Spacing goes between builder calls** in `Column.children`, not inside the builder functions themselves.
- **No underscore prefix** on local builder functions — Dart lint `no_leading_underscores_for_local_identifiers` prohibits it.

---

## 3. Widget Extraction

| Scope | Where | Example |
|-------|-------|---------|
| Reusable across screens | `core/widgets/`, export via `widgets.dart` barrel | `AppButton`, `ErrorBanner` |
| Feature-specific, >30 lines or has parameters | `features/<name>/widgets/` | `PasswordTextField`, `AuthHeader` |
| Small inline chunks | Local `Widget buildXxx()` inside `builder:` | `buildEmailField()`, `buildTermsCheckbox()` |

---

## 4. How to Access Theme Tokens

Use the `BuildContext` extensions from `core/extensions/extensions.dart`:

```dart
import 'package:raydar_mobile/core/extensions/extensions.dart';

context.colorScheme  // → ColorScheme
context.textTheme    // → TextTheme
context.theme        // → ThemeData
context.screenSize   // → Size
```

For spacing, import and use `AppSpacing` constants directly:

```dart
import 'package:raydar_mobile/core/theme/app_spacing.dart';
```

---

## 5. Responsive Sizing

The app uses `flutter_screenutil` to scale all pixel values relative to the design frame. It is initialized in `app.dart` with `designSize: Size(390, 884)`.

### Import

Every file that uses `.w`/`.h`/`.sp`/`.r` must import:

```dart
import 'package:flutter_screenutil/flutter_screenutil.dart';
```

### Extension Cheat Sheet

| Extension | Scales by | Use for |
|-----------|-----------|---------|
| `.w` | Screen width ratio | Horizontal padding, widths, horizontal margins |
| `.h` | Screen height ratio | Vertical padding, heights, vertical margins |
| `.sp` | Min(width, height) ratio | All `fontSize` values |
| `.r` | Min(width, height) ratio | Square elements — icons, logos, spinners |

### What NOT to Scale

- **Border widths** — keep `width: 1.5` as-is; thin borders look wrong when scaled
- **Border radii on small elements** — keep `BorderRadius.circular(8)` as-is
- **Letter spacing** — keep fixed values

### Examples

```dart
// Padding
EdgeInsets.symmetric(horizontal: AppSpacing.xl.w, vertical: AppSpacing.lg.h)

// Font size (custom one-off)
GoogleFonts.inter(fontSize: 30.sp, fontWeight: FontWeight.w700)

// Square spinner
SizedBox(width: 20.r, height: 20.r, child: CircularProgressIndicator(...))
```

---

## 6. Color Usage

The palette is defined in `lib/core/theme/app_colors.dart`. Access colors through `context.colorScheme.<role>` so they stay theme-aware.

### Surface Hierarchy (Tonal Layering)

Build depth by nesting surfaces at different tonal levels — not with borders or shadows:

| Level | Role | Use |
|-------|------|-----|
| 0 — Base | `colorScheme.surface` | The page canvas |
| 1 — Cards | `colorScheme.surfaceContainerLowest` | Primary data cards, lifted feel |
| 2 — Recessed | `colorScheme.surfaceContainerHigh` | Navigation areas, active states |

### Primary & Accent

- **Primary** (`colorScheme.primary`) — Headers, totals, primary CTA text. Deep navy anchor.
- **Tertiary accent** (`colorScheme.tertiaryContainer`) — Active highlights, alerts, interactive focus states. Use sparingly.
- **On-surface** (`colorScheme.onSurface`) — Primary body text.
- **Muted text** (`colorScheme.onSurfaceVariant`) — Secondary labels, descriptions, metadata.

### AppColors.accentBlue

`AppColors.accentBlue` (0xFF3B82F6) lives outside the `ColorScheme`. Use it for:
- Link text (Terms of Service, Privacy Policy)
- Active/selected checkbox fill
- Medium password-strength indicator

Access directly: `AppColors.accentBlue` — no `context` needed.

### Alpha-Value Ladder

All alpha values use `.withValues(alpha:)`, **never** `.withOpacity()`.

```
0.1  — borders, unfilled strength indicators, subtle divider lines
0.2  — checkbox border, disabled button background
0.3  — "OR" divider text
0.4  — hint text, icon tint, disabled button text
0.6  — subtitle text
0.7  — terms/body text over primary
```

Example:

```dart
context.colorScheme.primary.withValues(alpha: 0.4) // hint text
context.colorScheme.primary.withValues(alpha: 0.1) // border
```

### The "No-Line" Rule

Achieve section boundaries through background color shifts, not borders. If accessibility absolutely requires a visible edge on white-on-white, use a **Ghost Border**:

```dart
Border.all(
  color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
)
```

---

## 7. Typography

The font is **Inter** (configured in `lib/core/theme/app_typography.dart`). Access styles via `context.textTheme.<style>`.

`AppTypography.textTheme` is a **getter** (not a `const`) because all `fontSize` values use `.sp` internally for responsive scaling.

### Weight & Scale Rules

| Use Case | Style | Weight | Notes |
|----------|-------|--------|-------|
| Hero balances | `displayLarge` / `displayMedium` | **Bold** | Centered, generous whitespace around them |
| Section titles | `headlineSmall` | Regular | Center-aligned on overview screens |
| Body text | `bodyMedium` | Regular / Thin | The workhorse — never bold |
| Secondary labels | `bodySmall` / `labelSmall` | Thin | Use `onSurfaceVariant` color for muted feel |
| Currency totals | Any numeric display | **Bold** | The only non-display text that gets bold |

### Custom One-Off Styles

For titles that need specific sizing outside the text theme, use `GoogleFonts.inter()` directly:

```dart
import 'package:google_fonts/google_fonts.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';

Text(
  title,
  style: GoogleFonts.inter(
    fontSize: 30.sp,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.75,
    color: context.colorScheme.primary,
  ),
)
```

### Creating Text Hierarchy Without Bold

Instead of bolding body text, differentiate with color:

```dart
// Good: hierarchy through color
Text('Account Name', style: context.textTheme.bodyMedium?.copyWith(
  color: context.colorScheme.onSurface,
))
Text('Last updated 2h ago', style: context.textTheme.bodySmall?.copyWith(
  color: context.colorScheme.onSurfaceVariant,
))

// Bad: bolding body text for emphasis
Text('Account Name', style: context.textTheme.bodyMedium?.copyWith(
  fontWeight: FontWeight.bold,  // Don't do this
))
```

---

## 8. Spacing

Use `AppSpacing` from `lib/core/theme/app_spacing.dart`. The system uses a 4dp grid.

### Key Spacing Decisions

- **Between major sections:** `AppSpacing.xxxl` (48) or `AppSpacing.huge` (64)
- **Between form fields / builder calls:** `AppSpacing.lg` (16) or `AppSpacing.xl` (24)
- **Card internal padding:** `AppSpacing.xl` (24)
- **Around hero balances:** `AppSpacing.huge` (64) on top and bottom

### SizedBox Shortcuts

The SizedBox shortcuts are **scaled getters** (not `const`) — they apply `.w`/`.h` internally via `flutter_screenutil`:

```dart
AppSpacing.verticalXl    // SizedBox(height: 24.h)
AppSpacing.horizontalLg  // SizedBox(width: 16.w)
```

When using raw `AppSpacing` doubles in `EdgeInsets`, apply the extension yourself:

```dart
EdgeInsets.symmetric(horizontal: AppSpacing.xl.w, vertical: AppSpacing.lg.h)
```

### Spacing Convention in Column

Spacing goes **between** builder function calls in `Column.children`, not inside the builder functions:

```dart
Column(
  children: [
    buildHeader(),           // spacing lives inside AuthHeader itself
    buildEmailField(),
    AppSpacing.verticalLg,   // ← between fields, in Column
    buildPasswordSection(),
    AppSpacing.verticalLg,
    buildSubmitButton(),
  ],
)
```

### The "Space over Line" Rule

Never use `Divider()` between list items. Separate them with vertical spacing:

```dart
// Good
ListView.separated(
  separatorBuilder: (_, __) => AppSpacing.verticalLg,
  ...
)

// Bad
ListView.separated(
  separatorBuilder: (_, __) => const Divider(),
  ...
)
```

---

## 9. Elevation & Shadows

Depth is **ambient**, not structural. Prefer tonal layering over shadows.

### When Shadows Are Appropriate

Only for elements that truly float above the page — FABs, bottom sheets, dropdown menus:

```dart
BoxShadow(
  offset: const Offset(0, 20),
  blurRadius: 40,
  color: context.colorScheme.onSurface.withValues(alpha: 0.06),
)
```

It should be nearly invisible. If you can immediately spot the shadow, it's too heavy.

### When Shadows Are NOT Appropriate

Cards, list items, sections, panels — these get their depth from tonal layering (surface hierarchy), not from drop shadows.

---

## 10. Component Catalog

### Core Widgets (`core/widgets/`)

**AppScaffold** — Configurable scaffold wrapper with keyboard-dismiss `GestureDetector`.

```dart
AppScaffold(
  body: content,             // required
  title: 'Settings',         // optional — auto-builds AppBar
  showBackButton: true,      // optional — adds leading back arrow
  actions: [...],            // optional — AppBar trailing actions
  appBar: customAppBar,      // optional — overrides title/showBackButton/actions
  floatingActionButton: fab, // optional
  bottomNavigationBar: nav,  // optional
)
```

**AppTextField** — Theme-aware text input with external label above the field.

```dart
AppTextField(
  label: 'Email',                          // optional — rendered above field
  hint: 'name@company.com',               // optional
  controller: controller,                 // optional
  obscureText: false,                     // default false
  keyboardType: TextInputType.emailAddress, // optional
  validator: (v) => ...,                  // optional
  onChanged: cubit.emailChanged,          // optional
  prefixIcon: Icon(...),                  // optional
  suffixIcon: Icon(...),                  // optional
  maxLines: 1,                            // default 1
)
```

**AppButton** — Filled/outlined/text button with loading state. Spinner uses `20.r` for square scaling.

```dart
AppButton(
  onPressed: cubit.submit,                // required (null to disable)
  label: 'Create Account',               // required
  variant: AppButtonVariant.filled,       // filled | outlined | text
  isLoading: isLoading,                   // shows spinner, disables press
  icon: Icons.add,                        // optional leading icon
)
```

Wrap in `SizedBox(width: double.infinity)` for full-width buttons.

**ErrorBanner** — Error message container using `errorContainer` / `onErrorContainer` colors.

```dart
ErrorBanner(message: 'Something went wrong')  // required
```

### Auth Widgets (`features/auth/widgets/`)

**PasswordTextField** — Wraps `AppTextField` with visibility toggle icon.

```dart
PasswordTextField(
  label: 'Password',                       // required
  hint: 'Enter password',                 // required
  obscureText: state.obscurePassword,      // required
  onToggleVisibility: cubit.togglePasswordVisibility, // required
  onChanged: cubit.passwordChanged,        // optional
)
```

**PasswordStrengthIndicator** — 3-bar strength indicator with label. Returns `SizedBox.shrink()` for `PasswordStrength.none`.

```dart
PasswordStrengthIndicator(
  strength: state.passwordStrength,  // required — PasswordStrength enum (none | weak | medium | strong)
)
```

Colors: weak → `colorScheme.error`, medium → `AppColors.accentBlue`, strong → `colorScheme.tertiary`. Unfilled bars use `primary.withValues(alpha: 0.1)`.

**AuthHeader** — Logo image + title + subtitle, centered with vertical spacing built in.

```dart
AuthHeader(
  title: 'Create Account',                                  // required
  subtitle: 'Join Raydar to start tracking your finances',  // required
)
```

Title uses `GoogleFonts.inter(fontSize: 30.sp, w700, letterSpacing: -0.75)`. Subtitle uses `bodyMedium` at `primary.withValues(alpha: 0.6)`.

**AuthFooter** — Centered "Privacy  •  Terms  •  Support" text in `labelSmall` / `onSurfaceVariant`.

```dart
const AuthFooter()  // no parameters
```

**AuthNavLink** — "Already have an account? Log In" link with tappable action text. Uses `Wrap` instead of `Row` for overflow safety on narrow screens.

```dart
AuthNavLink(
  promptText: 'Already have an account? ',  // required
  actionText: 'Log In',                     // required — styled in accentBlue, w600
  onTap: () => context.go(Routes.login),    // required
)
```

**SocialLoginButtons** — "OR" divider + Google sign-in button.

```dart
SocialLoginButtons(
  onGooglePressed: cubit.signupWithGoogle,  // required
  isLoading: isLoading,                     // default false — disables button
)
```

---

## 11. Import Conventions

- **Always use package imports**: `import 'package:raydar_mobile/...'` — never relative imports.
- **Barrel exports**:
  - `core/widgets/widgets.dart` — exports `AppScaffold`, `AppTextField`, `AppButton`, `ErrorBanner`
  - `core/extensions/extensions.dart` — exports `BuildContext` extensions
- **Standard imports** for UI files:
  ```dart
  import 'package:flutter_screenutil/flutter_screenutil.dart';
  ```
  Include in every file that uses `.w`/`.h`/`.sp`/`.r` extensions.
- **Feature widgets** — imported by specific file path (no feature-level barrel yet):
  ```dart
  import 'package:raydar_mobile/features/auth/widgets/auth_header.dart';
  ```

---

## 12. Conditional UI Patterns

### Error Banner

Show error banner conditionally using the spread pattern:

```dart
if (state.status == XxxStatus.failure && state.errorMessage != null) ...[
  buildErrorBanner(),
  AppSpacing.verticalLg,
],
```

### Loading State

Derive `isLoading` once, then thread it through:

```dart
final isLoading = state.status == XxxStatus.loading;

// Disable submit button
AppButton(
  onPressed: isLoading || !state.isFormValid ? null : cubit.submit,
  label: 'Create Account',
  isLoading: isLoading,
)

// Disable social login
SocialLoginButtons(
  onGooglePressed: cubit.signupWithGoogle,
  isLoading: isLoading,
)
```

### Form Validation

Combine loading and validity for button enable/disable:

```dart
onPressed: isLoading || !state.isFormValid ? null : cubit.submit
```

---

## 13. Screen Layout Checklist

When building a new screen, verify:

- [ ] Two-tier pattern: outer `XxxScreen` (BlocProvider) → inner `_XxxView` (AppScaffold + BlocConsumer)
- [ ] Route added to `core/routing/routes.dart` and `app_router.dart`
- [ ] All colors from `context.colorScheme` or `AppColors` — not hardcoded hex
- [ ] All alpha values via `.withValues(alpha:)` — not `.withOpacity()`
- [ ] All text styles from `context.textTheme` — not manual `TextStyle()`
- [ ] All spacing from `AppSpacing` — not magic numbers
- [ ] All `fontSize` values use `.sp`
- [ ] Horizontal padding/spacing uses `.w`, vertical uses `.h`
- [ ] Square elements (icons, logos, spinners) use `.r`
- [ ] `import 'package:flutter_screenutil/flutter_screenutil.dart'` in every file with scaled values
- [ ] No `const` on `EdgeInsets`/`SizedBox`/`TextStyle` that contain `.w`/`.h`/`.sp`/`.r` values
- [ ] Local builder functions have no underscore prefix
- [ ] Spacing between builders lives in `Column.children`, not inside builder functions
- [ ] All imports use `package:raydar_mobile/` — no relative imports
- [ ] No `Divider()` between list items — use spacing
- [ ] No opaque borders — tonal layering or ghost borders only
- [ ] No drop shadows on cards — tonal layering only
- [ ] Bold weight only on currency/totals
- [ ] Generous whitespace between sections (48dp+)

---

## 14. Things to Avoid

- **Hardcoded colors** — Always use `context.colorScheme` or `AppColors`
- **`.withOpacity()`** — Always use `.withValues(alpha:)` instead
- **Hardcoded text styles** — Always use `context.textTheme`
- **Hardcoded spacing values** — Always use `AppSpacing`
- **Unscaled hardcoded sizes** — Use `.w`/`.h`/`.sp`/`.r` extensions on all pixel values
- **`const` on scaled values** — `EdgeInsets`, `SizedBox`, `TextStyle` with screenutil extensions cannot be `const`
- **Scaling border widths** — Keep `width: 1.5` as-is; thin borders look wrong when scaled
- **`Divider()` widgets** — Use spacing instead
- **Bold body text** — Use color contrast for hierarchy
- **Heavy drop shadows** — Use tonal layering
- **Opaque borders** — Use ghost borders (15% opacity) only when needed
- **Gradients** — The palette's power comes from its cool gray–to–navy tonal range
- **Dark mode** — Raydar does not have a dark mode
- **Underscore-prefixed local functions** — Dart lint prohibits `_buildXxx()` inside methods; use `buildXxx()`
- **Relative imports** — Always use `package:raydar_mobile/` imports

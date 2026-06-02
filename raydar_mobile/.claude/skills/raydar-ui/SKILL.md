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
4. **Bold is Functional** — `w700`/bold is reserved for currency totals and hero balances. Short action labels and primary CTAs may use `w500`/`w600`. Body text never gets bold — use color contrast for hierarchy instead.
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
- **Inner widget** (`_XxxView`) — `StatelessWidget` by default. Use `StatefulWidget` when the view needs its own lifecycle — e.g., `dispose` for timers, `initState` for local animation controllers.
- **`listenWhen`** — guards side-effects (navigation, snackbars) so they only fire on status transitions.
- **Inside `builder:`** — declare `cubit` and derived booleans (`isLoading`, etc.), then define local `Widget buildXxx()` functions, then return the widget tree.
- **Spacing goes between builder calls** in `Column.children`, not inside the builder functions themselves.
- **No underscore prefix** on local builder functions — Dart lint `no_leading_underscores_for_local_identifiers` prohibits it.

### BlocSelector — surgical rebuilds

When only a small part of the UI depends on a single field (e.g., an AppBar title or a single action button), use `BlocSelector` to rebuild only that widget instead of the whole body:

```dart
BlocSelector<XxxCubit, XxxState, String>(
  selector: (state) => state.someField,
  builder: (context, value) {
    return Text(value);
  },
)
```

This is especially useful inside `AppBar.title` and `AppBar.actions` where you don't want to trigger a full rebuild.

---

## 3. Widget Extraction

| Scope | Where | Example |
|-------|-------|---------|
| Reusable across screens | `core/widgets/`, export via `widgets.dart` barrel | `AppButton`, `StatusMessage` |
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

// Font size override
context.textTheme.bodyLarge?.copyWith(fontSize: 30.sp, fontWeight: FontWeight.w700)

// Square spinner
SizedBox(width: 20.r, height: 20.r, child: CircularProgressIndicator(...))
```

---

## 6. Color Usage

The palette is defined in `lib/core/theme/app_colors.dart`. Access colors through `context.colorScheme.<role>` so they stay theme-aware.

### Surface Hierarchy (Tonal Layering)

Build depth by nesting surfaces at different tonal levels — not with borders or shadows:

| Level | Role | Token | Use |
|-------|------|-------|-----|
| 0 — Base | Page canvas | `colorScheme.surface` | Screen background |
| 1 — Cards | Lifted feel | `colorScheme.surfaceContainerLowest` | Primary data cards |
| 1.5 — Inner elements | Avatars, inner card rows | `colorScheme.surfaceContainerLow` | Merchant avatars, nested row fills |
| 2 — Interactive fills | Inputs on canvas | `colorScheme.surfaceContainerHigh` | Text fields, filter buttons, chips, toggle chips, OTP cells, bottom nav |

**Key rule:** Interactive components that sit directly on the page canvas (`surface`) must use `surfaceContainerHigh` as their fill. `surfaceContainerLow` is too close to `surface` without a border — only a 7-point lightness gap. `surfaceContainerHigh` provides a clear 13-point gap.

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
- Primary action labels in footers (e.g., DONE)

Access directly: `AppColors.accentBlue` — no `context` needed.

### Confidence Colors

Use these for transaction confidence scores and approve/reject semantics — not for general status:

```dart
AppColors.confidenceHigh    // 0xFF10B981 — green  (approve, high confidence)
AppColors.confidenceMedium  // 0xFFFBBF24 — amber  (needs attention)
AppColors.confidenceLow     // 0xFFEF4444 — red    (reject, low confidence)
```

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

### Input Borders

`AppTextField`, `FilterIconButton`, `SelectorChip`, and `ToggleChip` are all **borderless** in their resting state. The `surfaceContainerHigh` fill provides the visual separation. Input fields stay flat-filled at all times — there is **no focus outline** (the fill alone signals the field). The only borders that appear on inputs are:
- **Error** — `BorderSide(color: colorScheme.error)` — validation feedback. This is the one and only border state for text fields.
- **OTP cells** — always bordered, because each cell needs an explicit boundary for digit entry

The shared `InputDecorationTheme` (`app_theme.dart`) uses an `8` corner radius, `surfaceContainerHigh` fill, `15.sp` hint text, and `EdgeInsets.symmetric(horizontal: 14.w, vertical: 16.h)` content padding — both `enabledBorder` and `focusedBorder` are borderless.

---

## 7. Typography

The font is **Inter** (configured in `lib/core/theme/app_typography.dart`). Access styles via `context.textTheme.<style>`.

`AppTypography.textTheme` is a **getter** (not a `const`) because all `fontSize` values use `.sp` internally for responsive scaling.

Always use `context.textTheme` with `copyWith` — never call `GoogleFonts.inter()` directly in screen or widget code.

### Weight & Scale Rules

| Use Case | Style | Weight | Notes |
|----------|-------|--------|-------|
| Hero balances | `displayLarge` / `displayMedium` | **w700** | Centered, generous whitespace around them |
| Section titles | `headlineSmall` | Regular | Center-aligned on overview screens |
| Body text | `bodyMedium` | Regular / Thin | The workhorse — never bold |
| Secondary labels | `bodySmall` / `labelSmall` | Thin | Use `onSurfaceVariant` color for muted feel |
| Currency totals | Any numeric display | **w700** | The only non-display text that gets bold |
| Short action labels | `labelSmall` | **w500–w600** | CANCEL, DONE, EDIT, etc. — uppercase, wide letter-spacing |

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

All widgets below are exported from `core/widgets/widgets.dart`.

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
  initialValue: state.bankName,           // optional — seeds text (mutually exclusive with controller)
  obscureText: false,                     // default false
  keyboardType: TextInputType.emailAddress, // optional
  validator: (v) => ...,                  // optional
  onChanged: cubit.emailChanged,          // optional
  prefixIcon: Icon(...),                  // optional
  suffixIcon: Icon(...),                  // optional
  maxLines: 1,                            // default 1
)
```

Pass `initialValue` (not a `controller`) when the text comes from cubit state and the
field doesn't need an external controller — e.g. seeding a retained form value.

**AppButton** — Filled/tonal/outlined/text button with loading state. Spinner uses `20.r` for square scaling.

```dart
AppButton(
  onPressed: cubit.submit,                // required (null to disable)
  label: 'Create Account',               // required
  variant: AppButtonVariant.filled,       // filled | tonal | outlined | text
  isLoading: isLoading,                   // shows spinner, disables press
  icon: Icons.add,                        // optional leading icon
  iconAlignment: IconAlignment.start,     // start (default) | end — which side icon sits
)
```

`tonal` renders a low-emphasis filled button (`surfaceContainerHigh` background,
`primary` foreground) — use for secondary actions that still need a filled affordance.
`iconAlignment: IconAlignment.end` puts the icon after the label (e.g. a "Next →" CTA).

Wrap in `SizedBox(width: double.infinity)` for full-width buttons.

**CopyableBuilder** — Manages "copy to clipboard with a transient confirmation" state
(the copied flag + reset timer) so callers don't re-implement it. The builder receives
`copied` (true briefly after a tap, auto-resets), `copiedOnce` (latches after the first
copy — for permanent "done" affordances), and a `copy()` callback.

```dart
CopyableBuilder(
  text: code,                             // required — copied to clipboard on copy()
  builder: (context, copied, copiedOnce, copy) => FilledButton.icon(
    onPressed: copy,
    icon: Icon(copied ? Icons.check : Icons.copy),
    label: Text(copied ? 'Copied' : 'Copy'),
  ),
)
```

**ErrorBanner** — Inline error message container using `errorContainer` / `onErrorContainer` colors. Use for field-level or form-level inline errors.

```dart
ErrorBanner(message: 'Something went wrong')  // required
```

**StatusMessage** — Full-screen centered state widget with icon, title, subtitle, and optional action. Use for whole-screen empty states and error states (not inline errors — use `ErrorBanner` for those).

```dart
StatusMessage(
  icon: Icons.cloud_off_outlined,   // required
  title: 'Something went wrong',    // required
  subtitle: 'Could not load data',  // required
  actionLabel: 'Try again',         // optional
  onAction: cubit.reload,           // optional
  actionVariant: AppButtonVariant.outlined,  // default: filled
)
```

**SectionLabel** — Uppercase section header rendered in `labelSmall`, `onSurfaceVariant`, w700, `letterSpacing: 1.5`.

```dart
const SectionLabel('Spending by category')
```

**SelectorChip** — Pill-shaped dropdown trigger styled to match `AppTextField`. Shows a label and trailing chevron; triggers `onTap`.

```dart
SelectorChip(
  label: 'Last 30 days',  // required
  onTap: openDatePicker,  // required
)
```

**SelectorField** — Full-width, field-styled dropdown trigger. Visually identical to a
borderless `AppTextField` (`surfaceContainerHigh` fill) but tappable to open a picker.
Use when a selection should read as a form field rather than a pill (use `SelectorChip`
for the compact filter-chip variant).

```dart
SelectorField(
  value: state.selectedCountryName, // selected display text; null/empty shows placeholder
  onTap: openCountryPicker,         // required
  label: 'Country',                 // optional — rendered above the field
  placeholder: 'Select country',    // optional
)
```

**DragHandle** — Standard drag handle pill for bottom sheets. No parameters.

```dart
const DragHandle()
```

**PullToRefresh** — Thin wrapper around `RefreshIndicator` with `AlwaysScrollableScrollPhysics` so the indicator works even when content is shorter than the viewport.

```dart
PullToRefresh(
  onRefresh: cubit.refresh,  // required — Future<void> Function()
  child: listView,           // required
)
```

**showSelectionSheet\<T\>** — Generic modal bottom sheet with a scrollable selectable list. Returns `Selected<T>`, `Cleared<T>`, or `null` (dismissed).

```dart
final result = await showSelectionSheet<String>(
  context: context,
  title: 'Select Currency',         // required
  items: [
    SelectionItem(value: 'USD', label: 'US Dollar'),
    SelectionItem(value: 'EUR', label: 'Euro'),
  ],
  selectedValue: state.currency,    // optional — pre-selects item
  subtitle: 'Used for all totals',  // optional
  clearLabel: 'Any currency',       // optional — shows a reset row at top
  confirmLabel: 'Apply',            // default: 'Apply Selection'
  searchable: true,                 // optional — adds a search field that filters by label
  searchHint: 'Search countries',   // optional — search field hint (default: 'Search')
);

if (result is Selected<String>) cubit.setCurrency(result.value);
if (result is Cleared<String>) cubit.clearCurrency();
```

**TransactionTile / TransactionGroup** — Transaction list rendering. `TransactionGroup` wraps a date header + list of `TransactionTile`s.

**TemplateCard / TemplateGrid** — Sender template browsing components.

**CurrencySelector** — Currency picker widget.

**ConnectedAccountsList** — Connected email account list.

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

**AuthFooter** — Tappable "Privacy  •  Terms  •  Support" footer. Each word opens the corresponding URL from `AppConfig` via `url_launcher`. It is a `StatefulWidget` because it owns `TapGestureRecognizer` instances that must be disposed.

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
  - `core/widgets/widgets.dart` — exports all core widgets (`AppScaffold`, `AppButton`, `AppTextField`, `ErrorBanner`, `StatusMessage`, `SectionLabel`, `SelectorChip`, `SelectorField`, `DragHandle`, `PullToRefresh`, `RadarSweep`, `CopyableBuilder`, `showSelectionSheet`, `TransactionTile`, `TransactionGroup`, etc.)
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

### Full-Screen Error / Empty State

Use `StatusMessage` when the whole screen body is an error or empty state:

```dart
if (state.status == ReviewQueueStatus.failure) {
  return StatusMessage(
    icon: Icons.cloud_off_outlined,
    title: 'Something went wrong',
    subtitle: state.errorMessage ?? 'Could not load data',
    actionLabel: 'Try again',
    onAction: cubit.reload,
    actionVariant: AppButtonVariant.outlined,
  );
}
```

### Loading State

Derive `isLoading` once, then thread it through:

```dart
final isLoading = state.status == XxxStatus.loading;

AppButton(
  onPressed: isLoading || !state.isFormValid ? null : cubit.submit,
  label: 'Create Account',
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
- [ ] Inner view is `StatelessWidget` unless lifecycle is needed (timers, animation controllers)
- [ ] Route added to `core/routing/routes.dart` and `app_router.dart`
- [ ] All colors from `context.colorScheme` or `AppColors` — not hardcoded hex
- [ ] All alpha values via `.withValues(alpha:)` — not `.withOpacity()`
- [ ] All text styles from `context.textTheme` with `copyWith` — not `GoogleFonts.inter()` directly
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
- [ ] w700/bold only on currency totals and hero balances; w500/w600 acceptable for short action labels
- [ ] Generous whitespace between sections (48dp+)

---

## 14. Things to Avoid

- **Hardcoded colors** — Always use `context.colorScheme` or `AppColors`
- **`.withOpacity()`** — Always use `.withValues(alpha:)` instead
- **Hardcoded text styles** — Always use `context.textTheme` with `copyWith`
- **`GoogleFonts.inter()` directly** — Use `context.textTheme.xxx?.copyWith(...)` instead
- **Hardcoded spacing values** — Always use `AppSpacing`
- **Unscaled hardcoded sizes** — Use `.w`/`.h`/`.sp`/`.r` extensions on all pixel values
- **`const` on scaled values** — `EdgeInsets`, `SizedBox`, `TextStyle` with screenutil extensions cannot be `const`
- **Scaling border widths** — Keep `width: 1.5` as-is; thin borders look wrong when scaled
- **`Divider()` widgets** — Use spacing instead
- **Bolding body text** — Use color contrast for hierarchy; w700 is for numbers only
- **Heavy drop shadows** — Use tonal layering
- **Opaque borders** — Use ghost borders (15% opacity) only when needed
- **Gradients** — The palette's power comes from its cool gray–to–navy tonal range
- **Dark mode** — Raydar does not have a dark mode
- **Underscore-prefixed local functions** — Dart lint prohibits `_buildXxx()` inside methods; use `buildXxx()`
- **Relative imports** — Always use `package:raydar_mobile/` imports
- **`TapGestureRecognizer` in a `StatelessWidget`** — Recognizers must be created in `initState` and disposed in `dispose()`. Instantiating one inside `build()` or in a `StatelessWidget` leaks memory on every rebuild. Always use a `StatefulWidget`:
  ```dart
  class _MyWidget extends StatefulWidget { ... }
  class _MyWidgetState extends State<_MyWidget> {
    late final TapGestureRecognizer _recognizer;
    @override void initState() { super.initState(); _recognizer = TapGestureRecognizer()..onTap = _handleTap; }
    @override void dispose() { _recognizer.dispose(); super.dispose(); }
  }
  ```

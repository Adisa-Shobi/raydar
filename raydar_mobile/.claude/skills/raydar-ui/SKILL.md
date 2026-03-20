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

The full design specification lives at `plans/design/design.md` (relative to the repo root). Read it if you need the complete rationale. What follows is a working guide that maps those principles to actual Flutter code in this codebase.

---

## Core Principles

1. **Quiet Authority** — The interface earns trust through restraint, not decoration. Fewer elements, more whitespace, precise typography.
2. **Tonal Layering over Borders** — Separation comes from background color shifts between nested surfaces, not from lines or heavy shadows.
3. **Intentional Asymmetry** — Not every grid cell needs filling. Rhythmic voids guide the eye toward the numbers that matter (balances, totals).
4. **Bold is Functional** — Bold weight is reserved for currency totals and critical numeric data. Everything else uses Regular or Thin.

---

## How to Access Theme Tokens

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

## Color Usage

The palette is defined in `lib/core/theme/app_colors.dart`. Access colors through `context.colorScheme.<role>` so they stay theme-aware.

### Surface Hierarchy (Tonal Layering)

Build depth by nesting surfaces at different tonal levels — not with borders or shadows:

| Level | Role | Use |
|-------|------|-----|
| 0 — Base | `colorScheme.surface` | The page canvas |
| 1 — Cards | `colorScheme.surfaceContainerLowest` | Primary data cards, lifted feel |
| 2 — Recessed | `colorScheme.surfaceContainerHigh` | Navigation areas, active states |

When a card sits on the base surface, the tonal difference alone provides definition. No border needed.

### Primary & Accent

- **Primary** (`colorScheme.primary`) — Headers, totals, primary CTA text. This is the deep navy anchor.
- **Accent** (`colorScheme.tertiaryContainer`) — Use sparingly. Active highlights, alerts, interactive focus states. This is the single high-frequency color.
- **On-surface** (`colorScheme.onSurface`) — Primary body text.
- **Muted text** (`colorScheme.onSurfaceVariant`) — Secondary labels, descriptions, metadata.

### The "No-Line" Rule

Achieve section boundaries through background color shifts, not borders. If accessibility absolutely requires a visible edge on white-on-white, use a **Ghost Border**:

```dart
Border.all(
  color: context.colorScheme.outlineVariant.withOpacity(0.15),
)
```

Opaque borders are not part of this design language.

### Glassmorphism (Overlays Only)

For floating menus and modal overlays, apply a frosted glass effect:

```dart
ClipRRect(
  borderRadius: BorderRadius.circular(16),
  child: BackdropFilter(
    filter: ImageFilter.blur(sigmaX: 20, sigmaY: 20),
    child: Container(
      color: context.colorScheme.surfaceContainerLowest.withOpacity(0.85),
      child: content,
    ),
  ),
)
```

---

## Typography

The font is **Inter** (configured in `lib/core/theme/app_typography.dart`). Access styles via `context.textTheme.<style>`.

### Weight & Scale Rules

| Use Case | Style | Weight | Notes |
|----------|-------|--------|-------|
| Hero balances | `displayLarge` / `displayMedium` | **Bold** | Centered, generous whitespace around them |
| Section titles | `headlineSmall` | Regular | Center-aligned on overview screens |
| Body text | `bodyMedium` | Regular / Thin | The workhorse — never bold |
| Secondary labels | `bodySmall` / `labelSmall` | Thin | Use `onSurfaceVariant` color for muted feel |
| Currency totals | Any numeric display | **Bold** | The only non-display text that gets bold |

### Creating Text Hierarchy Without Bold

Instead of bolding body text, differentiate with color:
- Important text → `colorScheme.onSurface`
- Supporting text → `colorScheme.onSurfaceVariant`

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

## Spacing

Use `AppSpacing` from `lib/core/theme/app_spacing.dart`. The system uses a 4dp grid.

### Key Spacing Decisions

- **Between major sections:** `AppSpacing.xxxl` (48) or `AppSpacing.huge` (64) — generous breathing room is the signature of this design.
- **Between list items:** `AppSpacing.lg` (16) or `AppSpacing.xl` (24) — space replaces divider lines.
- **Card internal padding:** `AppSpacing.xl` (24) for comfortable reading.
- **Around hero balances:** `AppSpacing.huge` (64) on top and bottom — the number should "float."

### SizedBox Shortcuts

```dart
AppSpacing.verticalXl    // SizedBox(height: 24)
AppSpacing.horizontalLg  // SizedBox(width: 16)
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

## Elevation & Shadows

Depth is **ambient**, not structural. Prefer tonal layering over shadows.

### When Shadows Are Appropriate

Only for elements that truly float above the page — FABs, bottom sheets, dropdown menus. Use the ambient shadow spec:

```dart
BoxShadow(
  offset: const Offset(0, 20),
  blurRadius: 40,
  color: context.colorScheme.onSurface.withOpacity(0.06),
)
```

It should be nearly invisible. If you can immediately spot the shadow, it's too heavy.

### When Shadows Are NOT Appropriate

Cards, list items, sections, panels — these get their depth from tonal layering (surface hierarchy), not from drop shadows.

---

## Component Patterns

### Buttons

Use the existing `AppButton` widget from `core/widgets/`. Styling notes:
- **Primary:** `primary` background, `onPrimary` text, 8px radius, no shadow.
- **Secondary:** `surfaceContainerHigh` background, no border.
- Keep button text in Regular weight.

### Input Fields

Use the existing `AppTextField` widget. The `InputDecorationTheme` in `app_theme.dart` handles base styling. For single-value inputs (search, currency amounts), center-align the text:

```dart
AppTextField(
  textAlign: TextAlign.center,  // for currency/search inputs
  ...
)
```

Focus state should transition to the accent color.

### Cards

Build cards with tonal layering, not `Card()` with elevation:

```dart
Container(
  padding: const EdgeInsets.all(AppSpacing.xl),
  decoration: BoxDecoration(
    color: context.colorScheme.surfaceContainerLowest,
    borderRadius: BorderRadius.circular(16),
    // Ghost border only if needed for accessibility:
    // border: Border.all(
    //   color: context.colorScheme.outlineVariant.withOpacity(0.15),
    // ),
  ),
  child: content,
)
```

### Lists

- No dividers. Space with `AppSpacing.lg` or `AppSpacing.xl`.
- Group related items on a `surfaceContainerLow` parent to visually bind them.

### Data Aggregators — The "Pulse" Metric

For hero financial data (total balance, net worth), center a large display number with generous whitespace:

```dart
Padding(
  padding: const EdgeInsets.symmetric(vertical: AppSpacing.huge),
  child: Text(
    '\$24,831.50',
    style: context.textTheme.displayMedium?.copyWith(
      fontWeight: FontWeight.bold,
      color: context.colorScheme.primary,
    ),
    textAlign: TextAlign.center,
  ),
)
```

---

## Screen Layout Checklist

When building a new screen, verify:

- [ ] Wrapped in `AppScaffold` (from `core/widgets/`)
- [ ] Route added to `core/routing/routes.dart` and `app_router.dart`
- [ ] All colors from `context.colorScheme`, not hardcoded hex
- [ ] All text styles from `context.textTheme`, not manual `TextStyle()`
- [ ] All spacing from `AppSpacing`, not magic numbers
- [ ] No `Divider()` widgets — use spacing
- [ ] No opaque borders — tonal layering or ghost borders only
- [ ] No drop shadows on cards — tonal layering only
- [ ] Bold weight only on currency/totals
- [ ] Generous whitespace between sections (48dp+)
- [ ] Hero numbers centered with `huge` padding

---

## Things to Avoid

- **Hardcoded colors** — Always use `context.colorScheme` or `AppColors`
- **Hardcoded text styles** — Always use `context.textTheme`
- **Hardcoded spacing values** — Always use `AppSpacing`
- **`Divider()` widgets** — Use spacing instead
- **Bold body text** — Use color contrast for hierarchy
- **Heavy drop shadows** — Use tonal layering
- **Opaque borders** — Use ghost borders (15% opacity) only when needed
- **Gradients** — The palette's power comes from its cool gray–to–navy tonal range
- **Dark mode** — Raydar does not have a dark mode

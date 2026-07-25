import 'package:flutter/material.dart';

class AppColors {
  AppColors._();

  // ── Brand seed ──
  static const Color seed = Color(0xFF0F2B4C);

  // ── Palette ──
  // Direct color access for custom components (e.g. AppColors.primary).
  // These feed into the light ColorScheme below — edit once, used everywhere.
  // For theme-aware widgets, prefer Theme.of(context).colorScheme.<role>.

  // --- Primary (Deep Navy) ---
  static const Color primary = Color(0xFF0F2B4C);
  static const Color onPrimary = Color(0xFFFFFFFF);
  static const Color primaryContainer = Color(0xFFD4E3F5);
  static const Color onPrimaryContainer = Color(0xFF071929);

  // --- Secondary (Slate Gray) ---
  static const Color secondary = Color(0xFF4A5568);
  static const Color onSecondary = Color(0xFFFFFFFF);
  static const Color secondaryContainer = Color(0xFFE2E8F0);
  static const Color onSecondaryContainer = Color(0xFF1A202C);

  // --- Tertiary (Muted Teal Accent) ---
  static const Color tertiary = Color(0xFF1A7F6D);
  static const Color onTertiary = Color(0xFFFFFFFF);
  static const Color tertiaryContainer = Color(0xFFC6F0E7);
  static const Color onTertiaryContainer = Color(0xFF0A3A31);

  // --- Error ---
  static const Color error = Color(0xFFC53030);
  static const Color onError = Color(0xFFFFFFFF);
  static const Color errorContainer = Color(0xFFFED7D7);
  static const Color onErrorContainer = Color(0xFF63171B);

  // --- Surface (Cool Gray Tonal Range) ---
  static const Color surface = Color(0xFFF8FAFB);
  static const Color onSurface = Color(0xFF1A202C);
  static const Color onSurfaceVariant = Color(0xFF6B7A8D);
  static const Color surfaceContainerLowest = Color(0xFFFFFFFF);
  static const Color surfaceContainerLow = Color(0xFFF1F4F8);
  static const Color surfaceContainerHigh = Color(0xFFE8ECF1);
  static const Color surfaceContainerHighest = Color(0xFFDDE3EB);

  // --- Outline ---
  static const Color outline = Color(0xFF94A3B8);
  static const Color outlineVariant = Color(0xFFCBD5E1);

  // --- Accent ---
  static const Color accentBlue = Color(0xFF3B82F6);
  static const Color onAccentBlue = Color(0xFFFFFFFF);

  // --- Caution (spending pace running ahead) ---
  static const Color caution = Color(0xFFB8862A);

  // --- Confidence Indicators ---
  static const Color confidenceHigh = Color(0xFF10B981);
  static const Color confidenceMedium = Color(0xFFFBBF24);
  static const Color confidenceLow = Color(0xFFEF4444);

  // --- Inverse ---
  static const Color inversePrimary = Color(0xFF93B4D4);
  static const Color inverseSurface = Color(0xFF1E293B);
  static const Color onInverseSurface = Color(0xFFF1F5F9);

  // ── Light theme ──
  // Wired to the palette constants above.
  static ColorScheme light = ColorScheme.fromSeed(
    seedColor: seed,
    brightness: Brightness.light,
    primary: primary,
    onPrimary: onPrimary,
    primaryContainer: primaryContainer,
    onPrimaryContainer: onPrimaryContainer,
    secondary: secondary,
    onSecondary: onSecondary,
    secondaryContainer: secondaryContainer,
    onSecondaryContainer: onSecondaryContainer,
    tertiary: tertiary,
    onTertiary: onTertiary,
    tertiaryContainer: tertiaryContainer,
    onTertiaryContainer: onTertiaryContainer,
    error: error,
    onError: onError,
    errorContainer: errorContainer,
    onErrorContainer: onErrorContainer,
    surface: surface,
    onSurface: onSurface,
    onSurfaceVariant: onSurfaceVariant,
    surfaceContainerLowest: surfaceContainerLowest,
    surfaceContainerLow: surfaceContainerLow,
    surfaceContainerHigh: surfaceContainerHigh,
    surfaceContainerHighest: surfaceContainerHighest,
    outline: outline,
    outlineVariant: outlineVariant,
    inversePrimary: inversePrimary,
    inverseSurface: inverseSurface,
    onInverseSurface: onInverseSurface,
  );
}

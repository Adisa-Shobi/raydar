import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';

/// Confidence level derived from the confidence score (UI-only, not a DB value).
enum ConfidenceLevel {
  high('High', AppColors.confidenceHigh),
  medium('Medium', AppColors.confidenceMedium),
  low('Low', AppColors.confidenceLow);

  const ConfidenceLevel(this.displayName, this.color);

  final String displayName;
  final Color color;

  /// Maps a 0.0–1.0 score to a confidence level.
  /// Thresholds per acceptance criteria: ≥95% High, ≥70% Medium, <70% Low.
  static ConfidenceLevel fromScore(double score) {
    if (score >= 0.95) return ConfidenceLevel.high;
    if (score >= 0.70) return ConfidenceLevel.medium;
    return ConfidenceLevel.low;
  }
}

/// Helpers for review status display. Uses the raw API string and
/// falls back gracefully for unknown values.
class ReviewStatusDisplay {
  ReviewStatusDisplay._(this.displayName, this.backgroundColor, this.textColor);

  final String displayName;
  final Color backgroundColor;
  final Color textColor;

  static ReviewStatusDisplay fromString(String value, ColorScheme colors) {
    final display = snakeCaseToTitleCase(value);
    return switch (value.toLowerCase()) {
      'approved' => ReviewStatusDisplay._(
        display,
        AppColors.confidenceHigh.withValues(alpha: 0.08),
        AppColors.confidenceHigh,
      ),
      'corrected' => ReviewStatusDisplay._(
        display,
        AppColors.accentBlue.withValues(alpha: 0.08),
        AppColors.accentBlue,
      ),
      'rejected' => ReviewStatusDisplay._(
        display,
        colors.errorContainer,
        colors.error,
      ),
      _ => ReviewStatusDisplay._(
        display,
        AppColors.confidenceMedium.withValues(alpha: 0.08),
        AppColors.confidenceMedium,
      ),
    };
  }
}

/// Converts a snake_case string to Title Case.
/// e.g. "mobile_money" → "Mobile Money", "credit" → "Credit"
///
/// Returns '---' for null or empty input.
String snakeCaseToTitleCase(String? value) {
  if (value == null || value.isEmpty) return '---';
  return value
      .split('_')
      .map((w) => w.isEmpty ? w : '${w[0].toUpperCase()}${w.substring(1)}')
      .join(' ');
}

/// Returns an icon for a payment method string.
/// Falls back to a generic payment icon for unknown values.
IconData paymentMethodIcon(String? method) {
  return switch (method) {
    'credit' => Icons.credit_card_outlined,
    'debit' => Icons.credit_card_outlined,
    'transfer' => Icons.account_balance_outlined,
    'payment' => Icons.payment_outlined,
    _ => Icons.payment_outlined,
  };
}

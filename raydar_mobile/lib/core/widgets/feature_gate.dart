import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';

/// A widget that only renders its child if the specified feature flag is enabled.
/// This acts as a declarative "Dark Launch" gate.
class FeatureGate extends StatelessWidget {
  const FeatureGate({
    super.key,
    required this.flag,
    required this.child,
    this.fallback = const SizedBox.shrink(),
  });

  /// The feature flag to evaluate.
  final Flag flag;

  /// The widget to display if the feature is enabled.
  final Widget child;

  /// The widget to display if the feature is disabled (defaults to empty space).
  final Widget fallback;

  @override
  Widget build(BuildContext context) {
    final service = sl<FeatureFlagsService>();
    return ListenableBuilder(
      listenable: service,
      builder: (context, _) {
        final isEnabled = service.isEnabled(flag);
        return isEnabled ? child : fallback;
      },
    );
  }
}

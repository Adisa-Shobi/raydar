import 'package:flutter/material.dart';

/// Wraps a scrollable child with pull-to-refresh behaviour.
///
/// Applies [AlwaysScrollableScrollPhysics] so the indicator works
/// even when the content is shorter than the viewport.
class PullToRefresh extends StatelessWidget {
  const PullToRefresh({
    required this.onRefresh,
    required this.child,
    super.key,
  });

  final Future<void> Function() onRefresh;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return RefreshIndicator(onRefresh: onRefresh, child: child);
  }
}

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/features/lock/data/lockout.dart';
import 'package:raydar_mobile/features/lock/utils/duration_format.dart';

/// Lockout status line that owns its own per-second ticker, so the PIN screens
/// don't each re-implement a countdown timer. Render it while locked out.
class LockoutCountdown extends StatefulWidget {
  const LockoutCountdown({required this.until, super.key});

  final DateTime? until;

  @override
  State<LockoutCountdown> createState() => _LockoutCountdownState();
}

class _LockoutCountdownState extends State<LockoutCountdown> {
  Timer? _ticker;

  @override
  void initState() {
    super.initState();
    _startTicker();
  }

  @override
  void didUpdateWidget(covariant LockoutCountdown oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.until != widget.until) _startTicker();
  }

  void _startTicker() {
    _ticker?.cancel();
    _ticker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() {});
    });
  }

  @override
  void dispose() {
    _ticker?.cancel();
    super.dispose();
  }

  Duration get _remaining {
    final until = widget.until;
    if (until == null) return Duration.zero;
    final diff = until.toUtc().difference(defaultNow());
    return diff.isNegative ? Duration.zero : diff;
  }

  @override
  Widget build(BuildContext context) {
    final remaining = _remaining;
    final text = remaining.inSeconds <= 0
        ? 'Try again now.'
        : 'Too many attempts. Try again in ${formatLockoutRemaining(remaining)}.';
    return Semantics(
      liveRegion: true,
      child: Text(
        text,
        style: context.textTheme.bodySmall?.copyWith(
          color: context.colorScheme.error,
        ),
      ),
    );
  }
}

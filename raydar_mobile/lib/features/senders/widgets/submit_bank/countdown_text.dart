import 'dart:async';

import 'package:flutter/material.dart';

/// Live `hh:mm:ss` countdown to [expiresAt]. Owns its own 1-second ticker so
/// only this text repaints each second — not the surrounding step. Clamps to a
/// 24-hour window (token validity) and to zero once expired.
class CountdownText extends StatefulWidget {
  const CountdownText({required this.expiresAt, this.style, super.key});

  final DateTime expiresAt;
  final TextStyle? style;

  @override
  State<CountdownText> createState() => _CountdownTextState();
}

class _CountdownTextState extends State<CountdownText> {
  static const _maxCountdown = Duration(hours: 24);

  Timer? _ticker;

  @override
  void initState() {
    super.initState();
    _ticker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() {});
    });
  }

  @override
  void dispose() {
    _ticker?.cancel();
    super.dispose();
  }

  String get _remaining {
    final secs = widget.expiresAt
        .difference(DateTime.now())
        .inSeconds
        .clamp(0, _maxCountdown.inSeconds);
    final h = secs ~/ 3600;
    final m = (secs % 3600) ~/ 60;
    final s = secs % 60;
    String p(int x) => x.toString().padLeft(2, '0');
    return '${p(h)}:${p(m)}:${p(s)}';
  }

  @override
  Widget build(BuildContext context) => Text(_remaining, style: widget.style);
}

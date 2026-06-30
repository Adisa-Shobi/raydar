import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// Builder signature for [CopyableBuilder].
typedef CopyableWidgetBuilder =
    Widget Function(
      BuildContext context,
      bool copied,
      bool copiedOnce,
      VoidCallback copy,
    );

/// Manages "copy to clipboard with a transient confirmation" state so callers
/// don't re-implement the copied flag + reset timer. The builder receives:
///  - [copied]: true briefly after a copy, auto-resets after [resetAfter]
///    (drives the "Copied" button state).
///  - [copiedOnce]: latches true after the first copy and never resets
///    (drives permanent "done" affordances like a stepper checkmark).
///  - copy(): writes [text] to the clipboard and flips both flags.
class CopyableBuilder extends StatefulWidget {
  const CopyableBuilder({
    required this.text,
    required this.builder,
    this.resetAfter = const Duration(milliseconds: 1600),
    super.key,
  });

  final String text;
  final Duration resetAfter;
  final CopyableWidgetBuilder builder;

  @override
  State<CopyableBuilder> createState() => _CopyableBuilderState();
}

class _CopyableBuilderState extends State<CopyableBuilder> {
  bool _copied = false;
  bool _copiedOnce = false;
  Timer? _reset;

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: widget.text));
    if (!mounted) return;
    setState(() {
      _copied = true;
      _copiedOnce = true;
    });
    _reset?.cancel();
    _reset = Timer(widget.resetAfter, () {
      if (mounted) setState(() => _copied = false);
    });
  }

  @override
  void dispose() {
    _reset?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) =>
      widget.builder(context, _copied, _copiedOnce, _copy);
}

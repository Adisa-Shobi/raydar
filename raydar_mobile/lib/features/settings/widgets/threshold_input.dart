import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Formats an integer string with comma thousands separators.
/// e.g. "1000" → "1,000", "1000000" → "1,000,000"
String _formatWithCommas(String digits) {
  if (digits.isEmpty) return digits;
  final buffer = StringBuffer();
  final len = digits.length;
  for (var i = 0; i < len; i++) {
    if (i > 0 && (len - i) % 3 == 0) buffer.write(',');
    buffer.write(digits[i]);
  }
  return buffer.toString();
}

/// A [TextInputFormatter] that inserts comma thousand separators as the user
/// types, while keeping only digits in the underlying value.
class _CommaFormatter extends TextInputFormatter {
  @override
  TextEditingValue formatEditUpdate(
    TextEditingValue oldValue,
    TextEditingValue newValue,
  ) {
    final digitsOnly = newValue.text.replaceAll(',', '');
    if (digitsOnly.isEmpty) {
      return newValue.copyWith(
        text: '',
        selection: const TextSelection.collapsed(offset: 0),
      );
    }
    final formatted = _formatWithCommas(digitsOnly);
    // Place cursor at end — simplest reliable behaviour.
    return TextEditingValue(
      text: formatted,
      selection: TextSelection.collapsed(offset: formatted.length),
    );
  }
}

/// A labeled row with a currency-prefixed text input for numeric thresholds.
///
/// Used as the expandable child inside [NotificationToggleTile] for spending
/// alert thresholds and monthly spending limits.
class ThresholdInput extends StatefulWidget {
  const ThresholdInput({
    required this.label,
    required this.value,
    required this.onChanged,
    this.prefix = '\$ ',
    super.key,
  });

  final String label;
  final double value;
  final ValueChanged<double> onChanged;
  final String prefix;

  @override
  State<ThresholdInput> createState() => _ThresholdInputState();
}

class _ThresholdInputState extends State<ThresholdInput> {
  late final TextEditingController _controller;
  final _focusNode = FocusNode();

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(
      text: _formatWithCommas(widget.value.toStringAsFixed(0)),
    );
  }

  @override
  void didUpdateWidget(ThresholdInput oldWidget) {
    super.didUpdateWidget(oldWidget);
    // Only sync the text when the value changed externally (not from typing)
    if (oldWidget.value != widget.value && !_focusNode.hasFocus) {
      _controller.text = _formatWithCommas(widget.value.toStringAsFixed(0));
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    _focusNode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Row(
      children: [
        Expanded(
          child: Text(
            widget.label,
            style: context.textTheme.bodySmall?.copyWith(
              color: colors.onSurfaceVariant,
            ),
          ),
        ),
        SizedBox(width: AppSpacing.sm.w),
        SizedBox(
          width: 110.w,
          child: TextField(
            controller: _controller,
            focusNode: _focusNode,
            keyboardType: TextInputType.number,
            inputFormatters: [
              FilteringTextInputFormatter.allow(RegExp(r'[\d,]')),
              _CommaFormatter(),
            ],
            textAlign: TextAlign.center,
            style: context.textTheme.bodyMedium?.copyWith(
              color: colors.onSurface,
            ),
            decoration: InputDecoration(
              prefixText: widget.prefix,
              prefixStyle: context.textTheme.bodyMedium?.copyWith(
                color: colors.onSurfaceVariant,
              ),
              contentPadding: EdgeInsets.symmetric(
                horizontal: AppSpacing.sm.w,
                vertical: AppSpacing.sm.h,
              ),
              isDense: true,
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(8.r),
                borderSide: BorderSide(
                  color: colors.outlineVariant.withValues(alpha: 0.15),
                ),
              ),
              enabledBorder: OutlineInputBorder(
                borderRadius: BorderRadius.circular(8.r),
                borderSide: BorderSide(
                  color: colors.outlineVariant.withValues(alpha: 0.15),
                ),
              ),
              focusedBorder: OutlineInputBorder(
                borderRadius: BorderRadius.circular(8.r),
                borderSide: BorderSide(color: colors.primary),
              ),
            ),
            onChanged: (text) {
              final digits = text.replaceAll(',', '');
              final parsed = double.tryParse(digits);
              if (parsed != null && parsed >= 0) {
                widget.onChanged(parsed);
              }
            },
          ),
        ),
      ],
    );
  }
}

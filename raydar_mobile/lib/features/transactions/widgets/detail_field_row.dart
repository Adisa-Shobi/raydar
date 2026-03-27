import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/section_label.dart';

/// A simple label + value pair for transaction detail fields.
///
/// Renders an uppercase label above the value content.
/// Pass [child] to override the default text value (e.g. for chips or edit fields).
class DetailFieldRow extends StatelessWidget {
  const DetailFieldRow({
    required this.label,
    this.value,
    this.secondaryValue,
    this.secondaryStyle,
    this.child,
    super.key,
  });

  final String label;
  final String? value;
  final String? secondaryValue;
  final TextStyle? secondaryStyle;

  /// Optional override for the value area (e.g. chips, inline text field).
  final Widget? child;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SectionLabel(label),
        SizedBox(height: AppSpacing.xs.h),
        child ??
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  value ?? '---',
                  style: text.bodyMedium?.copyWith(
                    fontWeight: FontWeight.w500,
                    color: colors.primary,
                  ),
                ),
                if (secondaryValue != null) ...[
                  SizedBox(height: 2.h),
                  Text(
                    secondaryValue!,
                    style:
                        secondaryStyle ??
                        text.labelSmall?.copyWith(
                          color: colors.onSurfaceVariant.withValues(alpha: 0.5),
                        ),
                  ),
                ],
              ],
            ),
      ],
    );
  }
}

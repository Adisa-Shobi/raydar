import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/section_label.dart';

/// A collapsible section with an uppercase title and a ghost border.
class CollapsibleSection extends StatelessWidget {
  const CollapsibleSection({
    required this.title,
    required this.child,
    this.initiallyExpanded = false,
    super.key,
  });

  final String title;
  final Widget child;
  final bool initiallyExpanded;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        border: Border(
          bottom: BorderSide(
            color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
      ),
      child: Theme(
        data: context.theme.copyWith(dividerColor: Colors.transparent),
        child: ExpansionTile(
          initiallyExpanded: initiallyExpanded,
          tilePadding: EdgeInsets.zero,
          childrenPadding: EdgeInsets.only(bottom: AppSpacing.lg.h),
          title: SectionLabel(title),
          iconColor: context.colorScheme.onSurfaceVariant,
          collapsedIconColor: context.colorScheme.onSurfaceVariant,
          children: [child],
        ),
      ),
    );
  }
}

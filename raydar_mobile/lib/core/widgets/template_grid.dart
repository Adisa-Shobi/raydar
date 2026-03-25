import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/template_card.dart';
import 'package:skeletonizer/skeletonizer.dart';

class TemplateGrid extends StatelessWidget {
  const TemplateGrid({
    required this.templates,
    required this.selectedIds,
    required this.onToggle,
    this.isLoading = false,
    super.key,
  });

  final List<SenderTemplate> templates;
  final Set<String> selectedIds;
  final ValueChanged<String> onToggle;
  final bool isLoading;

  SliverGridDelegateWithFixedCrossAxisCount get _gridDelegate =>
      SliverGridDelegateWithFixedCrossAxisCount(
        crossAxisCount: 2,
        mainAxisSpacing: AppSpacing.sm.h,
        crossAxisSpacing: AppSpacing.sm.w,
        childAspectRatio: 1.4,
      );

  @override
  Widget build(BuildContext context) {
    if (isLoading) {
      return Skeletonizer(
        child: GridView.builder(
          shrinkWrap: true,
          physics: const NeverScrollableScrollPhysics(),
          gridDelegate: _gridDelegate,
          itemCount: 6,
          itemBuilder: (context, index) => TemplateCard(
            template: SenderTemplate(
              id: 'skeleton-$index',
              providerName: 'Loading Name',
              senderEmail: 'loading@example.com',
              version: 1,
              isCurrent: true,
              regions: [],
              createdAt: DateTime.now(),
            ),
            isSelected: false,
            onTap: () {},
          ),
        ),
      );
    }

    if (templates.isEmpty) {
      return Center(
        child: Padding(
          padding: EdgeInsets.symmetric(vertical: AppSpacing.xxxl.h),
          child: Text(
            'No templates found',
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
        ),
      );
    }

    return GridView.builder(
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      gridDelegate: _gridDelegate,
      itemCount: templates.length,
      itemBuilder: (context, index) {
        final template = templates[index];
        return TemplateCard(
          template: template,
          isSelected: selectedIds.contains(template.id),
          onTap: () => onToggle(template.id),
        );
      },
    );
  }
}

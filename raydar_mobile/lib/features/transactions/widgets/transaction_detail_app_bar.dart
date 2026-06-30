import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/models/transaction.dart';

class TransactionDetailAppBar extends StatelessWidget
    implements PreferredSizeWidget {
  const TransactionDetailAppBar({
    required this.transaction,
    required this.isEditing,
    required this.onEditTapped,
    super.key,
  });

  final Transaction? transaction;
  final bool isEditing;
  final VoidCallback onEditTapped;

  @override
  Widget build(BuildContext context) {
    return AppBar(
      automaticallyImplyLeading: false,
      leading: GestureDetector(
        onTap: () => context.pop(),
        behavior: HitTestBehavior.opaque,
        child: Center(
          child: Icon(
            Icons.arrow_back,
            size: 24.r,
            color: context.colorScheme.primary,
          ),
        ),
      ),
      leadingWidth: 56.w,
      titleTextStyle: context.textTheme.titleMedium,
      title: Text(
        transaction?.merchantName ?? 'Transaction',
        overflow: TextOverflow.ellipsis,
      ),
      centerTitle: true,
      elevation: 0,
      scrolledUnderElevation: 0,
      backgroundColor: context.colorScheme.surface,
      surfaceTintColor: Colors.transparent,
      bottom: PreferredSize(
        preferredSize: const Size.fromHeight(1),
        child: Container(
          height: 1,
          color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      actions: [
        if (transaction != null && !isEditing)
          GestureDetector(
            onTap: onEditTapped,
            child: Padding(
              padding: EdgeInsets.only(right: AppSpacing.lg.w),
              child: Center(
                child: Text(
                  'Edit',
                  style: context.textTheme.bodyMedium?.copyWith(
                    fontWeight: FontWeight.w500,
                    color: AppColors.accentBlue,
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }

  @override
  Size get preferredSize => const Size.fromHeight(kToolbarHeight + 1);
}

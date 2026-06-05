import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_cubit.dart';

/// Grabber-row chrome: ✕ (only when the current state is dismissible) and an
/// optional Restore action.
class PaywallTopBar extends StatelessWidget {
  const PaywallTopBar({required this.onClose, this.onRestore, super.key});

  final VoidCallback onClose;
  final VoidCallback? onRestore;

  @override
  Widget build(BuildContext context) {
    final state = context.read<PlusPaywallCubit>().state;
    return Padding(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.sm.w),
      child: SizedBox(
        height: 44.h,
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            if (state.isDismissible)
              IconButton(
                onPressed: onClose,
                icon: Icon(Icons.close, color: context.colorScheme.primary),
                tooltip: 'Close',
              )
            else
              SizedBox(width: 44.w),
            if (onRestore != null)
              TextButton(onPressed: onRestore, child: const Text('Restore'))
            else
              SizedBox(width: 44.w),
          ],
        ),
      ),
    );
  }
}

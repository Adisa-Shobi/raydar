import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/bottom_nav_bar.dart';
import 'package:raydar_mobile/features/plus/screens/plus_paywall_screen.dart';
import 'package:raydar_mobile/features/plus/widgets/upgrade_prompt_banner.dart';
import 'package:raydar_mobile/features/plus/widgets/upgrade_prompt_modal.dart';

/// Wraps [child] in conversion-prompt orchestration — banner overlay or modal
/// sheet. Screens that must block prompts call
/// [ConversionPromptCubit.pausePresentation] on mount and [resumePresentation]
/// on dispose.
class ConversionPromptHost extends StatelessWidget {
  const ConversionPromptHost({required this.child, super.key});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return BlocListener<ConversionPromptCubit, ConversionPromptState>(
      listenWhen: (prev, curr) =>
          curr.pending != null && !curr.isPresenting && !curr.isPaused,
      listener: (context, _) => _maybePresent(context),
      child: BlocBuilder<ConversionPromptCubit, ConversionPromptState>(
        buildWhen: (prev, curr) => prev.active != curr.active,
        builder: (context, state) => Stack(
          children: [
            child,
            if (state.active?.style == PromptStyle.banner)
              Positioned(
                left: AppSpacing.lg.w,
                right: AppSpacing.lg.w,
                bottom: BottomNavBar.navBarClearance.h,
                child: UpgradePromptBanner(
                  request: state.active!,
                  onTap: () => _onBannerTap(context, state.active!),
                  onDismiss: () => _onBannerDismiss(state.active!),
                ),
              ),
          ],
        ),
      ),
    );
  }

  void _maybePresent(BuildContext context) {
    // Post-frame: avoid firing mid-router-redirect.
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      final cubit = sl<ConversionPromptCubit>();
      if (!context.mounted) {
        cubit.cancelPending();
        return;
      }
      final pending = cubit.state.pending;
      if (pending == null || cubit.state.isPaused) return;

      switch (pending.style) {
        case PromptStyle.banner:
          await cubit.beginPresenting();

        case PromptStyle.modal:
          final req = await cubit.beginPresenting();
          if (req == null) return;
          try {
            if (!context.mounted) return;
            final action = await showUpgradePromptModal(context, request: req);
            switch (action) {
              case UpgradePromptAction.upgrade:
                await cubit.confirmShown(req.triggerId);
                if (!context.mounted) return;
                await showPlusPaywall(
                  context,
                  contextLine: req.contextLine,
                  analyticsContext: req.triggerId,
                );
              case UpgradePromptAction.dismiss:
                await cubit.confirmShown(req.triggerId);
              case UpgradePromptAction.remindLater:
                await cubit.snooze(req.triggerId);
            }
          } finally {
            cubit.endPresenting();
          }
      }
    });
  }

  Future<void> _onBannerTap(BuildContext context, PromptRequest req) async {
    final cubit = sl<ConversionPromptCubit>();
    try {
      await cubit.confirmShown(req.triggerId);
      if (!context.mounted) return;
      await showPlusPaywall(
        context,
        contextLine: req.contextLine,
        analyticsContext: req.triggerId,
      );
    } finally {
      cubit.endPresenting();
    }
  }

  Future<void> _onBannerDismiss(PromptRequest req) async {
    final cubit = sl<ConversionPromptCubit>();
    try {
      await cubit.confirmShown(req.triggerId);
    } finally {
      cubit.endPresenting();
    }
  }
}

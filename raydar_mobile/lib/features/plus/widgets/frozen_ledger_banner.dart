import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/plus/screens/plus_paywall_screen.dart';
import 'package:raydar_mobile/features/plus/widgets/banner_card.dart';

/// Active once ingestion is actually gated for this user: enforcement is on
/// and they don't have Plus. Mirrors the backend condition in
/// `worker/ingestion/processjob.go` exactly, so the banner is never shown (or
/// hidden) out of step with what's really happening to their mail.
bool shouldFreezeLedger({required bool enforcementOn, required bool hasPlus}) =>
    enforcementOn && !hasPlus;

/// Top-of-dashboard banner for a lapsed trial: history stays visible, but new
/// mail has stopped importing. Self-hides unless the paywall and enforcement
/// flags are both on and the user has no Plus, so the dashboard can place it
/// unconditionally — mutually exclusive with [TrialBanner] by construction,
/// since a live trial always grants Plus.
class FrozenLedgerBanner extends StatelessWidget {
  const FrozenLedgerBanner({super.key});

  @override
  Widget build(BuildContext context) {
    // Hide the entry point when the flag is off rather than show-then-bounce.
    if (!sl<FeatureFlagsService>().isEnabled(Flag.plusPaywall)) {
      return const SizedBox.shrink();
    }

    final enforcementOn = sl<FeatureFlagsService>().isEnabled(
      Flag.enforceTrialGate,
    );
    final hasPlus = context.watch<EntitlementCubit>().state.hasPlus;
    if (!shouldFreezeLedger(enforcementOn: enforcementOn, hasPlus: hasPlus)) {
      return const SizedBox.shrink();
    }

    return _FrozenLedgerCard(
      onTap: () =>
          showPlusPaywall(context, analyticsContext: 'frozen_ledger_banner'),
    );
  }
}

class _FrozenLedgerCard extends StatelessWidget {
  const _FrozenLedgerCard({required this.onTap});

  static const double _iconSize = 22;
  static const double _chevronSize = 20;

  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return BannerCard(
      color: AppColors.confidenceMedium.withValues(alpha: 0.08),
      onTap: onTap,
      child: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.lg.w,
          vertical: AppSpacing.md.h,
        ),
        child: Row(
          children: [
            Icon(
              Icons.sync_disabled,
              size: _iconSize.r,
              color: AppColors.confidenceMedium,
            ),
            SizedBox(width: AppSpacing.md.w),
            Expanded(
              child: BannerText(
                title: 'Your trial has ended',
                titleColor: context.colorScheme.primary,
                subtitle:
                    "New transactions won't sync until you upgrade — your history is still here.",
                subtitleColor: context.colorScheme.onSurfaceVariant,
              ),
            ),
            SizedBox(width: AppSpacing.sm.w),
            Icon(
              Icons.chevron_right,
              size: _chevronSize.r,
              color: AppColors.confidenceMedium,
            ),
          ],
        ),
      ),
    );
  }
}

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_cubit.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_state.dart';
import 'package:raydar_mobile/features/plus/widgets/paywall_fine_print.dart';
import 'package:raydar_mobile/features/plus/widgets/paywall_hero.dart';
import 'package:raydar_mobile/features/plus/widgets/paywall_sticky_footer.dart';
import 'package:raydar_mobile/features/plus/widgets/paywall_top_bar.dart';
import 'package:raydar_mobile/features/plus/widgets/plan_selector.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_feature_list.dart';
import 'package:raydar_mobile/features/plus/widgets/trial_note.dart';

/// The hero → features → plan → CTA layout, shared by the loaded / purchasing /
/// failed states (which differ only in the footer CTA and an inline banner).
class PaywallOfferBody extends StatelessWidget {
  const PaywallOfferBody({required this.state, super.key});

  final PlusPaywallState state;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<PlusPaywallCubit>();
    final pkg = state.selectedPackage;
    final price = pkg?.storeProduct.priceString ?? '';
    final periodSuffix = state.plan == PlusPlan.annual ? '/yr' : '/mo';
    // Real intro-offer duration from RevenueCat, gated by the selected plan's
    // eligibility.
    final trialLabel = state.selectedTrialEligible ? freeTrialLabel(pkg) : null;
    final thenLabel = trialLabel != null
        ? 'then $price$periodSuffix'
        : '$price$periodSuffix';

    return Column(
      children: [
        PaywallTopBar(
          onClose: () => Navigator.of(context).pop(),
          // Suppress the duplicate restore in the already-purchased state — that
          // state surfaces a prominent "Restore purchases" CTA instead.
          onRestore:
              state.status == PlusPaywallStatus.loaded ||
                  (state.status == PlusPaywallStatus.failed &&
                      state.failureKind != PlusFailureKind.alreadyPurchased)
              ? cubit.restore
              : null,
        ),
        Expanded(
          child: SingleChildScrollView(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.lg.w,
              AppSpacing.sm.h,
              AppSpacing.lg.w,
              AppSpacing.xl.h,
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                PaywallHero(contextLine: state.contextLine),
                if (state.visibleFeatures.isNotEmpty) ...[
                  AppSpacing.verticalXl,
                  const SectionLabel("What's included"),
                  AppSpacing.verticalMd,
                  PlusFeatureList(features: state.visibleFeatures),
                ],
                AppSpacing.verticalXl,
                const SectionLabel('Choose your plan'),
                AppSpacing.verticalMd,
                PlanSelector(
                  monthly: state.monthlyPackage,
                  annual: state.annualPackage,
                  selected: state.plan,
                  savingsPercent: state.savingsPercent,
                  onSelect: cubit.selectPlan,
                ),
                if (trialLabel != null) ...[
                  AppSpacing.verticalLg,
                  TrialNote(label: trialLabel),
                ],
              ],
            ),
          ),
        ),
        if (state.status == PlusPaywallStatus.failed)
          Padding(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.lg.w,
              0,
              AppSpacing.lg.w,
              AppSpacing.sm.h,
            ),
            child: ErrorBanner(
              message: state.failureKind == PlusFailureKind.alreadyPurchased
                  ? 'You already own Plus. Restore your purchase to unlock it '
                        'on this device.'
                  : 'Something went wrong reaching the store. No charge was '
                        'made.',
            ),
          ),
        // One-shot benign notice (e.g. "nothing to restore"). Inline — a
        // SnackBar would render behind this tall modal sheet and be invisible.
        if (state.notice != null)
          Padding(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.lg.w,
              0,
              AppSpacing.lg.w,
              AppSpacing.sm.h,
            ),
            child: InfoBanner(message: state.notice!),
          ),
        PaywallStickyFooter(
          children: [
            AppButton(
              label: _ctaLabel(state, trialLabel),
              isLoading: state.isPurchasing,
              onPressed: _onCtaPressed(state, cubit),
            ),
            PaywallFinePrint(thenLabel: thenLabel),
          ],
        ),
      ],
    );
  }

  VoidCallback? _onCtaPressed(PlusPaywallState state, PlusPaywallCubit cubit) {
    if (state.status == PlusPaywallStatus.failed &&
        state.failureKind == PlusFailureKind.alreadyPurchased) {
      return cubit.restore;
    }
    return state.isPurchasing ? null : cubit.subscribe;
  }
}

/// CTA copy for the footer button, by state.
String _ctaLabel(PlusPaywallState state, String? trialLabel) {
  if (state.status == PlusPaywallStatus.failed) {
    return state.failureKind == PlusFailureKind.alreadyPurchased
        ? 'Restore purchases'
        : 'Try again';
  }
  return trialLabel != null ? 'Start $trialLabel free trial' : 'Subscribe now';
}

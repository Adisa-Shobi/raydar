import 'package:flutter/material.dart';
import 'package:flutter_app_lock/flutter_app_lock.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/theme/app_theme.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/lock/lock.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';
import 'package:raydar_mobile/features/lock/widgets/lock_gate.dart';
import 'package:raydar_mobile/features/lock/widgets/lock_privacy_cover.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/plus/screens/plus_paywall_screen.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/transaction_review/data/transaction_review_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class App extends StatelessWidget {
  const App({super.key});

  @override
  Widget build(BuildContext context) {
    return ScreenUtilInit(
      designSize: const Size(390, 884),
      minTextAdapt: true,
      builder: (_, child) {
        return MultiBlocProvider(
          providers: [
            BlocProvider.value(value: sl<AuthCubit>()),
            BlocProvider.value(value: sl<LockCubit>()),
            BlocProvider.value(value: sl<EntitlementCubit>()),
            BlocProvider.value(value: sl<ConversionPromptCubit>()),
            RepositoryProvider.value(value: sl<AuthRepository>()),
            RepositoryProvider.value(value: sl<OnboardingRepository>()),
            RepositoryProvider.value(value: sl<SenderRepository>()),
            RepositoryProvider.value(value: sl<TemplateSubmissionRepository>()),
            RepositoryProvider.value(value: sl<SettingsRepository>()),
            RepositoryProvider.value(value: sl<DashboardRepository>()),
            RepositoryProvider.value(value: sl<TransactionRepository>()),
            RepositoryProvider.value(value: sl<TransactionReviewRepository>()),
            RepositoryProvider.value(value: sl<LockRepository>()),
            RepositoryProvider.value(value: sl<BillingRepository>()),
          ],
          child: MaterialApp.router(
            title: 'Raydar',
            theme: AppTheme.light,
            debugShowCheckedModeBanner: false,
            routerConfig: sl<GoRouter>(),
            // AppLock paints the PIN/biometric lock as an overlay above the
            // router and re-locks on background after a grace period.
            builder: (context, child) =>
                BlocListener<ConversionPromptCubit, ConversionPromptState>(
                  listenWhen: (prev, curr) =>
                      curr.pending != null && !curr.isPresenting,
                  listener: (context, state) {
                    // post-frame so the listener never fires mid-router-redirect.
                    WidgetsBinding.instance.addPostFrameCallback((_) async {
                      final cubit = sl<ConversionPromptCubit>();
                      if (!context.mounted) {
                        cubit
                            .cancelPending(); // root unmounted — drop without recording
                        return;
                      }
                      final req = await cubit.beginPresenting();
                      if (req == null) {
                        return; // session cap exhausted — dropped.
                      }
                      try {
                        if (!context.mounted) {
                          return; // unmounted — no show recorded.
                        }
                        final didShow = await showPlusPaywall(
                          context,
                          contextLine: req.contextLine,
                        );
                        if (didShow) await cubit.confirmShown(req.triggerId);
                      } finally {
                        cubit.endPresenting();
                      }
                    });
                  },
                  child: AppLock(
                    initiallyEnabled: false,
                    initialBackgroundLockLatency:
                        LockConstants.backgroundLockLatency,
                    lockScreenBuilder: (_) => const PinUnlockScreen(),
                    inactiveBuilder: (_) => const LockPrivacyCover(),
                    builder: (_, _) => LockGate(child: child!),
                  ),
                ),
          ),
        );
      },
    );
  }
}

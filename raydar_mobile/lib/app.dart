import 'package:flutter/material.dart';
import 'package:flutter_app_lock/flutter_app_lock.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/native/pending_spend_drain_service.dart';
import 'package:raydar_mobile/core/theme/app_theme.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/budget/data/budget_repository.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';
import 'package:raydar_mobile/features/lock/lock.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';
import 'package:raydar_mobile/features/lock/widgets/lock_gate.dart';
import 'package:raydar_mobile/features/lock/widgets/lock_privacy_cover.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/features/plus/widgets/conversion_prompt_host.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';
import 'package:raydar_mobile/features/settings/data/account_repository.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/transaction_review/data/transaction_review_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class App extends StatefulWidget {
  const App({super.key});

  @override
  State<App> createState() => _AppState();
}

// Observer sits above AppLock so the drain still runs behind the lock screen.
class _AppState extends State<App> with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    sl<PendingSpendDrainService>().drain();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      sl<PendingSpendDrainService>().drain();
    }
  }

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
            RepositoryProvider.value(value: sl<JobRepository>()),
            RepositoryProvider.value(value: sl<OnboardingRepository>()),
            RepositoryProvider.value(value: sl<SenderRepository>()),
            RepositoryProvider.value(value: sl<TemplateSubmissionRepository>()),
            RepositoryProvider.value(value: sl<SettingsRepository>()),
            RepositoryProvider.value(value: sl<AccountRepository>()),
            RepositoryProvider.value(value: sl<DashboardRepository>()),
            RepositoryProvider.value(value: sl<BudgetRepository>()),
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
            // AppLock overlays the PIN screen on top of the router content.
            // ConversionPromptHost lives inside the unlocked content tree so
            // the banner cannot paint over the lock screen.
            builder: (context, child) => AppLock(
              initiallyEnabled: false,
              initialBackgroundLockLatency: LockConstants.backgroundLockLatency,
              lockScreenBuilder: (_) => const PinUnlockScreen(),
              inactiveBuilder: (_) => const LockPrivacyCover(),
              builder: (_, _) =>
                  LockGate(child: ConversionPromptHost(child: child!)),
            ),
          ),
        );
      },
    );
  }
}

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/theme/app_theme.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/lock/lock.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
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
            RepositoryProvider.value(value: sl<AuthRepository>()),
            RepositoryProvider.value(value: sl<OnboardingRepository>()),
            RepositoryProvider.value(value: sl<SenderRepository>()),
            RepositoryProvider.value(value: sl<TemplateSubmissionRepository>()),
            RepositoryProvider.value(value: sl<SettingsRepository>()),
            RepositoryProvider.value(value: sl<DashboardRepository>()),
            RepositoryProvider.value(value: sl<TransactionRepository>()),
            RepositoryProvider.value(value: sl<TransactionReviewRepository>()),
            RepositoryProvider.value(value: sl<LockRepository>()),
          ],
          child: MaterialApp.router(
            title: 'Raydar',
            theme: AppTheme.light,
            debugShowCheckedModeBanner: false,
            routerConfig: sl<GoRouter>(),
          ),
        );
      },
    );
  }
}

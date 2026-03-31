import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/onboarding/widgets/privacy_card.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';

class EmailConnectScreen extends StatelessWidget {
  const EmailConnectScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          EmailConnectCubit(repository: context.read<OnboardingRepository>()),
      child: const _EmailConnectView(),
    );
  }
}

class _EmailConnectView extends StatelessWidget {
  const _EmailConnectView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      bottomNavigationBar: const _BottomBar(),
      body: BlocConsumer<EmailConnectCubit, EmailConnectState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == EmailConnectStatus.done) {
            context.go(Routes.onboardingSenders);
          }
        },
        builder: (context, state) {
          final cubit = context.read<EmailConnectCubit>();
          final isLoading = state.status == EmailConnectStatus.loading;
          final isChecking = state.status == EmailConnectStatus.checking;

          Widget buildStepIndicator() {
            return const Center(child: StepIndicator(current: 1, total: 4));
          }

          Widget buildTitle() {
            return Text(
              'Connect your email',
              style: context.textTheme.headlineMedium?.copyWith(
                fontWeight: FontWeight.w700,
                color: context.colorScheme.primary,
              ),
              textAlign: TextAlign.center,
            );
          }

          Widget buildCheckingIndicator() {
            return Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                SizedBox(
                  width: 16.r,
                  height: 16.r,
                  child: const CircularProgressIndicator(strokeWidth: 2),
                ),
                SizedBox(width: AppSpacing.sm.w),
                Text(
                  'Checking connection status...',
                  style: context.textTheme.bodySmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            );
          }

          Widget buildAccounts() {
            return ConnectedAccountsList(
              providers: state.providers,
              connectedProviders: state.connectedProviders,
              onConnect: isLoading || isChecking
                  ? (_) {}
                  : cubit.connectProvider,
              connectingProvider: state.connectingProvider,
              isLoading: isLoading,
              isLoadingProviders: state.isLoadingProviders,
            );
          }

          Widget buildFooter() {
            return Text(
              'Your credentials are never stored.\n'
              'We use secure OAuth2 for all connections.',
              style: context.textTheme.labelSmall?.copyWith(
                color: context.colorScheme.onSurfaceVariant,
              ),
              textAlign: TextAlign.center,
            );
          }

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    AppSpacing.verticalXxxl,
                    buildStepIndicator(),
                    AppSpacing.verticalXl,
                    buildTitle(),
                    AppSpacing.verticalXxl,
                    if (state.status == EmailConnectStatus.failure &&
                        state.errorMessage != null) ...[
                      ErrorBanner(message: state.errorMessage!),
                      AppSpacing.verticalLg,
                    ],
                    if (isChecking) ...[
                      buildCheckingIndicator(),
                      AppSpacing.verticalLg,
                    ],
                    const PrivacyCard(),
                    AppSpacing.verticalXxl,
                    buildAccounts(),
                    AppSpacing.verticalXxl,
                    buildFooter(),
                    SizedBox(height: 100.h),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class _BottomBar extends StatelessWidget {
  const _BottomBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return BlocBuilder<EmailConnectCubit, EmailConnectState>(
      buildWhen: (prev, curr) =>
          prev.status != curr.status ||
          prev.connectedProviders != curr.connectedProviders,
      builder: (context, state) {
        final cubit = context.read<EmailConnectCubit>();
        final disabled =
            state.status == EmailConnectStatus.loading ||
            state.status == EmailConnectStatus.checking;

        return OnboardingBottomBar(
          child: Row(
            children: [
              TextButton(
                onPressed: disabled ? null : cubit.proceed,
                child: Text(
                  'Skip for now',
                  style: context.textTheme.bodyMedium?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ),
              const Spacer(),
              if (state.connectedProviders.isNotEmpty)
                AppButton(
                  label: 'Next',
                  onPressed: disabled ? null : cubit.proceed,
                ),
            ],
          ),
        );
      },
    );
  }
}

import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_step_header.dart';
import 'package:raydar_mobile/features/onboarding/widgets/privacy_card.dart';

class EmailConnectScreen extends StatelessWidget {
  const EmailConnectScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => EmailConnectCubit(
        repository: context.read<OnboardingRepository>(),
        jobRepository: context.read<JobRepository>(),
        appEventBus: sl<AppEventBus>(),
        jobPoller: sl<JobPoller>(),
        triggerScanOnSuccess: false,
      ),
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
            context.go(Routes.onboardingPreferences);
          }
        },
        builder: (context, state) {
          final cubit = context.read<EmailConnectCubit>();
          final isLoading = state.status == EmailConnectStatus.loading;
          final isChecking = state.status == EmailConnectStatus.checking;

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    AppSpacing.verticalXxxl,
                    OnboardingStepHeader(
                      step: 2,
                      onBack: () => context.go(Routes.onboarding),
                    ),
                    AppSpacing.verticalXl,
                    const _Title(),
                    AppSpacing.verticalXxl,
                    if (state.status == EmailConnectStatus.failure &&
                        state.errorMessage != null) ...[
                      ErrorBanner(message: state.errorMessage!),
                      AppSpacing.verticalLg,
                    ],
                    if (isChecking) ...[
                      const InlineProgressIndicator(
                        message: 'Checking connection status...',
                      ),
                      AppSpacing.verticalLg,
                    ],
                    const PrivacyCard(),
                    AppSpacing.verticalXxl,
                    ConnectedAccountsList(
                      providers: state.providers,
                      connectedProviders: state.connectedProviders,
                      onConnect: isLoading || isChecking
                          ? (_) {}
                          : cubit.connectProvider,
                      onDisconnect: (code) {
                        final provider = state.providers
                            .where((p) => p.code == code)
                            .firstOrNull;
                        if (provider == null) return;
                        unawaited(
                          _confirmAndDisconnect(context, cubit, provider),
                        );
                      },
                      connectingProvider: state.connectingProvider,
                      disconnectingProvider: state.disconnectingProvider,
                      isLoading: isLoading,
                      isLoadingProviders: state.isLoadingProviders,
                    ),
                    AppSpacing.verticalXxl,
                    const OAuthSecureFooter(),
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

Future<void> _confirmAndDisconnect(
  BuildContext context,
  EmailConnectCubit cubit,
  EmailProvider provider,
) async {
  final confirmed = await _showDisconnectSheet(context, provider);
  if (confirmed && context.mounted) {
    unawaited(cubit.disconnectProvider(provider.code));
  }
}

Future<bool> _showDisconnectSheet(
  BuildContext context,
  EmailProvider provider,
) {
  final colors = context.colorScheme;
  return showConfirmationSheet(
    context: context,
    icon: Icons.link_off_rounded,
    title: 'Disconnect ${provider.name}?',
    messageSpans: [
      const TextSpan(
        text: 'Raydar will no longer be able to scan emails from ',
      ),
      TextSpan(
        text: provider.name,
        style: TextStyle(fontWeight: FontWeight.w600, color: colors.primary),
      ),
      const TextSpan(text: '. You can reconnect at any time.'),
    ],
    confirmLabel: 'Disconnect ${provider.name}',
    cancelLabel: 'Keep Connected',
  );
}

class _Title extends StatelessWidget {
  const _Title();

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Text(
          'Connect email to find receipts',
          style: context.textTheme.headlineMedium?.copyWith(
            fontWeight: FontWeight.w700,
            color: context.colorScheme.primary,
          ),
          textAlign: TextAlign.center,
        ),
        SizedBox(height: AppSpacing.sm.h),
        Text(
          'Link your email so Raydar can locate transactions from the services you selected.',
          style: context.textTheme.bodyMedium?.copyWith(
            color: context.colorScheme.onSurfaceVariant,
          ),
          textAlign: TextAlign.center,
        ),
      ],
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

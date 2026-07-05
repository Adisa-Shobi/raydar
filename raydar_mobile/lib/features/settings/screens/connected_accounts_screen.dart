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
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';

class ConnectedAccountsScreen extends StatelessWidget {
  const ConnectedAccountsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => EmailConnectCubit(
        repository: context.read<OnboardingRepository>(),
        jobRepository: context.read<JobRepository>(),
        appEventBus: sl<AppEventBus>(),
        jobPoller: sl<JobPoller>(),
      ),
      child: const _ConnectedAccountsView(),
    );
  }
}

class _ConnectedAccountsView extends StatelessWidget {
  const _ConnectedAccountsView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Email',
      showBackButton: true,
      body: BlocConsumer<EmailConnectCubit, EmailConnectState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == EmailConnectStatus.failure &&
              state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          final cubit = context.read<EmailConnectCubit>();
          final isLoading = state.status == EmailConnectStatus.loading;
          final isChecking = state.status == EmailConnectStatus.checking;
          final isScanning = state.status == EmailConnectStatus.scanning;

          return SingleChildScrollView(
            child: Padding(
              padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  AppSpacing.verticalXl,
                  if (isChecking) ...[
                    const InlineProgressIndicator(
                      message: 'Checking connection status...',
                    ),
                    AppSpacing.verticalLg,
                  ],
                  if (isScanning) ...[
                    LinearStatusIndicator(
                      title: 'Scanning inbox...',
                      subtitle:
                          'Processed ${state.scanProcessedMessages} messages',
                      progress: state.scanProgress / 100.0,
                      disclaimer:
                          'You can safely leave this screen. Scanning will continue in the background.',
                    ),
                    AppSpacing.verticalLg,
                  ],
                  ActionBanner(
                    message:
                        'Manage tracked services or request a new bank in Manage Banks.',
                    actionLabel: 'Banks',
                    icon: Icons.account_balance_outlined,
                    onAction: () => context.push(SettingsRoutes.manageSenders),
                  ),
                  AppSpacing.verticalXl,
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
                  AppSpacing.verticalXl,
                ],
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

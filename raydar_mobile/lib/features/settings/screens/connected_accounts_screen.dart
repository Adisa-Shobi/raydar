import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';

class ConnectedAccountsScreen extends StatelessWidget {
  const ConnectedAccountsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          EmailConnectCubit(repository: context.read<OnboardingRepository>()),
      child: const _ConnectedAccountsView(),
    );
  }
}

class _ConnectedAccountsView extends StatelessWidget {
  const _ConnectedAccountsView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Connected Accounts',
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

          Widget buildCheckingIndicator() {
            return Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                SizedBox(
                  width: 16.r,
                  height: 16.r,
                  child: const CircularProgressIndicator(strokeWidth: 2),
                ),
                AppSpacing.horizontalSm,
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
              onDisconnect: (code) async {
                final provider = state.providers
                    .where((p) => p.code == code)
                    .firstOrNull;
                if (provider == null) return;

                final confirmed = await _showDisconnectSheet(context, provider);
                if (confirmed && context.mounted) {
                  cubit.disconnectProvider(code);
                }
              },
              connectingProvider: state.connectingProvider,
              disconnectingProvider: state.disconnectingProvider,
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
            child: Padding(
              padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  AppSpacing.verticalXl,
                  if (isChecking) ...[
                    buildCheckingIndicator(),
                    AppSpacing.verticalLg,
                  ],
                  buildAccounts(),
                  AppSpacing.verticalXxl,
                  buildFooter(),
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

Future<bool> _showDisconnectSheet(
  BuildContext context,
  EmailProvider provider,
) async {
  final colors = context.colorScheme;
  final text = context.textTheme;

  final result = await showModalBottomSheet<bool>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    useRootNavigator: true,
    builder: (sheetContext) {
      return Container(
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.vertical(top: Radius.circular(32.r)),
        ),
        child: SafeArea(
          child: Padding(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.xl.w,
              0,
              AppSpacing.xl.w,
              AppSpacing.xl.h,
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const DragHandle(),

                AppSpacing.verticalLg,

                // Icon
                Container(
                  width: 64.r,
                  height: 64.r,
                  decoration: BoxDecoration(
                    color: colors.error.withValues(alpha: 0.1),
                    shape: BoxShape.circle,
                  ),
                  child: Icon(
                    Icons.link_off_rounded,
                    color: colors.error,
                    size: 32.r,
                  ),
                ),

                AppSpacing.verticalLg,

                // Title
                Text(
                  'Disconnect ${provider.name}?',
                  style: text.titleLarge?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: colors.primary,
                  ),
                ),

                AppSpacing.verticalSm,

                // Description
                Padding(
                  padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
                  child: RichText(
                    textAlign: TextAlign.center,
                    text: TextSpan(
                      style: text.bodyMedium?.copyWith(
                        color: colors.onSurfaceVariant,
                        height: 1.5,
                      ),
                      children: [
                        const TextSpan(
                          text:
                              'Raydar will no longer be able to scan emails from ',
                        ),
                        TextSpan(
                          text: provider.name,
                          style: TextStyle(
                            fontWeight: FontWeight.w600,
                            color: colors.primary,
                          ),
                        ),
                        const TextSpan(
                          text: '. You can reconnect at any time.',
                        ),
                      ],
                    ),
                  ),
                ),

                AppSpacing.verticalXxl,

                // Disconnect button
                SizedBox(
                  width: double.infinity,
                  child: FilledButton(
                    onPressed: () => Navigator.pop(sheetContext, true),
                    style: FilledButton.styleFrom(
                      backgroundColor: colors.error,
                      foregroundColor: colors.onError,
                    ),
                    child: Text('Disconnect ${provider.name}'),
                  ),
                ),

                AppSpacing.verticalMd,

                // Keep button
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton(
                    onPressed: () => Navigator.pop(sheetContext, false),
                    child: const Text('Keep Connected'),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    },
  );
  return result ?? false;
}

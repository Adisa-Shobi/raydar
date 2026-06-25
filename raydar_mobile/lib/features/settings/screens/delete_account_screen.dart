import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/widgets/otp_input_field.dart';
import 'package:raydar_mobile/features/settings/cubit/delete_account_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/delete_account_state.dart';
import 'package:raydar_mobile/features/settings/data/account_repository.dart';

class DeleteAccountScreen extends StatelessWidget {
  const DeleteAccountScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final user = context.read<AuthCubit>().state.user;
    if (user == null) return const SizedBox.shrink();
    return BlocProvider(
      create: (_) => DeleteAccountCubit(
        repository: context.read<AccountRepository>(),
        authCubit: context.read<AuthCubit>(),
        hasPassword: user.hasPassword,
      ),
      child: const _DeleteAccountView(),
    );
  }
}

class _DeleteAccountView extends StatefulWidget {
  const _DeleteAccountView();

  @override
  State<_DeleteAccountView> createState() => _DeleteAccountViewState();
}

class _DeleteAccountViewState extends State<_DeleteAccountView> {
  late final TextEditingController _passwordController;
  late final TextEditingController _otpController;

  @override
  void initState() {
    super.initState();
    _passwordController = TextEditingController();
    _otpController = TextEditingController();
  }

  @override
  void dispose() {
    _passwordController.dispose();
    _otpController.dispose();
    super.dispose();
  }

  Future<void> _showConfirmSheet(BuildContext context) async {
    final cubit = context.read<DeleteAccountCubit>();
    final confirmed = await showConfirmationSheet(
      context: context,
      icon: Icons.delete_forever_outlined,
      title: 'Delete account?',
      message:
          'Your account will be permanently deleted within 30 days. '
          'You can restore it any time before then by signing back in.',
      confirmLabel: 'Delete account',
      cancelLabel: 'Keep account',
      isDestructive: true,
    );
    if (confirmed == true && context.mounted) {
      cubit.deleteAccount();
    }
  }

  @override
  Widget build(BuildContext context) {
    return BlocListener<DeleteAccountCubit, DeleteAccountState>(
      listenWhen: (prev, curr) => prev.status != curr.status,
      listener: (context, state) {
        if (state.status == DeleteAccountStatus.failure) {
          _otpController.clear();
          context.read<DeleteAccountCubit>().otpChanged('');
        }
        // Success: AuthCubit.logout() triggers unauthenticated → router redirects.
      },
      child: AppScaffold(
        title: 'Delete Account',
        body: BlocBuilder<DeleteAccountCubit, DeleteAccountState>(
          builder: (context, state) {
            final cubit = context.read<DeleteAccountCubit>();
            final isLoading = state.status == DeleteAccountStatus.loading;

            return SingleChildScrollView(
              padding: EdgeInsets.fromLTRB(
                AppSpacing.xl.w,
                AppSpacing.xl.h,
                AppSpacing.xl.w,
                AppSpacing.xxxl.h,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const _WhatHappensSection(),
                  AppSpacing.verticalXl,
                  const _SubscriptionCallout(),
                  AppSpacing.verticalXl,
                  if (state.errorMessage != null) ...[
                    ErrorBanner(message: state.errorMessage!),
                    AppSpacing.verticalLg,
                  ],
                  if (cubit.hasPassword)
                    _PasswordSection(
                      controller: _passwordController,
                      cubit: cubit,
                      state: state,
                    )
                  else
                    _OtpSection(
                      controller: _otpController,
                      cubit: cubit,
                      state: state,
                    ),
                  AppSpacing.verticalXl,
                  SizedBox(
                    width: double.infinity,
                    child: _DestructiveButton(
                      label: 'Delete Account',
                      isLoading: isLoading,
                      enabled: cubit.hasPassword
                          ? state.password.isNotEmpty && !isLoading
                          : state.otp.length == 6 && !isLoading,
                      onPressed: () => _showConfirmSheet(context),
                    ),
                  ),
                ],
              ),
            );
          },
        ),
      ),
    );
  }
}

class _WhatHappensSection extends StatelessWidget {
  const _WhatHappensSection();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SectionLabel('What happens'),
        AppSpacing.verticalMd,
        _BulletItem(
          icon: Icons.logout,
          text: "You're signed out on all devices immediately.",
          colors: colors,
        ),
        AppSpacing.verticalSm,
        _BulletItem(
          icon: Icons.schedule,
          text: 'Your data is permanently erased within 30 days of deletion.',
          colors: colors,
        ),
        AppSpacing.verticalSm,
        _BulletItem(
          icon: Icons.restore,
          text:
              'You can restore your account any time before the deletion date by signing back in.',
          colors: colors,
        ),
      ],
    );
  }
}

class _BulletItem extends StatelessWidget {
  const _BulletItem({
    required this.icon,
    required this.text,
    required this.colors,
  });

  final IconData icon;
  final String text;
  final ColorScheme colors;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(icon, size: 16.r, color: colors.onSurfaceVariant),
        SizedBox(width: AppSpacing.sm.w),
        Expanded(
          child: Text(
            text,
            style: context.textTheme.bodyMedium?.copyWith(
              color: colors.onSurfaceVariant,
            ),
          ),
        ),
      ],
    );
  }
}

class _SubscriptionCallout extends StatelessWidget {
  const _SubscriptionCallout();

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: EdgeInsets.all(AppSpacing.md.w),
      decoration: BoxDecoration(
        color: AppColors.confidenceMedium.withAlpha(26),
        border: Border.all(color: AppColors.confidenceMedium.withAlpha(80)),
        borderRadius: BorderRadius.circular(AppSpacing.sm.r),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            Icons.warning_amber_outlined,
            size: 18.r,
            color: AppColors.confidenceMedium,
          ),
          SizedBox(width: AppSpacing.sm.w),
          Expanded(
            child: Text(
              'Deleting your Raydar account does not cancel any active App Store or Google Play subscription. Please cancel those separately.',
              style: context.textTheme.bodySmall?.copyWith(
                color: context.colorScheme.onSurface,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _PasswordSection extends StatelessWidget {
  const _PasswordSection({
    required this.controller,
    required this.cubit,
    required this.state,
  });

  final TextEditingController controller;
  final DeleteAccountCubit cubit;
  final DeleteAccountState state;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SectionLabel('Confirm with your password'),
        AppSpacing.verticalMd,
        AppTextField(
          controller: controller,
          hint: 'Password',
          obscureText: state.obscurePassword,
          onChanged: cubit.passwordChanged,
          suffixIcon: GestureDetector(
            onTap: cubit.togglePasswordVisibility,
            child: Icon(
              state.obscurePassword
                  ? Icons.visibility_outlined
                  : Icons.visibility_off_outlined,
              size: 20.r,
            ),
          ),
        ),
      ],
    );
  }
}

class _OtpSection extends StatelessWidget {
  const _OtpSection({
    required this.controller,
    required this.cubit,
    required this.state,
  });

  final TextEditingController controller;
  final DeleteAccountCubit cubit;
  final DeleteAccountState state;

  @override
  Widget build(BuildContext context) {
    final showOtpField =
        state.status == DeleteAccountStatus.codeSent ||
        state.status == DeleteAccountStatus.loading ||
        state.status == DeleteAccountStatus.failure;
    final isSending = state.status == DeleteAccountStatus.sendingCode;
    final cooldown = state.resendCooldownSeconds;
    final colors = context.colorScheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SectionLabel('Confirm with a code'),
        AppSpacing.verticalMd,
        if (!showOtpField)
          SizedBox(
            width: double.infinity,
            child: OutlinedButton(
              onPressed: isSending ? null : cubit.requestCode,
              child: isSending
                  ? SizedBox(
                      width: 18.r,
                      height: 18.r,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Text('Email me a code'),
            ),
          )
        else ...[
          Text(
            'We emailed a 6-digit code to your account email.',
            style: context.textTheme.bodySmall?.copyWith(
              color: colors.onSurfaceVariant,
            ),
          ),
          AppSpacing.verticalMd,
          OtpInputField(
            controller: controller,
            onCompleted: cubit.otpChanged,
            onChanged: (value) {
              if (value.length < 6) cubit.otpChanged('');
            },
          ),
          AppSpacing.verticalSm,
          Row(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              TextButton(
                onPressed: cooldown > 0 ? null : cubit.requestCode,
                child: Text(
                  cooldown > 0 ? 'Resend in ${cooldown}s' : 'Resend code',
                  style: context.textTheme.labelMedium?.copyWith(
                    color: cooldown > 0
                        ? colors.onSurfaceVariant
                        : colors.primary,
                  ),
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

class _DestructiveButton extends StatelessWidget {
  const _DestructiveButton({
    required this.label,
    required this.onPressed,
    required this.isLoading,
    required this.enabled,
  });

  final String label;
  final VoidCallback? onPressed;
  final bool isLoading;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return FilledButton(
      onPressed: enabled && !isLoading ? onPressed : null,
      style: FilledButton.styleFrom(
        backgroundColor: colors.error,
        foregroundColor: colors.onError,
        disabledBackgroundColor: colors.errorContainer.withAlpha(120),
        disabledForegroundColor: colors.onErrorContainer.withAlpha(120),
      ),
      child: isLoading
          ? SizedBox(
              width: 20.r,
              height: 20.r,
              child: CircularProgressIndicator(
                strokeWidth: 2,
                color: colors.onError,
              ),
            )
          : Text(label),
    );
  }
}

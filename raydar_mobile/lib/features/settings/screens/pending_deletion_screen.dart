import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/utils/date_formatter.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/features/auth/widgets/password_text_field.dart';
import 'package:raydar_mobile/features/settings/cubit/pending_deletion_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/pending_deletion_state.dart';

class PendingDeletionScreen extends StatelessWidget {
  const PendingDeletionScreen({
    required this.purgeAt,
    required this.provider,
    required this.email,
    super.key,
  });

  final DateTime purgeAt;
  final String provider;
  final String email;

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => PendingDeletionCubit(
        repository: context.read<AuthRepository>(),
        authCubit: context.read<AuthCubit>(),
        socialAuthService: sl<SocialAuthService>(),
      ),
      child: _PendingDeletionView(
        purgeAt: purgeAt,
        provider: provider,
        email: email,
      ),
    );
  }
}

class _PendingDeletionView extends StatelessWidget {
  const _PendingDeletionView({
    required this.purgeAt,
    required this.provider,
    required this.email,
  });

  final DateTime purgeAt;
  final String provider;
  final String email;

  bool get _isPasswordAccount => provider == 'custom';

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocConsumer<PendingDeletionCubit, PendingDeletionState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          // Success navigation is handled by AuthCubit state change propagating to Router
        },
        builder: (context, state) {
          return SafeArea(
            child: SingleChildScrollView(
              padding: EdgeInsets.symmetric(
                horizontal: AppSpacing.xl.w,
                vertical: AppSpacing.xxxl.h,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  _PendingDeletionHeader(purgeAt: purgeAt),
                  AppSpacing.verticalXl,
                  _DaysRemainingCard(daysRemaining: daysUntil(purgeAt)),
                  AppSpacing.verticalXl,
                  const TintedCallout(
                    message:
                        'You can restore your account any time before the deletion date by signing back in and confirming.',
                  ),
                  if (state.errorMessage != null)
                    _PendingDeletionErrorBanner(message: state.errorMessage!),
                  if (_isPasswordAccount && state.showPasswordField)
                    const _PasswordRestoreSection(),
                  AppSpacing.verticalXxl,
                  _ActionButtons(
                    isPasswordAccount: _isPasswordAccount,
                    email: email,
                    provider: provider,
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

class _PendingDeletionHeader extends StatelessWidget {
  const _PendingDeletionHeader({required this.purgeAt});

  final DateTime purgeAt;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(
          Icons.schedule_outlined,
          size: 40.r,
          color: colors.onSurfaceVariant,
        ),
        AppSpacing.verticalLg,
        Text(
          'Deletion scheduled',
          style: context.textTheme.headlineSmall?.copyWith(
            fontWeight: FontWeight.w700,
          ),
        ),
        AppSpacing.verticalSm,
        Text(
          'Your account is scheduled for permanent deletion on ${formatPurgeDate(purgeAt)}.',
          style: context.textTheme.bodyMedium?.copyWith(
            color: colors.onSurfaceVariant,
          ),
        ),
      ],
    );
  }
}

class _PendingDeletionErrorBanner extends StatelessWidget {
  const _PendingDeletionErrorBanner({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        AppSpacing.verticalLg,
        ErrorBanner(message: message),
      ],
    );
  }
}

class _PasswordRestoreSection extends StatelessWidget {
  const _PasswordRestoreSection();

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<PendingDeletionCubit>();
    final state = context.watch<PendingDeletionCubit>().state;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        AppSpacing.verticalXl,
        const SectionLabel('Restore with your password'),
        AppSpacing.verticalMd,
        PasswordTextField(
          label: 'Password',
          hint: 'Enter password',
          obscureText: state.obscurePassword,
          onChanged: cubit.passwordChanged,
          onToggleVisibility: cubit.togglePasswordVisibility,
        ),
      ],
    );
  }
}

class _ActionButtons extends StatelessWidget {
  const _ActionButtons({
    required this.isPasswordAccount,
    required this.email,
    required this.provider,
  });

  final bool isPasswordAccount;
  final String email;
  final String provider;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<PendingDeletionCubit>();
    final state = context.watch<PendingDeletionCubit>().state;
    final isLoading = state.status == PendingDeletionStatus.loading;

    void Function()? onPressed;

    if (isLoading) {
      onPressed = null;
    } else if (isPasswordAccount) {
      if (state.showPasswordField) {
        onPressed = state.password.isEmpty
            ? null
            : () => cubit.restoreWithPassword(email);
      } else {
        onPressed = cubit.showPasswordField;
      }
    } else {
      onPressed = () => cubit.restoreWithSocial(provider);
    }

    return Column(
      children: [
        SizedBox(
          width: double.infinity,
          child: AppButton(
            label: 'Restore account',
            isLoading: isLoading,
            onPressed: onPressed,
          ),
        ),
        AppSpacing.verticalMd,
        SizedBox(
          width: double.infinity,
          child: AppButton(
            variant: AppButtonVariant.text,
            label: 'Keep deleting',
            onPressed: isLoading ? null : cubit.keepDeleting,
          ),
        ),
      ],
    );
  }
}

class _DaysRemainingCard extends StatelessWidget {
  const _DaysRemainingCard({required this.daysRemaining});

  final int daysRemaining;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      width: double.infinity,
      padding: EdgeInsets.all(AppSpacing.lg.w),
      decoration: BoxDecoration(
        color: colors.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(12.r),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '$daysRemaining',
            style: context.textTheme.displaySmall?.copyWith(
              fontWeight: FontWeight.w700,
              color: colors.onSurface,
            ),
          ),
          Text(
            daysRemaining == 1 ? 'day remaining' : 'days remaining',
            style: context.textTheme.bodySmall?.copyWith(
              color: colors.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}

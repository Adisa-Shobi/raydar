import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/forgot_password_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/forgot_password_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_footer.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_header.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_nav_link.dart';
import 'package:raydar_mobile/features/auth/widgets/otp_input_field.dart';

class ForgotPasswordScreen extends StatelessWidget {
  const ForgotPasswordScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          ForgotPasswordCubit(repository: context.read<AuthRepository>()),
      child: const _ForgotPasswordView(),
    );
  }
}

class _ForgotPasswordView extends StatefulWidget {
  const _ForgotPasswordView();

  @override
  State<_ForgotPasswordView> createState() => _ForgotPasswordViewState();
}

class _ForgotPasswordViewState extends State<_ForgotPasswordView> {
  late final TextEditingController _pinController;

  @override
  void initState() {
    super.initState();
    _pinController = TextEditingController();
  }

  @override
  void dispose() {
    _pinController.dispose();
    super.dispose();
  }

  bool _isInCodePhase(ForgotPasswordState state) {
    return state.codeSent && state.status != ForgotPasswordStatus.initial;
  }

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocConsumer<ForgotPasswordCubit, ForgotPasswordState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == ForgotPasswordStatus.verified) {
            context.go(Routes.resetPassword, extra: state.resetToken);
          }
        },
        builder: (context, state) {
          if (_isInCodePhase(state)) {
            return _buildCodeSentPhase(context, state);
          }
          return _buildEmailPhase(context, state);
        },
      ),
    );
  }

  Widget _buildEmailPhase(BuildContext context, ForgotPasswordState state) {
    final cubit = context.read<ForgotPasswordCubit>();
    final isSending = state.status == ForgotPasswordStatus.sending;

    Widget buildErrorBanner() {
      return ErrorBanner(message: state.errorMessage!);
    }

    Widget buildEmailField() {
      return AppTextField(
        label: 'Email Address',
        hint: 'name@company.com',
        keyboardType: TextInputType.emailAddress,
        onChanged: cubit.emailChanged,
      );
    }

    Widget buildSubmitButton() {
      return SizedBox(
        width: double.infinity,
        child: AppButton(
          onPressed: isSending || !state.isEmailValid
              ? null
              : cubit.requestReset,
          label: 'Send Reset Code',
          isLoading: isSending,
        ),
      );
    }

    Widget buildBackToLogin() {
      return AuthNavLink(
        promptText: '',
        actionText: 'Back to Log In',
        onTap: () => context.go(Routes.login),
      );
    }

    return SingleChildScrollView(
      child: SafeArea(
        child: Padding(
          padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const AuthHeader(
                title: 'Reset your password',
                subtitle: 'Enter your email and we\'ll send you a reset code',
              ),
              if (state.status == ForgotPasswordStatus.failure &&
                  state.errorMessage != null) ...[
                buildErrorBanner(),
                AppSpacing.verticalLg,
              ],
              buildEmailField(),
              AppSpacing.verticalXl,
              buildSubmitButton(),
              AppSpacing.verticalXxl,
              buildBackToLogin(),
              const AuthFooter(),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildCodeSentPhase(BuildContext context, ForgotPasswordState state) {
    final cubit = context.read<ForgotPasswordCubit>();
    final isVerifying = state.status == ForgotPasswordStatus.verifying;

    Widget buildErrorBanner() {
      return ErrorBanner(message: state.errorMessage!);
    }

    Widget buildOtpField() {
      return OtpInputField(
        controller: _pinController,
        onCompleted: cubit.verifyCode,
        enabled: !isVerifying,
      );
    }

    Widget buildContinueButton() {
      return SizedBox(
        width: double.infinity,
        child: AppButton(
          onPressed: isVerifying || _pinController.text.length != 6
              ? null
              : () => cubit.verifyCode(_pinController.text),
          label: 'Continue',
          isLoading: isVerifying,
        ),
      );
    }

    Widget buildResendSection() {
      return Column(
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                "Didn't receive the email? ",
                style: context.textTheme.bodySmall?.copyWith(
                  color: context.colorScheme.primary.withValues(alpha: 0.6),
                ),
              ),
              GestureDetector(
                onTap: state.canResend ? cubit.resendCode : null,
                child: Text(
                  'Resend',
                  style: context.textTheme.bodySmall?.copyWith(
                    color: state.canResend
                        ? AppColors.accentBlue
                        : context.colorScheme.primary.withValues(alpha: 0.3),
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ],
          ),
          if (state.resendCooldown > 0) ...[
            AppSpacing.verticalSm,
            Text(
              'Resend in ${state.resendCooldown}s',
              style: context.textTheme.labelSmall?.copyWith(
                color: context.colorScheme.primary.withValues(alpha: 0.4),
              ),
            ),
          ],
        ],
      );
    }

    Widget buildChangeEmail() {
      return AuthNavLink(
        promptText: '',
        actionText: 'Change email',
        onTap: () {
          _pinController.clear();
          cubit.goBackToEmail();
        },
      );
    }

    return SingleChildScrollView(
      child: SafeArea(
        child: Padding(
          padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const AuthHeader(
                title: 'Reset your password',
                subtitle:
                    'If an account with that email exists, we\'ve sent a 6-digit reset code. Check your inbox.',
              ),
              if (state.status == ForgotPasswordStatus.failure &&
                  state.errorMessage != null) ...[
                buildErrorBanner(),
                AppSpacing.verticalLg,
              ],
              buildOtpField(),
              AppSpacing.verticalXl,
              buildContinueButton(),
              AppSpacing.verticalXl,
              buildResendSection(),
              AppSpacing.verticalXxl,
              buildChangeEmail(),
              const AuthFooter(),
            ],
          ),
        ),
      ),
    );
  }
}

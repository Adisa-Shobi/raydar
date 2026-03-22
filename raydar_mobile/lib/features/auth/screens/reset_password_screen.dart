import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/reset_password_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/reset_password_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_footer.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_header.dart';
import 'package:raydar_mobile/features/auth/widgets/password_strength_indicator.dart';
import 'package:raydar_mobile/features/auth/widgets/password_text_field.dart';

class ResetPasswordScreen extends StatelessWidget {
  const ResetPasswordScreen({required this.resetToken, super.key});

  final String resetToken;

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => ResetPasswordCubit(
        repository: context.read<AuthRepository>(),
        resetToken: resetToken,
      ),
      child: const _ResetPasswordView(),
    );
  }
}

class _ResetPasswordView extends StatelessWidget {
  const _ResetPasswordView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocConsumer<ResetPasswordCubit, ResetPasswordState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == ResetPasswordStatus.success) {
            context.go(Routes.login);
          }
        },
        builder: (context, state) {
          final cubit = context.read<ResetPasswordCubit>();
          final isLoading = state.status == ResetPasswordStatus.loading;

          Widget buildErrorBanner() {
            return ErrorBanner(message: state.errorMessage!);
          }

          Widget buildPasswordSection() {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                PasswordTextField(
                  label: 'New Password',
                  hint: 'Enter new password',
                  obscureText: state.obscurePassword,
                  onChanged: cubit.passwordChanged,
                  onToggleVisibility: cubit.togglePasswordVisibility,
                ),
                PasswordStrengthIndicator(strength: state.passwordStrength),
              ],
            );
          }

          Widget buildConfirmPasswordField() {
            return PasswordTextField(
              label: 'Confirm Password',
              hint: 'Repeat new password',
              obscureText: state.obscureConfirmPassword,
              onChanged: cubit.confirmPasswordChanged,
              onToggleVisibility: cubit.toggleConfirmPasswordVisibility,
            );
          }

          Widget buildSubmitButton() {
            return SizedBox(
              width: double.infinity,
              child: AppButton(
                onPressed: isLoading || !state.isFormValid
                    ? null
                    : cubit.resetPassword,
                label: 'Reset Password',
                isLoading: isLoading,
              ),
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
                      title: 'Create new password',
                      subtitle:
                          'Your new password must be different from previously used passwords',
                    ),
                    if (state.status == ResetPasswordStatus.failure &&
                        state.errorMessage != null) ...[
                      buildErrorBanner(),
                      AppSpacing.verticalLg,
                    ],
                    buildPasswordSection(),
                    AppSpacing.verticalLg,
                    buildConfirmPasswordField(),
                    AppSpacing.verticalXl,
                    buildSubmitButton(),
                    const AuthFooter(),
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

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/email_verification_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/email_verification_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_footer.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_header.dart';
import 'package:raydar_mobile/features/auth/widgets/otp_input_field.dart';

class EmailVerificationScreen extends StatelessWidget {
  const EmailVerificationScreen({required this.email, super.key});

  final String email;

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => EmailVerificationCubit(
        repository: context.read<AuthRepository>(),
        email: email,
      ),
      child: const _EmailVerificationView(),
    );
  }
}

class _EmailVerificationView extends StatefulWidget {
  const _EmailVerificationView();

  @override
  State<_EmailVerificationView> createState() => _EmailVerificationViewState();
}

class _EmailVerificationViewState extends State<_EmailVerificationView> {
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

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocConsumer<EmailVerificationCubit, EmailVerificationState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == EmailVerificationStatus.success) {
            context.go(Routes.login);
          } else if (state.status == EmailVerificationStatus.failure) {
            _pinController.clear();
          }
        },
        builder: (context, state) {
          final cubit = context.read<EmailVerificationCubit>();
          final isLoading = state.status == EmailVerificationStatus.loading;

          Widget buildErrorBanner() {
            return ErrorBanner(message: state.errorMessage!);
          }

          Widget buildOtpField() {
            return OtpInputField(
              controller: _pinController,
              onCompleted: cubit.verifyEmail,
              enabled: !isLoading,
            );
          }

          Widget buildSubmitButton() {
            return SizedBox(
              width: double.infinity,
              child: AppButton(
                onPressed: isLoading || _pinController.text.length != 6
                    ? null
                    : () => cubit.verifyEmail(_pinController.text),
                label: 'Verify and Proceed',
                isLoading: isLoading,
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
                      "Didn't receive the code? ",
                      style: context.textTheme.bodySmall?.copyWith(
                        color: context.colorScheme.primary.withValues(
                          alpha: 0.6,
                        ),
                      ),
                    ),
                    GestureDetector(
                      onTap: state.canResend ? cubit.resendCode : null,
                      child: Text(
                        'Resend Code',
                        style: context.textTheme.bodySmall?.copyWith(
                          color: state.canResend
                              ? AppColors.accentBlue
                              : context.colorScheme.primary.withValues(
                                  alpha: 0.3,
                                ),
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

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    AuthHeader(
                      title: 'Verify your email',
                      subtitle: 'A 6-digit code was sent to ${state.email}',
                    ),
                    if (state.status == EmailVerificationStatus.failure &&
                        state.errorMessage != null) ...[
                      buildErrorBanner(),
                      AppSpacing.verticalLg,
                    ],
                    buildOtpField(),
                    AppSpacing.verticalXl,
                    buildSubmitButton(),
                    AppSpacing.verticalXl,
                    buildResendSection(),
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

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';

class AddSenderScreen extends StatelessWidget {
  const AddSenderScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => AddSenderCubit(
        repository: context.read<SenderRepository>(),
        jobRepository: context.read<JobRepository>(),
        appEventBus: sl<AppEventBus>(),
        jobPoller: sl<JobPoller>(),
      ),
      child: const _AddSenderView(),
    );
  }
}

class _AddSenderView extends StatelessWidget {
  const _AddSenderView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Add Sender',
      showBackButton: true,
      bottomNavigationBar: const _SaveBar(),
      body: BlocListener<AddSenderCubit, AddSenderState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == AddSenderStatus.success) {
            context.pop(true);
            return;
          }
          if (state.status == AddSenderStatus.failure &&
              state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        child: SingleChildScrollView(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.xl.w,
            vertical: AppSpacing.xl.h,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              BlocBuilder<AddSenderCubit, AddSenderState>(
                buildWhen: (prev, curr) =>
                    prev.status != curr.status ||
                    prev.scanProgress != curr.scanProgress,
                builder: (context, state) {
                  if (state.status == AddSenderStatus.scanning) {
                    return Padding(
                      padding: EdgeInsets.only(bottom: AppSpacing.lg.h),
                      child: LinearStatusIndicator(
                        title: 'Scanning inbox...',
                        subtitle:
                            'Processed ${state.scanProcessedMessages} messages',
                        progress: state.scanProgress / 100.0,
                        disclaimer:
                            'You can safely leave this screen. Scanning will continue in the background.',
                      ),
                    );
                  }
                  if (state.status != AddSenderStatus.scanFailed) {
                    return const SizedBox.shrink();
                  }
                  return Padding(
                    padding: EdgeInsets.only(bottom: AppSpacing.lg.h),
                    child: const ErrorBanner(
                      message:
                          "Sender saved, but we couldn't finish scanning "
                          'your inbox. You can retry the scan from Settings.',
                    ),
                  );
                },
              ),
              AppTextField(
                label: 'Financial service name',
                hint: 'e.g., Chase Bank, M-Pesa',
                onChanged: context.read<AddSenderCubit>().updateProviderName,
              ),
              SizedBox(height: AppSpacing.lg.h),
              AppTextField(
                label: 'Sender email address',
                hint: 'e.g., alerts@chase.com',
                keyboardType: TextInputType.emailAddress,
                onChanged: context.read<AddSenderCubit>().updateEmailPattern,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _SaveBar extends StatelessWidget {
  const _SaveBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return BlocBuilder<AddSenderCubit, AddSenderState>(
      buildWhen: (prev, curr) =>
          prev.isFormValid != curr.isFormValid || prev.status != curr.status,
      builder: (context, state) {
        final isSubmitting = state.status == AddSenderStatus.submitting;
        final isScanning = state.status == AddSenderStatus.scanning;

        return Container(
          decoration: BoxDecoration(
            color: colors.surface,
            border: Border(
              top: BorderSide(
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
            ),
          ),
          child: SafeArea(
            child: Padding(
              padding: EdgeInsets.symmetric(
                horizontal: AppSpacing.xl.w,
                vertical: AppSpacing.lg.h,
              ),
              child: SizedBox(
                width: double.infinity,
                child: AppButton(
                  onPressed: (state.isFormValid && !isSubmitting && !isScanning)
                      ? context.read<AddSenderCubit>().submit
                      : null,
                  label: isScanning ? 'Saved' : 'Save',
                  isLoading: isSubmitting,
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}

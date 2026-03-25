import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class AddSenderScreen extends StatelessWidget {
  const AddSenderScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          AddSenderCubit(repository: context.read<SenderRepository>()),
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
      actions: [
        BlocBuilder<AddSenderCubit, AddSenderState>(
          buildWhen: (prev, curr) =>
              prev.isFormValid != curr.isFormValid ||
              prev.status != curr.status,
          builder: (context, state) {
            final isSubmitting = state.status == AddSenderStatus.submitting;
            return TextButton(
              onPressed: state.isFormValid && !isSubmitting
                  ? context.read<AddSenderCubit>().submit
                  : null,
              child: isSubmitting
                  ? SizedBox(
                      width: 16.r,
                      height: 16.r,
                      child: const CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Text('Save'),
            );
          },
        ),
      ],
      body: BlocListener<AddSenderCubit, AddSenderState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == AddSenderStatus.success) {
            context.pop(true);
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

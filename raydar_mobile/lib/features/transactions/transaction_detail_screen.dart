import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_state.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';
import 'package:raydar_mobile/features/transactions/widgets/review_summary_card.dart';
import 'package:raydar_mobile/features/transactions/widgets/transaction_amount_section.dart';
import 'package:raydar_mobile/features/transactions/widgets/transaction_detail_app_bar.dart';
import 'package:raydar_mobile/features/transactions/widgets/transaction_detail_fields.dart';
import 'package:raydar_mobile/features/transactions/widgets/transaction_edit_bottom_bar.dart';

class TransactionDetailScreen extends StatelessWidget {
  const TransactionDetailScreen({required this.transactionId, super.key});

  final String transactionId;

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => TransactionDetailCubit(
        repository: context.read<TransactionRepository>(),
        appEventBus: sl<AppEventBus>(),
      )..loadTransaction(transactionId),
      child: const _TransactionDetailView(),
    );
  }
}

class _TransactionDetailView extends StatelessWidget {
  const _TransactionDetailView();

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<TransactionDetailCubit, TransactionDetailState>(
      listenWhen: (prev, curr) {
        if (prev.status != curr.status &&
            curr.status == TransactionDetailStatus.saved) {
          return true;
        }
        if (prev.errorMessage != curr.errorMessage &&
            curr.errorMessage != null) {
          return true;
        }
        return false;
      },
      listener: (context, state) {
        if (state.status == TransactionDetailStatus.saved) {
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(const SnackBar(content: Text('Transaction updated')));
        } else if (state.errorMessage != null) {
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
        }
      },
      builder: (context, state) {
        final cubit = context.read<TransactionDetailCubit>();

        final appBar = TransactionDetailAppBar(
          transaction: state.transaction,
          isEditing: state.isEditing,
          onEditTapped: cubit.startEditing,
        );

        if (state.status == TransactionDetailStatus.loading ||
            state.status == TransactionDetailStatus.initial) {
          return AppScaffold(
            appBar: appBar,
            body: const Center(child: CircularProgressIndicator()),
          );
        }

        if (state.status == TransactionDetailStatus.failure &&
            state.transaction == null) {
          return AppScaffold(
            appBar: appBar,
            body: StatusMessage(
              icon: Icons.cloud_off_outlined,
              title: 'Something went wrong',
              subtitle:
                  state.errorMessage ?? 'Could not load transaction details',
              actionLabel: 'Try again',
              onAction: cubit.retry,
              actionVariant: AppButtonVariant.outlined,
            ),
          );
        }

        final transaction = state.transaction!;
        final isSaving = state.status == TransactionDetailStatus.saving;

        return AppScaffold(
          appBar: appBar,
          bottomNavigationBar: state.isEditing
              ? TransactionEditBottomBar(
                  isSaving: isSaving,
                  hasEdits: state.hasEdits,
                  onCancel: cubit.cancelEditing,
                  onSave: cubit.saveChanges,
                )
              : null,
          body: SingleChildScrollView(
            child: SafeArea(
              bottom: false,
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    TransactionAmountSection(
                      transaction: transaction,
                      isEditing: state.isEditing,
                      editedAmount: state.editedAmount,
                      onAmountChanged: cubit.updateAmount,
                    ),
                    SizedBox(height: AppSpacing.xxl.h),
                    TransactionDetailFields(
                      transaction: transaction,
                      isEditing: state.isEditing,
                      editedMerchant: state.editedMerchant,
                      editedCategory: state.editedCategory,
                      categories: state.categories,
                      onMerchantChanged: cubit.updateMerchant,
                      onCategoryChanged: cubit.updateCategory,
                    ),
                    SizedBox(height: AppSpacing.xxxl.h),
                    ReviewSummaryCard(
                      confidenceScore: transaction.confidenceScore,
                      reviewStatus: transaction.reviewStatus,
                    ),
                    SizedBox(height: AppSpacing.xxl.h),
                  ],
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}

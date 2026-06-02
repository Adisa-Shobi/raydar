import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/transaction_review/cubit/transaction_review_cubit.dart';
import 'package:raydar_mobile/features/transaction_review/cubit/transaction_review_state.dart';
import 'package:raydar_mobile/features/transaction_review/data/transaction_review_repository.dart';
import 'package:raydar_mobile/features/transaction_review/widgets/review_card.dart';
import 'package:raydar_mobile/features/transaction_review/widgets/swipeable_card.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class TransactionReviewScreen extends StatelessWidget {
  const TransactionReviewScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => TransactionReviewCubit(
        reviewRepository: context.read<TransactionReviewRepository>(),
        transactionRepository: context.read<TransactionRepository>(),
      )..load(),
      child: const _TransactionReviewView(),
    );
  }
}

class _TransactionReviewView extends StatefulWidget {
  const _TransactionReviewView();

  @override
  State<_TransactionReviewView> createState() => _TransactionReviewViewState();
}

class _TransactionReviewViewState extends State<_TransactionReviewView> {
  Timer? _emptyStateTimer;

  @override
  void dispose() {
    _emptyStateTimer?.cancel();
    super.dispose();
  }

  void _showUndoSnackBar(BuildContext context, String action) {
    final cubit = context.read<TransactionReviewCubit>();
    ScaffoldMessenger.of(context).hideCurrentSnackBar();
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: _UndoCountdown(
          duration: TransactionReviewCubit.undoWindow,
          message: 'Transaction $action',
        ),
        duration: TransactionReviewCubit.undoWindow,
        action: SnackBarAction(label: 'Undo', onPressed: cubit.undoLastAction),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      appBar: AppBar(
        automaticallyImplyLeading: false,
        centerTitle: true,
        titleTextStyle: context.textTheme.titleMedium,
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () => context.go(Routes.home),
        ),
        title:
            BlocSelector<
              TransactionReviewCubit,
              TransactionReviewState,
              String
            >(
              selector: (state) =>
                  state.status == TransactionReviewStatus.loaded &&
                      state.transactions.isNotEmpty
                  ? state.progress
                  : '',
              builder: (context, progress) {
                if (progress.isEmpty) return const SizedBox.shrink();
                return Text(progress);
              },
            ),
        actions: [
          BlocSelector<TransactionReviewCubit, TransactionReviewState, bool>(
            selector: (state) =>
                state.status == TransactionReviewStatus.loaded &&
                state.transactions.isNotEmpty,
            builder: (context, showEdit) {
              if (!showEdit) return const SizedBox.shrink();
              return BlocSelector<
                TransactionReviewCubit,
                TransactionReviewState,
                bool
              >(
                selector: (state) => state.isEditing,
                builder: (context, isEditing) {
                  if (isEditing) return const SizedBox.shrink();
                  return TextButton(
                    onPressed: context
                        .read<TransactionReviewCubit>()
                        .startEditing,
                    child: Text(
                      'Edit',
                      style: context.textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w500,
                        color: AppColors.accentBlue,
                      ),
                    ),
                  );
                },
              );
            },
          ),
        ],
      ),
      body: BlocConsumer<TransactionReviewCubit, TransactionReviewState>(
        listenWhen: (prev, curr) {
          // Undo snackbar show.
          if (prev.undoTransaction == null && curr.undoTransaction != null) {
            return true;
          }
          // Undo snackbar dismiss (timer expired or undo tapped).
          if (prev.undoTransaction != null && curr.undoTransaction == null) {
            return true;
          }
          if (!prev.isEmpty && curr.isEmpty) return true;
          if (prev.errorMessage != curr.errorMessage &&
              curr.errorMessage != null) {
            return true;
          }
          return false;
        },
        listener: (context, state) {
          if (state.undoTransaction != null) {
            _showUndoSnackBar(context, state.undoAction ?? 'reviewed');
            return;
          }

          // Undo cleared (timer expired or undo tapped) — dismiss snackbar.
          ScaffoldMessenger.of(context).hideCurrentSnackBar();

          if (state.isEmpty) {
            _emptyStateTimer?.cancel();
            _emptyStateTimer = Timer(const Duration(seconds: 2), () {
              if (mounted) context.go(Routes.home);
            });
          } else if (state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          final cubit = context.read<TransactionReviewCubit>();

          if (state.status == TransactionReviewStatus.loading ||
              state.status == TransactionReviewStatus.initial) {
            return const Center(child: CircularProgressIndicator());
          }

          if (state.status == TransactionReviewStatus.failure) {
            return StatusMessage(
              icon: Icons.cloud_off_outlined,
              title: 'Something went wrong',
              subtitle:
                  state.errorMessage ??
                  'Could not load transactions for review',
              actionLabel: 'Try again',
              onAction: cubit.load,
              actionVariant: AppButtonVariant.outlined,
            );
          }

          if (state.isEmpty) {
            return _buildEmptyState(context);
          }

          return _buildCardView(context, state, cubit);
        },
      ),
    );
  }

  Widget _buildEmptyState(BuildContext context) {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            Icons.check_circle_outline,
            size: 64.r,
            color: AppColors.confidenceHigh,
          ),
          SizedBox(height: AppSpacing.xl.h),
          Text(
            'All caught up!',
            style: context.textTheme.titleMedium?.copyWith(
              color: context.colorScheme.onSurface,
            ),
          ),
          SizedBox(height: AppSpacing.sm.h),
          Text(
            'No more transactions to review',
            style: context.textTheme.bodySmall?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildCardView(
    BuildContext context,
    TransactionReviewState state,
    TransactionReviewCubit cubit,
  ) {
    final transaction = state.currentTransaction!;

    return Column(
      children: [
        Expanded(
          child: Padding(
            padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
            child: SwipeableCard(
              itemKey: transaction.id,
              onSwipeRight: cubit.approveCurrentTransaction,
              onSwipeLeft: cubit.rejectCurrentTransaction,
              enabled: !state.isEditing,
              approveLabel: state.hasEdits ? 'CORRECTED' : 'APPROVE',
              child: ReviewCard(
                transaction: transaction,
                isEditing: state.isEditing,
                editedCategory: state.editedCategory,
                editedAmount: state.editedAmount,
                categories: state.categories,
                onCategoryChanged: cubit.updateCategory,
                onAmountChanged: cubit.updateAmount,
              ),
            ),
          ),
        ),
        // Bottom area — swipe hints or edit actions
        if (state.isEditing)
          _buildEditFooter(context, cubit)
        else
          _buildSwipeHints(context, hasEdits: state.hasEdits),
      ],
    );
  }

  Widget _buildSwipeHints(BuildContext context, {bool hasEdits = false}) {
    TextStyle labelStyle(Color color) => context.textTheme.labelSmall!.copyWith(
      fontWeight: FontWeight.w600,
      color: color,
      letterSpacing: 2,
    );

    return Padding(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.xl.w,
        vertical: AppSpacing.xl.h,
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(
            Icons.chevron_left,
            size: 18.r,
            color: AppColors.confidenceLow.withValues(alpha: 0.6),
          ),
          SizedBox(width: AppSpacing.xs.w),
          Text(
            'REJECT',
            style: labelStyle(AppColors.confidenceLow.withValues(alpha: 0.6)),
          ),
          SizedBox(width: AppSpacing.xxl.w),
          Container(
            width: 4.r,
            height: 4.r,
            decoration: BoxDecoration(
              color: context.colorScheme.onSurfaceVariant.withValues(
                alpha: 0.3,
              ),
              shape: BoxShape.circle,
            ),
          ),
          SizedBox(width: AppSpacing.xxl.w),
          Text(
            hasEdits ? 'CORRECTED' : 'APPROVE',
            style: labelStyle(AppColors.confidenceHigh.withValues(alpha: 0.6)),
          ),
          SizedBox(width: AppSpacing.xs.w),
          Icon(
            Icons.chevron_right,
            size: 18.r,
            color: AppColors.confidenceHigh.withValues(alpha: 0.6),
          ),
        ],
      ),
    );
  }

  Widget _buildEditFooter(BuildContext context, TransactionReviewCubit cubit) {
    return Padding(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.xl.w,
        vertical: AppSpacing.xl.h,
      ),
      child: Row(
        children: [
          _buildFooterAction(
            context,
            label: 'CANCEL',
            color: context.colorScheme.onSurfaceVariant.withValues(alpha: 0.8),
            fontWeight: FontWeight.w500,
            onTap: cubit.cancelEditing,
          ),
          Container(
            height: 32.h,
            width: 1,
            color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
          ),
          _buildFooterAction(
            context,
            label: 'DONE',
            color: AppColors.accentBlue,
            fontWeight: FontWeight.w600,
            onTap: cubit.finishEditing,
          ),
        ],
      ),
    );
  }

  Widget _buildFooterAction(
    BuildContext context, {
    required String label,
    required Color color,
    required FontWeight fontWeight,
    required VoidCallback onTap,
  }) {
    return Expanded(
      child: GestureDetector(
        onTap: onTap,
        behavior: HitTestBehavior.opaque,
        child: Center(
          child: Text(
            label,
            style: context.textTheme.labelSmall?.copyWith(
              fontWeight: fontWeight,
              color: color,
              letterSpacing: 2,
            ),
          ),
        ),
      ),
    );
  }
}

class _UndoCountdown extends StatelessWidget {
  const _UndoCountdown({required this.duration, required this.message});

  final Duration duration;
  final String message;

  @override
  Widget build(BuildContext context) {
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: duration.inSeconds.toDouble(), end: 0),
      duration: duration,
      builder: (context, value, _) {
        return Text('$message (${value.ceil()}s)');
      },
    );
  }
}

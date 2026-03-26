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
import 'package:raydar_mobile/features/review_queue/cubit/review_queue_cubit.dart';
import 'package:raydar_mobile/features/review_queue/cubit/review_queue_state.dart';
import 'package:raydar_mobile/features/review_queue/data/review_queue_repository.dart';
import 'package:raydar_mobile/features/review_queue/widgets/review_card.dart';
import 'package:raydar_mobile/features/review_queue/widgets/swipeable_card.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class ReviewQueueScreen extends StatelessWidget {
  const ReviewQueueScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => ReviewQueueCubit(
        reviewRepository: context.read<ReviewQueueRepository>(),
        transactionRepository: context.read<TransactionRepository>(),
      )..loadQueue(),
      child: const _ReviewQueueView(),
    );
  }
}

class _ReviewQueueView extends StatefulWidget {
  const _ReviewQueueView();

  @override
  State<_ReviewQueueView> createState() => _ReviewQueueViewState();
}

class _ReviewQueueViewState extends State<_ReviewQueueView> {
  Timer? _emptyStateTimer;

  @override
  void dispose() {
    _emptyStateTimer?.cancel();
    super.dispose();
  }

  void _showUndoSnackBar(BuildContext context, String action) {
    ScaffoldMessenger.of(context).hideCurrentSnackBar();
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text('Transaction $action'),
        duration: const Duration(seconds: 5),
        action: SnackBarAction(
          label: 'Undo',
          onPressed: () {
            context.read<ReviewQueueCubit>().undoLastAction();
          },
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      appBar: AppBar(
        automaticallyImplyLeading: false,
        leading: TextButton(
          onPressed: () => context.go(Routes.home),
          child: Text(
            'Close',
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.onSurface,
            ),
          ),
        ),
        leadingWidth: 80.w,
        actions: [
          BlocSelector<ReviewQueueCubit, ReviewQueueState, String>(
            selector: (state) =>
                state.status == ReviewQueueStatus.loaded &&
                    state.transactions.isNotEmpty
                ? state.progress
                : '',
            builder: (context, progress) {
              if (progress.isEmpty) return const SizedBox.shrink();
              return Padding(
                padding: EdgeInsets.only(right: AppSpacing.lg.w),
                child: Center(
                  child: Text(
                    progress,
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: context.colorScheme.onSurfaceVariant,
                    ),
                  ),
                ),
              );
            },
          ),
        ],
      ),
      body: BlocConsumer<ReviewQueueCubit, ReviewQueueState>(
        listenWhen: (prev, curr) {
          // Listen for undo triggers.
          if (prev.undoTransaction == null && curr.undoTransaction != null) {
            return true;
          }
          // Listen for queue becoming empty.
          if (!prev.isEmpty && curr.isEmpty) return true;
          // Listen for errors.
          if (prev.errorMessage != curr.errorMessage &&
              curr.errorMessage != null) {
            return true;
          }
          return false;
        },
        listener: (context, state) {
          if (state.undoTransaction != null) {
            _showUndoSnackBar(context, state.undoAction ?? 'reviewed');
          }

          if (state.isEmpty) {
            _emptyStateTimer?.cancel();
            _emptyStateTimer = Timer(const Duration(seconds: 2), () {
              if (mounted) context.go(Routes.home);
            });
          }

          if (state.errorMessage != null && !state.isEmpty) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          final cubit = context.read<ReviewQueueCubit>();

          if (state.status == ReviewQueueStatus.loading ||
              state.status == ReviewQueueStatus.initial) {
            return const Center(child: CircularProgressIndicator());
          }

          if (state.status == ReviewQueueStatus.failure) {
            return StatusMessage(
              icon: Icons.cloud_off_outlined,
              title: 'Something went wrong',
              subtitle: state.errorMessage ?? 'Could not load the review queue',
              actionLabel: 'Try again',
              onAction: cubit.loadQueue,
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
              fontWeight: FontWeight.w600,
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
    ReviewQueueState state,
    ReviewQueueCubit cubit,
  ) {
    final transaction = state.currentTransaction!;

    return Padding(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      child: Column(
        children: [
          SizedBox(height: AppSpacing.xxxl.h),
          Expanded(
            child: Center(
              child: SwipeableCard(
                onSwipeRight: cubit.approveCurrentTransaction,
                onSwipeLeft: cubit.rejectCurrentTransaction,
                enabled: !state.isEditing && !state.isSubmitting,
                child: ReviewCard(
                  transaction: transaction,
                  isEditing: state.isEditing,
                  editedMerchant: state.editedMerchant,
                  editedCategory: state.editedCategory,
                  editedAmount: state.editedAmount,
                  categories: state.categories,
                  onToggleEdit: cubit.toggleEdit,
                  onMerchantChanged: cubit.updateMerchant,
                  onCategoryChanged: cubit.updateCategory,
                  onAmountChanged: cubit.updateAmount,
                ),
              ),
            ),
          ),
          // Swipe hints
          Padding(
            padding: EdgeInsets.only(bottom: AppSpacing.xxxl.h),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Row(
                  children: [
                    Icon(
                      Icons.arrow_back,
                      size: 16.r,
                      color: context.colorScheme.onSurfaceVariant.withValues(
                        alpha: 0.4,
                      ),
                    ),
                    SizedBox(width: AppSpacing.xs.w),
                    Text(
                      'Reject',
                      style: context.textTheme.bodySmall?.copyWith(
                        color: context.colorScheme.onSurfaceVariant.withValues(
                          alpha: 0.4,
                        ),
                      ),
                    ),
                  ],
                ),
                Row(
                  children: [
                    Text(
                      'Approve',
                      style: context.textTheme.bodySmall?.copyWith(
                        color: context.colorScheme.onSurfaceVariant.withValues(
                          alpha: 0.4,
                        ),
                      ),
                    ),
                    SizedBox(width: AppSpacing.xs.w),
                    Icon(
                      Icons.arrow_forward,
                      size: 16.r,
                      color: context.colorScheme.onSurfaceVariant.withValues(
                        alpha: 0.4,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

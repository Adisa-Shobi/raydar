import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';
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
    final cubit = context.read<ReviewQueueCubit>();
    ScaffoldMessenger.of(context).hideCurrentSnackBar();
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: _UndoCountdown(
          duration: ReviewQueueCubit.undoWindow,
          message: 'Transaction $action',
        ),
        duration: ReviewQueueCubit.undoWindow,
        action: SnackBarAction(label: 'Undo', onPressed: cubit.undoLastAction),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      appBar: AppBar(
        automaticallyImplyLeading: false,
        leading: GestureDetector(
          onTap: () => context.go(Routes.home),
          behavior: HitTestBehavior.opaque,
          child: Row(
            children: [
              SizedBox(width: AppSpacing.lg.w),
              Icon(
                Icons.arrow_back,
                size: 20.r,
                color: context.colorScheme.primary,
              ),
              SizedBox(width: AppSpacing.sm.w),
              Text(
                'Close',
                style: context.textTheme.bodyMedium?.copyWith(
                  color: context.colorScheme.primary,
                ),
              ),
            ],
          ),
        ),
        leadingWidth: 100.w,
        centerTitle: true,
        title: BlocSelector<ReviewQueueCubit, ReviewQueueState, String>(
          selector: (state) =>
              state.status == ReviewQueueStatus.loaded &&
                  state.transactions.isNotEmpty
              ? state.progress
              : '',
          builder: (context, progress) {
            if (progress.isEmpty) return const SizedBox.shrink();
            return Text(
              progress,
              style: context.textTheme.bodyMedium?.copyWith(
                fontWeight: FontWeight.w500,
                color: context.colorScheme.primary,
              ),
            );
          },
        ),
        actions: [
          BlocSelector<ReviewQueueCubit, ReviewQueueState, bool>(
            selector: (state) =>
                state.status == ReviewQueueStatus.loaded &&
                state.transactions.isNotEmpty,
            builder: (context, showEdit) {
              if (!showEdit) return const SizedBox.shrink();
              return BlocSelector<ReviewQueueCubit, ReviewQueueState, bool>(
                selector: (state) => state.isEditing,
                builder: (context, isEditing) {
                  if (isEditing) return const SizedBox.shrink();
                  return GestureDetector(
                    onTap: context.read<ReviewQueueCubit>().startEditing,
                    child: Padding(
                      padding: EdgeInsets.only(right: AppSpacing.lg.w),
                      child: Center(
                        child: Text(
                          'Edit',
                          style: context.textTheme.bodyMedium?.copyWith(
                            fontWeight: FontWeight.w500,
                            color: AppColors.accentBlue,
                          ),
                        ),
                      ),
                    ),
                  );
                },
              );
            },
          ),
        ],
      ),
      body: BlocConsumer<ReviewQueueCubit, ReviewQueueState>(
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
    final hintStyle = GoogleFonts.inter(
      fontSize: 10.sp,
      fontWeight: FontWeight.w500,
      color: context.colorScheme.onSurfaceVariant.withValues(alpha: 0.4),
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
            size: 14.r,
            color: context.colorScheme.onSurfaceVariant.withValues(alpha: 0.4),
          ),
          Text('REJECT', style: hintStyle),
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
          Text(hasEdits ? 'CORRECTED' : 'APPROVE', style: hintStyle),
          Icon(
            Icons.chevron_right,
            size: 14.r,
            color: context.colorScheme.onSurfaceVariant.withValues(alpha: 0.4),
          ),
        ],
      ),
    );
  }

  Widget _buildEditFooter(BuildContext context, ReviewQueueCubit cubit) {
    return Padding(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.xl.w,
        vertical: AppSpacing.xl.h,
      ),
      child: Row(
        children: [
          _buildFooterAction(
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
            label: 'DONE',
            color: AppColors.accentBlue,
            fontWeight: FontWeight.w600,
            onTap: cubit.finishEditing,
          ),
        ],
      ),
    );
  }

  Widget _buildFooterAction({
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
            style: GoogleFonts.inter(
              fontSize: 12.sp,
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

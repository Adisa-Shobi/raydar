import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/analytics/activation_tracker.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';
import 'package:raydar_mobile/features/transactions/widgets/active_filter_bar.dart';
import 'package:raydar_mobile/features/transactions/widgets/filter_icon_button.dart';
import 'package:raydar_mobile/features/transactions/widgets/transaction_filter_sheet.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';

class TransactionListScreen extends StatelessWidget {
  const TransactionListScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          TransactionListCubit(
              repository: context.read<TransactionRepository>(),
              senderRepository: context.read<SenderRepository>(),
              conversionBus: sl<ConversionEventBus>(),
              appEventBus: sl<AppEventBus>(),
              activationTracker: sl<ActivationTracker>(),
            )
            ..loadTransactions()
            ..loadFilterData(),
      child: const _TransactionListView(),
    );
  }
}

class _TransactionListView extends StatefulWidget {
  const _TransactionListView();

  @override
  State<_TransactionListView> createState() => _TransactionListViewState();
}

class _TransactionListViewState extends State<_TransactionListView> {
  final _scrollController = ScrollController();
  final _searchController = TextEditingController();

  @override
  void initState() {
    super.initState();
    _scrollController.addListener(_onScroll);
  }

  @override
  void dispose() {
    _scrollController
      ..removeListener(_onScroll)
      ..dispose();
    _searchController.dispose();
    super.dispose();
  }

  void _onScroll() {
    if (_scrollController.position.pixels >=
        _scrollController.position.maxScrollExtent - 200) {
      context.read<TransactionListCubit>().loadMore();
    }
  }

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Transactions',
      showBackButton: true,
      body: Column(
        children: [
          // Search bar — always visible, only rebuilds on filter count change
          BlocSelector<TransactionListCubit, TransactionListState, int>(
            selector: (state) => state.filters.activeCount,
            builder: (context, filterCount) {
              final cubit = context.read<TransactionListCubit>();
              return _buildSearchBar(context, filterCount, cubit);
            },
          ),
          // Active filter pills
          BlocSelector<
            TransactionListCubit,
            TransactionListState,
            (TransactionFilters, String)
          >(
            selector: (state) => (state.filters, state.currencySymbol),
            builder: (context, data) {
              final (filters, currencySymbol) = data;
              if (!filters.isActive) return const SizedBox.shrink();
              final cubit = context.read<TransactionListCubit>();
              return ActiveFilterBar(
                filters: filters,
                currencySymbol: currencySymbol,
                onRemoveCategory: cubit.removeCategoryFilter,
                onRemoveAmountRange: cubit.removeAmountRangeFilter,
                onRemoveSender: cubit.removeSenderFilter,
                onRemoveDateRange: cubit.removeDateRangeFilter,
              );
            },
          ),
          // Content area
          Expanded(
            child: BlocConsumer<TransactionListCubit, TransactionListState>(
              listenWhen: (prev, curr) =>
                  prev.errorMessage != curr.errorMessage &&
                  curr.errorMessage != null &&
                  curr.status != TransactionListStatus.failure,
              listener: (context, state) {
                ScaffoldMessenger.of(
                  context,
                ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
              },
              builder: (context, state) {
                final cubit = context.read<TransactionListCubit>();

                if (state.status == TransactionListStatus.loading) {
                  return const Center(child: CircularProgressIndicator());
                }

                if (state.status == TransactionListStatus.failure &&
                    state.transactions.isEmpty) {
                  return _buildErrorState(context, state, cubit);
                }

                if (state.isEmpty &&
                    !state.filters.isActive &&
                    !state.isSearching) {
                  return _buildEmptyState(context);
                }

                return _buildTransactionList(context, state, cubit);
              },
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildSearchBar(
    BuildContext context,
    int filterCount,
    TransactionListCubit cubit,
  ) {
    return Container(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      decoration: BoxDecoration(
        color: context.colorScheme.surface,
        border: Border(
          bottom: BorderSide(
            color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(height: AppSpacing.sm.h),
          IntrinsicHeight(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Expanded(
                  child: AppTextField(
                    controller: _searchController,
                    hint: 'Search',
                    prefixIcon: Icon(
                      Icons.search,
                      size: 20.r,
                      color: context.colorScheme.onSurfaceVariant.withValues(
                        alpha: 0.4,
                      ),
                    ),
                    suffixIcon: ValueListenableBuilder<TextEditingValue>(
                      valueListenable: _searchController,
                      builder: (context, value, _) {
                        if (value.text.isEmpty) {
                          return const SizedBox.shrink();
                        }
                        return GestureDetector(
                          onTap: () {
                            _searchController.clear();
                            cubit.searchChanged('');
                          },
                          child: Icon(
                            Icons.close,
                            size: 20.r,
                            color: context.colorScheme.onSurfaceVariant,
                          ),
                        );
                      },
                    ),
                    onChanged: cubit.searchChanged,
                  ),
                ),
                SizedBox(width: AppSpacing.md.w),
                FilterIconButton(
                  activeCount: filterCount,
                  onTap: () async {
                    final result = await showTransactionFilterSheet(
                      context: context,
                      currentFilters: context
                          .read<TransactionListCubit>()
                          .state
                          .filters,
                    );
                    if (result != null && context.mounted) {
                      cubit.applyFilters(result);
                    }
                  },
                ),
              ],
            ),
          ),
          SizedBox(height: AppSpacing.lg.h),
          SectionLabel('All Transactions'),
          SizedBox(height: AppSpacing.lg.h),
        ],
      ),
    );
  }

  Widget _buildTransactionList(
    BuildContext context,
    TransactionListState state,
    TransactionListCubit cubit,
  ) {
    final groups = TransactionGroup.groupByDate(
      state.transactions,
      onTransactionTap: (txn) => context.push('/transactions/${txn.id}'),
    );

    return PullToRefresh(
      onRefresh: cubit.refresh,
      child: CustomScrollView(
        controller: _scrollController,
        physics: const AlwaysScrollableScrollPhysics(),
        slivers: [
          if (groups.isEmpty)
            SliverFillRemaining(
              child: Center(
                child: Text(
                  'No transactions found',
                  style: context.textTheme.bodyMedium?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ),
            )
          else
            SliverPadding(
              padding: EdgeInsets.only(
                left: AppSpacing.xl.w,
                right: AppSpacing.xl.w,
                top: AppSpacing.xl.h,
              ),
              sliver: SliverList(
                delegate: SliverChildBuilderDelegate(
                  (context, index) => Padding(
                    padding: EdgeInsets.only(bottom: AppSpacing.xl.h),
                    child: groups[index],
                  ),
                  childCount: groups.length,
                ),
              ),
            ),
          if (state.isLoadingMore)
            SliverToBoxAdapter(
              child: Padding(
                padding: EdgeInsets.symmetric(vertical: AppSpacing.xl.h),
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    SizedBox(
                      width: 16.r,
                      height: 16.r,
                      child: CircularProgressIndicator(
                        strokeWidth: 2,
                        color: context.colorScheme.onSurfaceVariant,
                      ),
                    ),
                    SizedBox(width: AppSpacing.sm.w),
                    SectionLabel('Loading more'),
                  ],
                ),
              ),
            ),
          SliverToBoxAdapter(child: SizedBox(height: AppSpacing.huge.h)),
        ],
      ),
    );
  }

  Widget _buildErrorState(
    BuildContext context,
    TransactionListState state,
    TransactionListCubit cubit,
  ) {
    return StatusMessage(
      icon: Icons.cloud_off_outlined,
      title: 'Something went wrong',
      subtitle: state.errorMessage ?? 'Could not load transactions',
      actionLabel: 'Try again',
      onAction: cubit.loadTransactions,
      actionVariant: AppButtonVariant.outlined,
    );
  }

  Widget _buildEmptyState(BuildContext context) {
    return const StatusMessage(
      icon: Icons.receipt_long_outlined,
      title: 'No transactions yet',
      subtitle: 'Your transactions will appear here once they\'re processed.',
    );
  }
}

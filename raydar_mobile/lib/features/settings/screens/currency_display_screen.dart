import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/settings/cubit/currency_display_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/currency_display_state.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/settings/widgets/currency_change_sheet.dart';

// ── Timezone data ──

class _TimezoneEntry {
  const _TimezoneEntry(this.code, this.label, this.cities);
  final String code;
  final String label;
  final String cities;
}

const _timezones = [
  _TimezoneEntry('UTC', 'UTC', 'Coordinated Universal Time'),
  _TimezoneEntry('Africa/Cairo', 'Eastern European (EET)', 'Cairo'),
  _TimezoneEntry(
    'Africa/Johannesburg',
    'South Africa (SAST)',
    'Johannesburg, Pretoria',
  ),
  _TimezoneEntry('Africa/Lagos', 'West Africa (WAT)', 'Lagos, Accra'),
  _TimezoneEntry(
    'Africa/Nairobi',
    'East Africa (EAT)',
    'Nairobi, Dar es Salaam',
  ),
  _TimezoneEntry(
    'America/Chicago',
    'Central Time (CT)',
    'Chicago, Mexico City',
  ),
  _TimezoneEntry('America/Denver', 'Mountain Time (MT)', 'Denver, Phoenix'),
  _TimezoneEntry(
    'America/Los_Angeles',
    'Pacific Time (PT)',
    'Los Angeles, Vancouver',
  ),
  _TimezoneEntry('America/New_York', 'Eastern Time (ET)', 'New York, Toronto'),
  _TimezoneEntry('America/Sao_Paulo', 'Brasília Time (BRT)', 'São Paulo, Rio'),
  _TimezoneEntry('Asia/Dubai', 'Gulf Standard (GST)', 'Dubai, Abu Dhabi'),
  _TimezoneEntry('Asia/Hong_Kong', 'Hong Kong (HKT)', 'Hong Kong'),
  _TimezoneEntry('Asia/Kolkata', 'India Standard (IST)', 'Mumbai, Delhi'),
  _TimezoneEntry('Asia/Shanghai', 'China Standard (CST)', 'Shanghai, Beijing'),
  _TimezoneEntry(
    'Asia/Singapore',
    'Singapore (SGT)',
    'Singapore, Kuala Lumpur',
  ),
  _TimezoneEntry('Asia/Tokyo', 'Japan Standard (JST)', 'Tokyo, Osaka'),
  _TimezoneEntry(
    'Australia/Sydney',
    'Australian Eastern (AEST)',
    'Sydney, Melbourne',
  ),
  _TimezoneEntry('Europe/Berlin', 'Central European (CET)', 'Berlin, Paris'),
  _TimezoneEntry('Europe/London', 'Greenwich Mean (GMT)', 'London, Dublin'),
  _TimezoneEntry('Europe/Moscow', 'Moscow (MSK)', 'Moscow, St. Petersburg'),
  _TimezoneEntry(
    'Pacific/Auckland',
    'New Zealand (NZST)',
    'Auckland, Wellington',
  ),
];

// ── Date formats ──

const _dateFormats = ['yyyy-MM-dd', 'MM/dd/yyyy', 'dd/MM/yyyy', 'dd-MMM-yyyy'];

String _formatDatePreview(String pattern, DateTime date) {
  try {
    return DateFormat(pattern).format(date);
  } catch (_) {
    return pattern;
  }
}

// ── Screen ──

class CurrencyDisplayScreen extends StatelessWidget {
  const CurrencyDisplayScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          CurrencyDisplayCubit(repository: context.read<SettingsRepository>())
            ..loadSettings(),
      child: const _CurrencyDisplayView(),
    );
  }
}

class _CurrencyDisplayView extends StatelessWidget {
  const _CurrencyDisplayView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Currency & Display',
      showBackButton: true,
      bottomNavigationBar: const _SaveBar(),
      body: BlocConsumer<CurrencyDisplayCubit, CurrencyDisplayState>(
        listenWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.errorMessage != curr.errorMessage,
        buildWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.isLoaded != curr.isLoaded ||
            prev.currencies != curr.currencies ||
            prev.baseCurrency != curr.baseCurrency ||
            prev.dateFormat != curr.dateFormat ||
            prev.timezone != curr.timezone ||
            prev.timezoneQuery != curr.timezoneQuery,
        listener: (context, state) {
          if (state.status == CurrencyDisplayStatus.saved) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(const SnackBar(content: Text('Settings saved')));
          }
          if (state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          final cubit = context.read<CurrencyDisplayCubit>();

          if (state.status == CurrencyDisplayStatus.failure) {
            return Center(
              child: Padding(
                padding: EdgeInsets.all(AppSpacing.xl.w),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    ErrorBanner(
                      message: state.errorMessage ?? 'Something went wrong',
                    ),
                    SizedBox(height: AppSpacing.lg.h),
                    AppButton(
                      label: 'Try Again',
                      onPressed: cubit.loadSettings,
                    ),
                  ],
                ),
              ),
            );
          }

          if (!state.isLoaded) {
            return const Center(child: CircularProgressIndicator());
          }

          Widget buildCurrencySection() {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'PRIMARY CURRENCY',
                  style: context.textTheme.labelSmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                    letterSpacing: 1.2,
                  ),
                ),
                SizedBox(height: AppSpacing.sm.h),
                CurrencySelector(
                  currencies: state.currencies,
                  selectedCode: state.baseCurrency,
                  onSelected: cubit.updateCurrency,
                ),
              ],
            );
          }

          Widget buildDateFormatSection() {
            final now = DateTime.now();
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'DATE FORMAT',
                  style: context.textTheme.labelSmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                    letterSpacing: 1.2,
                  ),
                ),
                SizedBox(height: AppSpacing.sm.h),
                GridView.count(
                  crossAxisCount: 2,
                  shrinkWrap: true,
                  physics: const NeverScrollableScrollPhysics(),
                  crossAxisSpacing: AppSpacing.md.w,
                  mainAxisSpacing: AppSpacing.md.h,
                  childAspectRatio: 2.2,
                  children: _dateFormats.map((format) {
                    final isSelected = state.dateFormat == format;
                    return _DateFormatCard(
                      format: format,
                      preview: _formatDatePreview(format, now),
                      isSelected: isSelected,
                      onTap: () => cubit.updateDateFormat(format),
                    );
                  }).toList(),
                ),
              ],
            );
          }

          Widget buildTimezoneSection() {
            final query = state.timezoneQuery.toLowerCase();
            final filtered = query.isEmpty
                ? _timezones
                : _timezones
                      .where(
                        (tz) =>
                            tz.label.toLowerCase().contains(query) ||
                            tz.cities.toLowerCase().contains(query) ||
                            tz.code.toLowerCase().contains(query),
                      )
                      .toList();

            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'TIMEZONE',
                  style: context.textTheme.labelSmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                    letterSpacing: 1.2,
                  ),
                ),
                SizedBox(height: AppSpacing.sm.h),
                _TimezoneList(
                  entries: filtered,
                  selectedCode: state.timezone,
                  query: state.timezoneQuery,
                  onQueryChanged: cubit.updateTimezoneQuery,
                  onSelected: cubit.updateTimezone,
                ),
              ],
            );
          }

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    AppSpacing.verticalXl,
                    buildCurrencySection(),
                    AppSpacing.verticalXxl,
                    buildDateFormatSection(),
                    AppSpacing.verticalXxl,
                    buildTimezoneSection(),
                    SizedBox(height: 100.h),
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

// ── Date format card ──

class _DateFormatCard extends StatelessWidget {
  const _DateFormatCard({
    required this.format,
    required this.preview,
    required this.isSelected,
    required this.onTap,
  });

  final String format;
  final String preview;
  final bool isSelected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return GestureDetector(
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        padding: EdgeInsets.all(AppSpacing.lg.r),
        decoration: BoxDecoration(
          color: isSelected
              ? AppColors.accentBlue.withValues(alpha: 0.05)
              : colors.surfaceContainerLowest,
          borderRadius: BorderRadius.circular(12.r),
          border: Border.all(
            color: isSelected
                ? AppColors.accentBlue
                : colors.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Text(
              format,
              style: context.textTheme.bodySmall?.copyWith(
                color: colors.onSurface,
                fontFamily: 'monospace',
                fontWeight: isSelected ? FontWeight.w600 : FontWeight.w500,
              ),
            ),
            SizedBox(height: AppSpacing.xs.h),
            Text(
              preview,
              style: context.textTheme.labelSmall?.copyWith(
                color: colors.onSurfaceVariant,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

// ── Timezone list ──

class _TimezoneList extends StatelessWidget {
  const _TimezoneList({
    required this.entries,
    required this.selectedCode,
    required this.query,
    required this.onQueryChanged,
    required this.onSelected,
  });

  final List<_TimezoneEntry> entries;
  final String selectedCode;
  final String query;
  final ValueChanged<String> onQueryChanged;
  final ValueChanged<String> onSelected;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Container(
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16.r),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        children: [
          // Search bar
          Container(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.lg.w,
              vertical: AppSpacing.sm.h,
            ),
            decoration: BoxDecoration(
              color: colors.surfaceContainerLow.withValues(alpha: 0.3),
              border: Border(
                bottom: BorderSide(
                  color: colors.outlineVariant.withValues(alpha: 0.15),
                ),
              ),
            ),
            child: Row(
              children: [
                Icon(Icons.search, color: colors.onSurfaceVariant, size: 20.r),
                SizedBox(width: AppSpacing.sm.w),
                Expanded(
                  child: TextField(
                    onChanged: onQueryChanged,
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: colors.onSurface,
                    ),
                    decoration: InputDecoration(
                      hintText: 'Search cities or regions...',
                      hintStyle: context.textTheme.bodyMedium?.copyWith(
                        color: colors.onSurfaceVariant.withValues(alpha: 0.6),
                      ),
                      border: InputBorder.none,
                      isDense: true,
                      contentPadding: EdgeInsets.symmetric(
                        vertical: AppSpacing.sm.h,
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),

          // Scrollable list
          ConstrainedBox(
            constraints: BoxConstraints(maxHeight: 200.h),
            child: ListView.separated(
              shrinkWrap: true,
              itemCount: entries.length,
              separatorBuilder: (_, _) => Divider(
                height: 0,
                thickness: 0.5,
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
              itemBuilder: (context, index) {
                final entry = entries[index];
                final isSelected = entry.code == selectedCode;
                return _TimezoneItem(
                  entry: entry,
                  isSelected: isSelected,
                  onTap: () => onSelected(entry.code),
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}

class _TimezoneItem extends StatelessWidget {
  const _TimezoneItem({
    required this.entry,
    required this.isSelected,
    required this.onTap,
  });

  final _TimezoneEntry entry;
  final bool isSelected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return GestureDetector(
      onTap: onTap,
      child: Container(
        color: isSelected
            ? AppColors.accentBlue.withValues(alpha: 0.05)
            : Colors.transparent,
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xl.w,
          vertical: AppSpacing.md.h,
        ),
        child: Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    entry.label,
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: colors.onSurface,
                    ),
                  ),
                  SizedBox(height: 2.h),
                  Text(
                    entry.cities,
                    style: context.textTheme.labelSmall?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ),
            if (isSelected)
              Icon(Icons.check_circle, color: AppColors.accentBlue, size: 20.r),
          ],
        ),
      ),
    );
  }
}

// ── Fixed save bar ──

class _SaveBar extends StatelessWidget {
  const _SaveBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return BlocBuilder<CurrencyDisplayCubit, CurrencyDisplayState>(
      buildWhen: (prev, curr) =>
          prev.status != curr.status ||
          prev.hasChanges != curr.hasChanges ||
          prev.baseCurrency != curr.baseCurrency,
      builder: (context, state) {
        final cubit = context.read<CurrencyDisplayCubit>();
        final isSaving = state.status == CurrencyDisplayStatus.saving;
        final currencyChanged = state.baseCurrency != state.originalCurrency;

        Future<void> onSave() async {
          if (currencyChanged) {
            final confirmed = await showCurrencyChangeConfirmation(
              context: context,
              oldCurrency: state.originalCurrency,
              newCurrency: state.baseCurrency,
            );
            if (!confirmed || !context.mounted) return;
          }
          unawaited(cubit.save());
        }

        return Container(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.xl.w,
            vertical: AppSpacing.lg.h,
          ),
          decoration: BoxDecoration(
            color: colors.surface.withValues(alpha: 0.9),
            border: Border(
              top: BorderSide(
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
            ),
          ),
          child: SafeArea(
            child: SizedBox(
              width: double.infinity,
              child: AppButton(
                label: 'Save Changes',
                isLoading: isSaving,
                onPressed: state.hasChanges && !isSaving ? onSave : null,
              ),
            ),
          ),
        );
      },
    );
  }
}

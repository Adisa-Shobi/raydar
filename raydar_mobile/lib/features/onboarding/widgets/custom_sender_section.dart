import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';

class CustomSenderSection extends StatefulWidget {
  const CustomSenderSection({super.key});

  @override
  State<CustomSenderSection> createState() => _CustomSenderSectionState();
}

class _CustomSenderSectionState extends State<CustomSenderSection> {
  final _nameController = TextEditingController();
  final _emailController = TextEditingController();

  @override
  void dispose() {
    _nameController.dispose();
    _emailController.dispose();
    super.dispose();
  }

  void _onAdd(OnboardingSendersCubit cubit) {
    cubit.addCustomSender();
    _nameController.clear();
    _emailController.clear();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return BlocBuilder<OnboardingSendersCubit, OnboardingSendersState>(
      buildWhen: (prev, curr) =>
          prev.isCustomExpanded != curr.isCustomExpanded ||
          prev.isCustomFormValid != curr.isCustomFormValid ||
          prev.customSenders != curr.customSenders ||
          prev.status != curr.status,
      builder: (context, state) {
        final cubit = context.read<OnboardingSendersCubit>();

        return Container(
          decoration: BoxDecoration(
            color: colors.surfaceContainerLow.withValues(alpha: 0.5),
            borderRadius: BorderRadius.circular(16.r),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (state.customSenders.isNotEmpty)
                Padding(
                  padding: EdgeInsets.fromLTRB(
                    AppSpacing.lg.w,
                    AppSpacing.lg.h,
                    AppSpacing.lg.w,
                    0,
                  ),
                  child: Column(
                    spacing: AppSpacing.sm.h,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final (i, entry) in state.customSenders.indexed)
                        _CustomSenderRow(
                          entry: entry,
                          onRemove: () => cubit.removeCustomSender(i),
                        ),
                    ],
                  ),
                ),
              GestureDetector(
                onTap: cubit.toggleCustomExpanded,
                child: Padding(
                  padding: EdgeInsets.symmetric(
                    horizontal: AppSpacing.lg.w,
                    vertical: AppSpacing.lg.h,
                  ),
                  child: Row(
                    children: [
                      Text(
                        'Or add a custom sender',
                        style: text.bodyMedium?.copyWith(
                          color: colors.onSurface.withValues(alpha: 0.7),
                        ),
                      ),
                      const Spacer(),
                      Icon(
                        state.isCustomExpanded
                            ? Icons.expand_less
                            : Icons.expand_more,
                        color: colors.onSurfaceVariant.withValues(alpha: 0.6),
                        size: 20.r,
                      ),
                    ],
                  ),
                ),
              ),
              if (state.isCustomExpanded) ...[
                Container(
                  decoration: BoxDecoration(
                    border: Border(
                      top: BorderSide(
                        color: colors.outlineVariant.withValues(alpha: 0.15),
                      ),
                    ),
                  ),
                  padding: EdgeInsets.all(AppSpacing.lg.r),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      AppTextField(
                        controller: _nameController,
                        hint: 'e.g. Standard Chartered',
                        label: 'Service name',
                        onChanged: cubit.updateCustomProviderName,
                      ),
                      SizedBox(height: AppSpacing.sm.h),
                      AppTextField(
                        controller: _emailController,
                        hint: 'e.g. alerts@stanchart.com',
                        label: 'Email address',
                        keyboardType: TextInputType.emailAddress,
                        onChanged: cubit.updateCustomEmailPattern,
                      ),
                      SizedBox(height: AppSpacing.md.h),
                      Align(
                        alignment: Alignment.centerRight,
                        child: AppButton(
                          label: 'Add',
                          variant: AppButtonVariant.outlined,
                          onPressed: state.isCustomFormValid
                              ? () => _onAdd(cubit)
                              : null,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ],
          ),
        );
      },
    );
  }
}

/// One already-added custom sender, with a remove action.
class _CustomSenderRow extends StatelessWidget {
  const _CustomSenderRow({required this.entry, required this.onRemove});

  final CustomSenderEntry entry;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.md.w,
        vertical: AppSpacing.sm.h,
      ),
      decoration: BoxDecoration(
        color: colors.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  entry.providerName,
                  style: text.bodyMedium?.copyWith(color: colors.onSurface),
                ),
                Text(
                  entry.emailPattern,
                  style: text.bodySmall?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          IconButton(
            onPressed: onRemove,
            icon: Icon(
              Icons.close,
              size: 18.r,
              color: colors.onSurfaceVariant.withValues(alpha: 0.6),
            ),
            visualDensity: VisualDensity.compact,
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(),
          ),
        ],
      ),
    );
  }
}

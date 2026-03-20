import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';

import '../../core/extensions/extensions.dart';
import '../../core/routing/routes.dart';
import '../../core/theme/app_spacing.dart';
import '../../core/widgets/widgets.dart';
import 'cubit/home_cubit.dart';
import 'cubit/home_state.dart';

class HomeScreen extends StatelessWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(create: (_) => HomeCubit(), child: const _HomeView());
  }
}

class _HomeView extends StatelessWidget {
  const _HomeView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Home',
      actions: [
        IconButton(
          icon: const Icon(Icons.settings),
          onPressed: () => context.push(Routes.settings),
        ),
      ],
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(AppSpacing.lg),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              BlocBuilder<HomeCubit, HomeState>(
                builder: (context, state) {
                  return Text(
                    '${state.counter}',
                    style: context.textTheme.displayLarge,
                  );
                },
              ),
              AppSpacing.verticalXl,
              Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  AppButton(
                    onPressed: () => context.read<HomeCubit>().decrement(),
                    label: '-',
                    variant: AppButtonVariant.outlined,
                  ),
                  AppSpacing.horizontalLg,
                  AppButton(
                    onPressed: () => context.read<HomeCubit>().increment(),
                    label: '+',
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

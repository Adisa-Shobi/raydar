import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/confirmed_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/create_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/expired_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/failure_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/forward_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/gate_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/opt_in_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/preview_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/already_covered_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/in_review_step.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/waiting_step.dart';

/// Forward-token "submit a new bank" flow. One screen whose body swaps by
/// [SubmitBankStatus]: gate → opt-in → create → forward → waiting → preview →
/// confirmed (+ expired / failure). Each step is its own widget in
/// `widgets/submit_bank/`; this file only wires the cubit and routes status.
class SubmitBankScreen extends StatelessWidget {
  const SubmitBankScreen({super.key, this.resume});

  /// When set (from My Submissions), reopens this in-flight submission at the
  /// right step instead of starting fresh.
  final TemplateSubmission? resume;

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) {
        final cubit = SubmitBankCubit(
          repository: context.read<TemplateSubmissionRepository>(),
          onboardingRepository: context.read<OnboardingRepository>(),
          appEventBus: sl<AppEventBus>(),
        );
        if (resume != null) {
          cubit.resume(resume!);
        } else {
          cubit.checkConnection();
        }
        return cubit;
      },
      child: const _SubmitBankView(),
    );
  }
}

class _SubmitBankView extends StatelessWidget {
  const _SubmitBankView();

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<SubmitBankCubit, SubmitBankState>(
      // Surface recoverable errors inline (create-form duplicate/rate-limit,
      // confirm re-sync) as a snackbar. The full-screen `failure` state has
      // its own UI, so don't double up.
      listenWhen: (prev, curr) =>
          (curr.errorMessage != null &&
              prev.errorMessage != curr.errorMessage &&
              curr.status != SubmitBankStatus.failure) ||
          (curr.status == SubmitBankStatus.discarded &&
              prev.status != SubmitBankStatus.discarded),
      listener: (context, state) {
        if (state.status == SubmitBankStatus.discarded) {
          context.pop();
          return;
        }
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
      },
      builder: (context, state) {
        return switch (state.status) {
          SubmitBankStatus.checkingConnection ||
          SubmitBankStatus.creatingIntent => const AppScaffold(
            body: Center(child: CircularProgressIndicator()),
          ),
          // Listener pops on discarded before this builds; kept for exhaustiveness.
          SubmitBankStatus.discarded => const AppScaffold(
            body: Center(child: CircularProgressIndicator()),
          ),
          SubmitBankStatus.needsEmailConnection => const GateStep(),
          SubmitBankStatus.optIn => const OptInStep(),
          SubmitBankStatus.create => const CreateStep(),
          SubmitBankStatus.awaitingForward => ForwardStep(state: state),
          SubmitBankStatus.waiting => WaitingStep(state: state),
          SubmitBankStatus.alreadyCovered => AlreadyCoveredStep(state: state),
          SubmitBankStatus.reviewingPreview ||
          SubmitBankStatus.confirming => PreviewStep(state: state),
          SubmitBankStatus.inReview => InReviewStep(state: state),
          SubmitBankStatus.confirmed => const ConfirmedStep(),
          SubmitBankStatus.expired => const ExpiredStep(),
          SubmitBankStatus.failure => FailureStep(state: state),
        };
      },
    );
  }
}

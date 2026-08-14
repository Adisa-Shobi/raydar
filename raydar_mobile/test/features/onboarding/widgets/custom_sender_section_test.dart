import 'package:bloc_test/bloc_test.dart';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/widgets/custom_sender_section.dart';

class _MockOnboardingSendersCubit extends MockCubit<OnboardingSendersState>
    implements OnboardingSendersCubit {}

void main() {
  late _MockOnboardingSendersCubit cubit;

  setUp(() {
    cubit = _MockOnboardingSendersCubit();
    when(() => cubit.toggleCustomExpanded()).thenReturn(null);
    when(() => cubit.removeCustomSender(any())).thenReturn(null);
  });

  void seedState(OnboardingSendersState state) {
    whenListen(
      cubit,
      const Stream<OnboardingSendersState>.empty(),
      initialState: state,
    );
  }

  Widget host() => ScreenUtilInit(
    designSize: const Size(390, 844),
    builder: (context, _) => MaterialApp(
      home: BlocProvider<OnboardingSendersCubit>.value(
        value: cubit,
        child: const Scaffold(body: CustomSenderSection()),
      ),
    ),
  );

  testWidgets('renders nothing added when customSenders is empty', (
    tester,
  ) async {
    seedState(const OnboardingSendersState());

    await tester.pumpWidget(host());

    expect(find.byIcon(Icons.close), findsNothing);
  });

  testWidgets('lists already-added custom senders', (tester) async {
    seedState(
      const OnboardingSendersState(
        customSenders: [
          CustomSenderEntry(
            providerName: 'Standard Chartered',
            emailPattern: 'alerts@stanchart.com',
          ),
          CustomSenderEntry(
            providerName: 'Wise',
            emailPattern: 'noreply@wise.com',
          ),
        ],
      ),
    );

    await tester.pumpWidget(host());

    expect(find.text('Standard Chartered'), findsOneWidget);
    expect(find.text('alerts@stanchart.com'), findsOneWidget);
    expect(find.text('Wise'), findsOneWidget);
    expect(find.byIcon(Icons.close), findsNWidgets(2));
  });

  testWidgets('tapping remove calls removeCustomSender with the row index', (
    tester,
  ) async {
    seedState(
      const OnboardingSendersState(
        customSenders: [
          CustomSenderEntry(
            providerName: 'Standard Chartered',
            emailPattern: 'alerts@stanchart.com',
          ),
          CustomSenderEntry(
            providerName: 'Wise',
            emailPattern: 'noreply@wise.com',
          ),
        ],
      ),
    );

    await tester.pumpWidget(host());
    await tester.tap(find.byIcon(Icons.close).last);

    verify(() => cubit.removeCustomSender(1)).called(1);
  });

  testWidgets('Add button is disabled until the form is valid', (tester) async {
    seedState(const OnboardingSendersState(isCustomExpanded: true));

    await tester.pumpWidget(host());

    final button = tester.widget<AppButton>(find.byType(AppButton));
    expect(button.onPressed, isNull);
  });
}

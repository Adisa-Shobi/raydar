import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_preferences_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_preferences_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockSettingsRepository settingsRepository;
  late MockOnboardingRepository onboardingRepository;
  late MockAuthCubit authCubit;

  setUp(() {
    settingsRepository = MockSettingsRepository();
    onboardingRepository = MockOnboardingRepository();
    authCubit = MockAuthCubit();
  });

  OnboardingPreferencesCubit buildCubit() {
    when(
      () => settingsRepository.fetchCurrencies(),
    ).thenAnswer((_) async => testCurrencies);
    return OnboardingPreferencesCubit(
      settingsRepository: settingsRepository,
      onboardingRepository: onboardingRepository,
      authCubit: authCubit,
    );
  }

  /// Delays act so _init() completes first.
  Future<void> Function(OnboardingPreferencesCubit) actAfterInit(
    void Function(OnboardingPreferencesCubit) action,
  ) {
    return (cubit) async {
      await Future.delayed(const Duration(milliseconds: 50));
      action(cubit);
    };
  }

  group('OnboardingPreferencesCubit', () {
    test('initial state has correct defaults', () {
      const state = OnboardingPreferencesState();
      expect(state.status, OnboardingPreferencesStatus.initial);
      expect(state.baseCurrency, 'USD');
      expect(state.weeklyBrief, isTrue);
      expect(state.spendingAlerts, isTrue);
      expect(state.largeTransactionThreshold, 100);
      expect(state.monthlySpendingLimit, 0);
      expect(state.reviewNeeded, isFalse);
      expect(state.currencies, isEmpty);
    });

    group('_init', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'loads currencies and emits ready',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<OnboardingPreferencesState>()
              .having(
                (s) => s.status,
                'status',
                OnboardingPreferencesStatus.ready,
              )
              .having((s) => s.currencies.length, 'currencies.length', 3),
        ],
      );

      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'emits ready even when currency fetch fails',
        setUp: () {
          when(() => settingsRepository.fetchCurrencies()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
        },
        build: () => OnboardingPreferencesCubit(
          settingsRepository: settingsRepository,
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<OnboardingPreferencesState>()
              .having(
                (s) => s.status,
                'status',
                OnboardingPreferencesStatus.ready,
              )
              .having((s) => s.currencies, 'currencies', isEmpty),
        ],
      );
    });

    group('updateCurrency', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'updates baseCurrency',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.updateCurrency('EUR')),
        wait: const Duration(milliseconds: 100),
        skip: 1, // skip _init ready state
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.baseCurrency,
            'baseCurrency',
            'EUR',
          ),
        ],
      );
    });

    group('toggleWeeklyBrief', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'flips weeklyBrief',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.toggleWeeklyBrief()),
        wait: const Duration(milliseconds: 100),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.weeklyBrief,
            'weeklyBrief',
            isFalse,
          ),
        ],
      );
    });

    group('toggleSpendingAlerts', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'flips spendingAlerts',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.toggleSpendingAlerts()),
        wait: const Duration(milliseconds: 100),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.spendingAlerts,
            'spendingAlerts',
            isFalse,
          ),
        ],
      );
    });

    group('updateThreshold', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'updates largeTransactionThreshold',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.updateThreshold(500)),
        wait: const Duration(milliseconds: 100),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.largeTransactionThreshold,
            'largeTransactionThreshold',
            500.0,
          ),
        ],
      );
    });

    group('updateMonthlySpendingLimit', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'updates monthlySpendingLimit',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.updateMonthlySpendingLimit(2500)),
        wait: const Duration(milliseconds: 100),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.monthlySpendingLimit,
            'monthlySpendingLimit',
            2500.0,
          ),
        ],
      );
    });

    group('toggleReviewNeeded', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'flips reviewNeeded',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.toggleReviewNeeded()),
        wait: const Duration(milliseconds: 100),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.reviewNeeded,
            'reviewNeeded',
            isTrue,
          ),
        ],
      );
    });

    group('currencySymbol', () {
      test('returns symbol from currencies list', () {
        const state = OnboardingPreferencesState(
          currencies: testCurrencies,
          baseCurrency: 'EUR',
        );
        expect(state.currencySymbol, '€');
      });

      test('falls back to \$ when currency not found', () {
        const state = OnboardingPreferencesState(
          currencies: [],
          baseCurrency: 'XYZ',
        );
        expect(state.currencySymbol, '\$');
      });
    });

    group('proceed', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'saves settings, completes onboarding, and emits done',
        setUp: () {
          when(
            () => settingsRepository.updateSettings(any()),
          ).thenAnswer((_) async => testUserSettings);
          when(
            () => onboardingRepository.completeOnboarding(),
          ).thenAnswer((_) async {});
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) async {
          await Future.delayed(const Duration(milliseconds: 50));
          await cubit.proceed();
        },
        wait: const Duration(milliseconds: 300),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.status,
            'status',
            OnboardingPreferencesStatus.submitting,
          ),
          isA<OnboardingPreferencesState>().having(
            (s) => s.status,
            'status',
            OnboardingPreferencesStatus.done,
          ),
        ],
        verify: (_) {
          verify(() => settingsRepository.updateSettings(any())).called(1);
          verify(() => onboardingRepository.completeOnboarding()).called(1);
          verify(() => authCubit.markOnboardingComplete()).called(1);
        },
      );

      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'emits failure when settings update fails',
        setUp: () {
          when(() => settingsRepository.updateSettings(any())).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Save failed'),
          );
        },
        build: buildCubit,
        act: (cubit) async {
          await Future.delayed(const Duration(milliseconds: 50));
          await cubit.proceed();
        },
        wait: const Duration(milliseconds: 300),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.status,
            'status',
            OnboardingPreferencesStatus.submitting,
          ),
          isA<OnboardingPreferencesState>()
              .having(
                (s) => s.status,
                'status',
                OnboardingPreferencesStatus.failure,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'Save failed'),
        ],
        verify: (_) {
          verifyNever(() => onboardingRepository.completeOnboarding());
        },
      );
    });

    group('skip', () {
      blocTest<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        'completes onboarding without saving settings',
        setUp: () {
          when(
            () => onboardingRepository.completeOnboarding(),
          ).thenAnswer((_) async {});
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) async {
          await Future.delayed(const Duration(milliseconds: 50));
          await cubit.skip();
        },
        wait: const Duration(milliseconds: 300),
        skip: 1,
        expect: () => [
          isA<OnboardingPreferencesState>().having(
            (s) => s.status,
            'status',
            OnboardingPreferencesStatus.submitting,
          ),
          isA<OnboardingPreferencesState>().having(
            (s) => s.status,
            'status',
            OnboardingPreferencesStatus.done,
          ),
        ],
        verify: (_) {
          verifyNever(() => settingsRepository.updateSettings(any()));
          verify(() => onboardingRepository.completeOnboarding()).called(1);
        },
      );
    });
  });
}

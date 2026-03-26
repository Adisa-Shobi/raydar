import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockOnboardingRepository onboardingRepository;
  late MockAuthCubit authCubit;

  setUp(() {
    onboardingRepository = MockOnboardingRepository();
    authCubit = MockAuthCubit();
  });

  WelcomeSyncCubit buildCubit() {
    when(
      () => onboardingRepository.completeOnboarding(),
    ).thenAnswer((_) async {});
    when(() => authCubit.markOnboardingComplete()).thenAnswer((_) async {});
    return WelcomeSyncCubit(
      onboardingRepository: onboardingRepository,
      authCubit: authCubit,
    );
  }

  group('WelcomeSyncCubit', () {
    test('initial state has correct defaults', () {
      const state = WelcomeSyncState();
      expect(state.status, WelcomeSyncStatus.initial);
      expect(state.currentTipIndex, 0);
      expect(state.onboardingMarked, isFalse);
    });

    group('_init', () {
      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'completes onboarding and emits ready',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.onboardingMarked,
            'onboardingMarked',
            isTrue,
          ),
          isA<WelcomeSyncState>()
              .having((s) => s.status, 'status', WelcomeSyncStatus.ready)
              .having((s) => s.onboardingMarked, 'onboardingMarked', isTrue),
        ],
        verify: (_) {
          verify(() => onboardingRepository.completeOnboarding()).called(1);
          verify(() => authCubit.markOnboardingComplete()).called(1);
        },
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits ready even when backend completeOnboarding fails',
        setUp: () {
          when(() => onboardingRepository.completeOnboarding()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: () => WelcomeSyncCubit(
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.onboardingMarked,
            'onboardingMarked',
            isTrue,
          ),
          isA<WelcomeSyncState>().having(
            (s) => s.status,
            'status',
            WelcomeSyncStatus.ready,
          ),
        ],
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits ready even when markOnboardingComplete fails',
        setUp: () {
          when(
            () => onboardingRepository.completeOnboarding(),
          ).thenAnswer((_) async {});
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenThrow(Exception('Local storage error'));
        },
        build: () => WelcomeSyncCubit(
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.onboardingMarked,
            'onboardingMarked',
            isTrue,
          ),
          isA<WelcomeSyncState>().having(
            (s) => s.status,
            'status',
            WelcomeSyncStatus.ready,
          ),
        ],
      );
    });

    group('tip rotation', () {
      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'advances currentTipIndex after timer fires',
        build: buildCubit,
        wait: const Duration(seconds: 5),
        skip: 2, // skip onboardingMarked + ready
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.currentTipIndex,
            'currentTipIndex',
            1,
          ),
        ],
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'wraps around to 0 after reaching last tip',
        build: buildCubit,
        wait: Duration(seconds: welcomeTips.length * 4 + 1),
        skip: 2, // skip onboardingMarked + ready
        expect: () => [
          // Tips cycle: 1, 2, 3, 0
          for (var i = 1; i <= welcomeTips.length; i++)
            isA<WelcomeSyncState>().having(
              (s) => s.currentTipIndex,
              'currentTipIndex',
              i % welcomeTips.length,
            ),
        ],
      );
    });

    group('welcomeTips', () {
      test('contains expected number of tips', () {
        expect(welcomeTips.length, 4);
      });

      test('all tips are non-empty strings', () {
        for (final tip in welcomeTips) {
          expect(tip, isNotEmpty);
        }
      });
    });

    group('WelcomeSyncState copyWith', () {
      test('preserves values when no arguments given', () {
        const state = WelcomeSyncState(
          status: WelcomeSyncStatus.ready,
          currentTipIndex: 2,
          onboardingMarked: true,
        );
        final copy = state.copyWith();
        expect(copy.status, WelcomeSyncStatus.ready);
        expect(copy.currentTipIndex, 2);
        expect(copy.onboardingMarked, isTrue);
      });

      test('overrides specified values', () {
        const state = WelcomeSyncState();
        final copy = state.copyWith(
          status: WelcomeSyncStatus.ready,
          currentTipIndex: 3,
          onboardingMarked: true,
        );
        expect(copy.status, WelcomeSyncStatus.ready);
        expect(copy.currentTipIndex, 3);
        expect(copy.onboardingMarked, isTrue);
      });
    });
  });
}

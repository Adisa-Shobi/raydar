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
      () => onboardingRepository.scanInbox(),
    ).thenAnswer((_) async => (processed: 3, isAsync: false));
    when(() => authCubit.markOnboardingComplete()).thenAnswer((_) async {});
    return WelcomeSyncCubit(
      onboardingRepository: onboardingRepository,
      authCubit: authCubit,
    );
  }

  // Tip rotation only starts when processedCount == 0.
  WelcomeSyncCubit buildCubitNoCount() {
    when(
      () => onboardingRepository.scanInbox(),
    ).thenAnswer((_) async => (processed: 0, isAsync: false));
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
      expect(state.processedCount, isNull);
      expect(state.isAsyncScan, isFalse);
    });

    group('_init', () {
      // Note: emit(scanning) fires synchronously in the constructor before
      // bloc_test subscribes, so it is never captured in expectations.

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits scanDone on success without auto-marking onboarding',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>()
              .having((s) => s.status, 'status', WelcomeSyncStatus.scanDone)
              .having((s) => s.processedCount, 'processedCount', 3)
              .having((s) => s.isAsyncScan, 'isAsyncScan', isFalse)
              .having((s) => s.onboardingMarked, 'onboardingMarked', isFalse),
        ],
        verify: (_) {
          verify(() => onboardingRepository.scanInbox()).called(1);
          verifyNever(() => authCubit.markOnboardingComplete());
        },
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits scanDone with isAsyncScan true on 202 response',
        setUp: () {
          when(
            () => onboardingRepository.scanInbox(),
          ).thenAnswer((_) async => (processed: 150, isAsync: true));
        },
        build: () => WelcomeSyncCubit(
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>()
              .having((s) => s.status, 'status', WelcomeSyncStatus.scanDone)
              .having((s) => s.processedCount, 'processedCount', 150)
              .having((s) => s.isAsyncScan, 'isAsyncScan', isTrue)
              .having((s) => s.onboardingMarked, 'onboardingMarked', isFalse),
        ],
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits scanFailed with error message on scan failure',
        setUp: () {
          when(() => onboardingRepository.scanInbox()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
        },
        build: () => WelcomeSyncCubit(
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>()
              .having((s) => s.status, 'status', WelcomeSyncStatus.scanFailed)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error')
              .having((s) => s.onboardingMarked, 'onboardingMarked', isFalse),
        ],
        verify: (_) {
          verifyNever(() => authCubit.markOnboardingComplete());
        },
      );
    });

    group('completeOnboarding', () {
      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'flips onboardingMarked and calls authCubit.markOnboardingComplete',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        skip: 1, // scanDone from _init
        act: (cubit) => cubit.completeOnboarding(),
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.onboardingMarked,
            'onboardingMarked',
            isTrue,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.markOnboardingComplete()).called(1);
        },
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'is idempotent — second call does not re-mark or re-emit',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        skip: 1, // scanDone from _init
        act: (cubit) async {
          await cubit.completeOnboarding();
          await cubit.completeOnboarding();
        },
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.onboardingMarked,
            'onboardingMarked',
            isTrue,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.markOnboardingComplete()).called(1);
        },
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'leaves onboardingMarked false when markOnboardingComplete throws',
        setUp: () {
          when(
            () => onboardingRepository.scanInbox(),
          ).thenAnswer((_) async => (processed: 0, isAsync: false));
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenThrow(Exception('Local storage error'));
        },
        build: () => WelcomeSyncCubit(
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(milliseconds: 100),
        skip: 1, // scanDone from _init
        act: (cubit) => cubit.completeOnboarding(),
        expect: () => [],
        verify: (cubit) {
          expect(cubit.state.onboardingMarked, isFalse);
        },
      );
    });

    group('tip rotation', () {
      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'advances currentTipIndex after timer fires',
        build: buildCubitNoCount,
        wait: const Duration(seconds: 5),
        skip: 1, // scanDone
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
        build: buildCubitNoCount,
        wait: Duration(seconds: welcomeTips.length * 4 + 1),
        skip: 1, // scanDone
        expect: () => [
          for (var i = 1; i <= welcomeTips.length; i++)
            isA<WelcomeSyncState>().having(
              (s) => s.currentTipIndex,
              'currentTipIndex',
              i % welcomeTips.length,
            ),
        ],
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'does not rotate tips when transactions were found',
        build: buildCubit, // processed: 3 → rotation suppressed
        wait: const Duration(seconds: 5),
        skip: 1, // scanDone
        expect: () => [],
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'rotates tips during async scan',
        setUp: () {
          when(
            () => onboardingRepository.scanInbox(),
          ).thenAnswer((_) async => (processed: 150, isAsync: true));
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: () => WelcomeSyncCubit(
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(seconds: 5),
        skip: 1, // scanDone
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.currentTipIndex,
            'currentTipIndex',
            1,
          ),
        ],
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'does not rotate tips when scan failed',
        setUp: () {
          when(() => onboardingRepository.scanInbox()).thenAnswer(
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
        wait: const Duration(seconds: 5),
        skip: 1, // scanFailed
        expect: () => [],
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
          status: WelcomeSyncStatus.scanDone,
          currentTipIndex: 2,
          onboardingMarked: true,
          processedCount: 5,
          isAsyncScan: true,
        );
        final copy = state.copyWith();
        expect(copy.status, WelcomeSyncStatus.scanDone);
        expect(copy.currentTipIndex, 2);
        expect(copy.onboardingMarked, isTrue);
        expect(copy.processedCount, 5);
        expect(copy.isAsyncScan, isTrue);
      });

      test('overrides specified values', () {
        const state = WelcomeSyncState();
        final copy = state.copyWith(
          status: WelcomeSyncStatus.scanDone,
          currentTipIndex: 3,
          onboardingMarked: true,
          processedCount: 10,
          isAsyncScan: true,
        );
        expect(copy.status, WelcomeSyncStatus.scanDone);
        expect(copy.currentTipIndex, 3);
        expect(copy.onboardingMarked, isTrue);
        expect(copy.processedCount, 10);
        expect(copy.isAsyncScan, isTrue);
      });

      test('can set processedCount to null via sentinel', () {
        const state = WelcomeSyncState(processedCount: 5);
        final copy = state.copyWith(processedCount: null);
        expect(copy.processedCount, isNull);
      });

      test('errorMessage persists through status change', () {
        const state = WelcomeSyncState(
          status: WelcomeSyncStatus.scanFailed,
          errorMessage: 'no connected email accounts found',
        );
        final copy = state.copyWith(onboardingMarked: true);
        expect(copy.status, WelcomeSyncStatus.scanFailed);
        expect(copy.errorMessage, 'no connected email accounts found');
        expect(copy.onboardingMarked, isTrue);
      });
    });
  });
}

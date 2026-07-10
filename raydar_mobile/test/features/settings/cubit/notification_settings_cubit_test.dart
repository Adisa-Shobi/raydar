import 'package:bloc_test/bloc_test.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/settings/cubit/notification_settings_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/notification_settings_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockSettingsRepository repository;
  late MockNotificationService notifications;

  setUp(() {
    repository = MockSettingsRepository();
    notifications = MockNotificationService();
    when(
      () => notifications.authorizationStatus(),
    ).thenAnswer((_) async => AuthorizationStatus.authorized);
  });

  NotificationSettingsCubit buildCubit() => NotificationSettingsCubit(
    repository: repository,
    notifications: notifications,
  );

  void stubLoadSuccess() {
    when(
      () => repository.fetchSettings(),
    ).thenAnswer((_) async => testUserSettings);
    when(
      () => repository.fetchCurrencies(),
    ).thenAnswer((_) async => testCurrencies);
  }

  group('NotificationSettingsCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, NotificationSettingsStatus.initial);
      expect(cubit.state.original, isNull);
      expect(cubit.state.current, isNull);
      expect(cubit.state.hasChanges, isFalse);
      expect(cubit.state.isLoaded, isFalse);
    });

    group('loadSettings', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'emits [loading, loaded] with notification preferences and currency symbol',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) => cubit.loadSettings(),
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.status,
            'status',
            NotificationSettingsStatus.loading,
          ),
          isA<NotificationSettingsState>()
              .having(
                (s) => s.status,
                'status',
                NotificationSettingsStatus.loaded,
              )
              .having((s) => s.original, 'original', isNotNull)
              .having((s) => s.current, 'current', isNotNull)
              .having((s) => s.currencySymbol, 'currencySymbol', '\$')
              .having((s) => s.osAuthorized, 'osAuthorized', isTrue),
        ],
      );

      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'reflects OS permission when denied',
        setUp: () {
          stubLoadSuccess();
          when(
            () => notifications.authorizationStatus(),
          ).thenAnswer((_) async => AuthorizationStatus.denied);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadSettings(),
        skip: 1,
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.osAuthorized,
            'osAuthorized',
            isFalse,
          ),
        ],
      );

      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'emits failure on API error',
        setUp: () {
          when(
            () => repository.fetchSettings(),
          ).thenThrow(const ApiException(code: '500', message: 'Server error'));
          when(
            () => repository.fetchCurrencies(),
          ).thenAnswer((_) async => testCurrencies);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadSettings(),
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.status,
            'status',
            NotificationSettingsStatus.loading,
          ),
          isA<NotificationSettingsState>()
              .having(
                (s) => s.status,
                'status',
                NotificationSettingsStatus.failure,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );
    });

    group('toggleWeeklyBrief', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'flips weeklyBrief in current preferences',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.toggleWeeklyBrief();
        },
        skip: 2,
        expect: () => [
          isA<NotificationSettingsState>()
              .having((s) => s.current?.weeklyBrief, 'weeklyBrief', isTrue)
              .having((s) => s.hasChanges, 'hasChanges', isTrue),
        ],
      );
    });

    group('toggleSpendingAlerts', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'flips spendingAlerts in current preferences',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.toggleSpendingAlerts();
        },
        skip: 2,
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.current?.spendingAlerts,
            'spendingAlerts',
            isFalse,
          ),
        ],
      );
    });

    group('updateThreshold', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'updates largeTransactionThreshold',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.updateThreshold(500);
        },
        skip: 2,
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.current?.largeTransactionThreshold,
            'largeTransactionThreshold',
            500.0,
          ),
        ],
      );
    });

    group('updateMonthlySpendingLimit', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'updates monthlySpendingLimit',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.updateMonthlySpendingLimit(3000);
        },
        skip: 2,
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.current?.monthlySpendingLimit,
            'monthlySpendingLimit',
            3000.0,
          ),
        ],
      );
    });

    group('toggleReviewNeeded', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'flips reviewNeeded',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.toggleReviewNeeded();
        },
        skip: 2,
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.current?.reviewNeeded,
            'reviewNeeded',
            isTrue,
          ),
        ],
      );
    });

    group('save', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'emits [saving, saved] on success',
        setUp: () {
          stubLoadSuccess();
          when(
            () => repository.updateSettings(any()),
          ).thenAnswer((_) async => testUserSettings);
        },
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.toggleWeeklyBrief(); // make a change
          await cubit.save();
        },
        skip: 3, // loading, loaded, toggle
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.status,
            'status',
            NotificationSettingsStatus.saving,
          ),
          isA<NotificationSettingsState>()
              .having(
                (s) => s.status,
                'status',
                NotificationSettingsStatus.saved,
              )
              .having((s) => s.hasChanges, 'hasChanges', isFalse),
        ],
      );

      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'emits failure on API error',
        setUp: () {
          stubLoadSuccess();
          when(
            () => repository.updateSettings(any()),
          ).thenThrow(const ApiException(code: '500', message: 'Save failed'));
        },
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.toggleWeeklyBrief();
          await cubit.save();
        },
        skip: 3,
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.status,
            'status',
            NotificationSettingsStatus.saving,
          ),
          isA<NotificationSettingsState>()
              .having(
                (s) => s.status,
                'status',
                NotificationSettingsStatus.loaded,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'Save failed'),
        ],
      );

      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'does nothing when no changes',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          await cubit.save(); // no changes made
        },
        skip: 2,
        expect: () => [],
      );
    });

    group('refreshOsStatus', () {
      blocTest<NotificationSettingsCubit, NotificationSettingsState>(
        'updates osStatus from the OS',
        setUp: () {
          when(
            () => notifications.authorizationStatus(),
          ).thenAnswer((_) async => AuthorizationStatus.denied);
        },
        build: buildCubit,
        act: (cubit) => cubit.refreshOsStatus(),
        expect: () => [
          isA<NotificationSettingsState>().having(
            (s) => s.osAuthorized,
            'osAuthorized',
            isFalse,
          ),
        ],
      );
    });
  });
}

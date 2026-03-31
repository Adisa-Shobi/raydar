import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/settings/cubit/currency_display_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/currency_display_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockSettingsRepository repository;

  setUp(() {
    repository = MockSettingsRepository();
  });

  CurrencyDisplayCubit buildCubit() =>
      CurrencyDisplayCubit(repository: repository);

  void stubLoadSuccess() {
    when(
      () => repository.fetchSettings(),
    ).thenAnswer((_) async => testUserSettings);
    when(
      () => repository.fetchCurrencies(),
    ).thenAnswer((_) async => testCurrencies);
  }

  group('CurrencyDisplayCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, CurrencyDisplayStatus.initial);
      expect(cubit.state.baseCurrency, 'USD');
      expect(cubit.state.dateFormat, 'yyyy-MM-dd');
      expect(cubit.state.timezone, 'UTC');
      expect(cubit.state.timezoneQuery, '');
      expect(cubit.state.hasChanges, isFalse);
    });

    group('loadSettings', () {
      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'emits [loading, loaded] with settings and currencies',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) => cubit.loadSettings(),
        expect: () => [
          isA<CurrencyDisplayState>().having(
            (s) => s.status,
            'status',
            CurrencyDisplayStatus.loading,
          ),
          isA<CurrencyDisplayState>()
              .having((s) => s.status, 'status', CurrencyDisplayStatus.loaded)
              .having((s) => s.currencies.length, 'currencies.length', 3)
              .having((s) => s.baseCurrency, 'baseCurrency', 'USD')
              .having((s) => s.dateFormat, 'dateFormat', 'yyyy-MM-dd')
              .having((s) => s.timezone, 'timezone', 'UTC'),
        ],
      );

      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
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
          isA<CurrencyDisplayState>().having(
            (s) => s.status,
            'status',
            CurrencyDisplayStatus.loading,
          ),
          isA<CurrencyDisplayState>()
              .having((s) => s.status, 'status', CurrencyDisplayStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );
    });

    group('updateCurrency', () {
      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'updates baseCurrency and sets hasChanges',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.updateCurrency('EUR');
        },
        skip: 2,
        expect: () => [
          isA<CurrencyDisplayState>()
              .having((s) => s.baseCurrency, 'baseCurrency', 'EUR')
              .having((s) => s.hasChanges, 'hasChanges', isTrue),
        ],
      );
    });

    group('updateDateFormat', () {
      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'updates dateFormat',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.updateDateFormat('dd/MM/yyyy');
        },
        skip: 2,
        expect: () => [
          isA<CurrencyDisplayState>()
              .having((s) => s.dateFormat, 'dateFormat', 'dd/MM/yyyy')
              .having((s) => s.hasChanges, 'hasChanges', isTrue),
        ],
      );
    });

    group('updateTimezone', () {
      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'updates timezone',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.updateTimezone('America/New_York');
        },
        skip: 2,
        expect: () => [
          isA<CurrencyDisplayState>()
              .having((s) => s.timezone, 'timezone', 'America/New_York')
              .having((s) => s.hasChanges, 'hasChanges', isTrue),
        ],
      );
    });

    group('updateTimezoneQuery', () {
      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'updates timezoneQuery',
        build: buildCubit,
        act: (cubit) => cubit.updateTimezoneQuery('new york'),
        expect: () => [
          isA<CurrencyDisplayState>().having(
            (s) => s.timezoneQuery,
            'timezoneQuery',
            'new york',
          ),
        ],
      );
    });

    group('save', () {
      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'emits [saving, saved] and resets originals on success',
        setUp: () {
          stubLoadSuccess();
          when(
            () => repository.updateSettings(any()),
          ).thenAnswer((_) async => testUpdatedSettings);
        },
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.updateCurrency('EUR');
          await cubit.save();
        },
        skip: 3, // loading, loaded, updateCurrency
        expect: () => [
          isA<CurrencyDisplayState>().having(
            (s) => s.status,
            'status',
            CurrencyDisplayStatus.saving,
          ),
          isA<CurrencyDisplayState>()
              .having((s) => s.status, 'status', CurrencyDisplayStatus.saved)
              .having((s) => s.hasChanges, 'hasChanges', isFalse),
        ],
      );

      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'only sends changed fields in patch',
        setUp: () {
          stubLoadSuccess();
          when(() => repository.updateSettings(any())).thenAnswer(
            (_) async => testUserSettings.copyWith(baseCurrency: 'EUR'),
          );
        },
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          cubit.updateCurrency('EUR');
          await cubit.save();
        },
        skip: 4,
        verify: (_) {
          final captured =
              verify(
                    () => repository.updateSettings(captureAny()),
                  ).captured.single
                  as Map<String, dynamic>;
          expect(captured, {'base_currency': 'EUR'});
          expect(captured.containsKey('date_format'), isFalse);
          expect(captured.containsKey('timezone'), isFalse);
        },
      );

      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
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
          cubit.updateCurrency('EUR');
          await cubit.save();
        },
        skip: 3,
        expect: () => [
          isA<CurrencyDisplayState>().having(
            (s) => s.status,
            'status',
            CurrencyDisplayStatus.saving,
          ),
          isA<CurrencyDisplayState>()
              .having((s) => s.status, 'status', CurrencyDisplayStatus.loaded)
              .having((s) => s.errorMessage, 'errorMessage', 'Save failed'),
        ],
      );

      blocTest<CurrencyDisplayCubit, CurrencyDisplayState>(
        'does nothing when no changes',
        setUp: stubLoadSuccess,
        build: buildCubit,
        act: (cubit) async {
          await cubit.loadSettings();
          await cubit.save();
        },
        skip: 2,
        expect: () => [],
      );
    });
  });
}

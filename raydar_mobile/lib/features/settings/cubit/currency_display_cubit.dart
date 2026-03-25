import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/settings/cubit/currency_display_state.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';

class CurrencyDisplayCubit extends Cubit<CurrencyDisplayState> {
  CurrencyDisplayCubit({required SettingsRepository repository})
    : _repo = repository,
      super(const CurrencyDisplayState());

  final SettingsRepository _repo;

  Future<void> loadSettings() async {
    emit(state.copyWith(status: CurrencyDisplayStatus.loading));
    try {
      final results = await Future.wait([
        _repo.fetchSettings(),
        _repo.fetchCurrencies(),
      ]);
      if (isClosed) return;

      final settings = results[0] as UserSettings;
      final currencies = results[1] as List<Currency>;

      emit(
        state.copyWith(
          status: CurrencyDisplayStatus.loaded,
          currencies: currencies,
          originalCurrency: settings.baseCurrency,
          originalDateFormat: settings.dateFormat,
          originalTimezone: settings.timezone,
          baseCurrency: settings.baseCurrency,
          dateFormat: settings.dateFormat,
          timezone: settings.timezone,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: CurrencyDisplayStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  void updateCurrency(String code) {
    emit(state.copyWith(baseCurrency: code));
  }

  void updateDateFormat(String format) {
    emit(state.copyWith(dateFormat: format));
  }

  void updateTimezone(String tz) {
    emit(state.copyWith(timezone: tz));
  }

  void updateTimezoneQuery(String query) {
    emit(state.copyWith(timezoneQuery: query));
  }

  Future<void> save() async {
    if (!state.hasChanges) return;

    emit(state.copyWith(status: CurrencyDisplayStatus.saving));
    try {
      final patch = <String, dynamic>{};
      if (state.baseCurrency != state.originalCurrency) {
        patch['base_currency'] = state.baseCurrency;
      }
      if (state.dateFormat != state.originalDateFormat) {
        patch['date_format'] = state.dateFormat;
      }
      if (state.timezone != state.originalTimezone) {
        patch['timezone'] = state.timezone;
      }

      final updated = await _repo.updateSettings(patch);
      if (isClosed) return;
      emit(
        state.copyWith(
          status: CurrencyDisplayStatus.saved,
          originalCurrency: updated.baseCurrency,
          originalDateFormat: updated.dateFormat,
          originalTimezone: updated.timezone,
          baseCurrency: updated.baseCurrency,
          dateFormat: updated.dateFormat,
          timezone: updated.timezone,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to save currency/display settings', e, null);
      emit(
        state.copyWith(
          status: CurrencyDisplayStatus.loaded,
          errorMessage: e.message,
        ),
      );
    }
  }
}

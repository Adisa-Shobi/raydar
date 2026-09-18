import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/transactions/cubit/log_spend_state.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';
import 'package:uuid/uuid.dart';

/// Hand-entered transaction behind the dashboard FAB — a spend, or money in.
class LogSpendCubit extends Cubit<LogSpendState> {
  LogSpendCubit({
    required TransactionRepository repository,
    required SettingsRepository settingsRepository,
    required AppEventBus appEventBus,
    String? currency,
    DateTime? now,
  }) : _repository = repository,
       _settingsRepository = settingsRepository,
       _appEventBus = appEventBus,
       clientEntryId = const Uuid().v4(),
       super(
         LogSpendState(
           currency: currency ?? '',
           // Stands in until the currency list lands with the real symbol.
           currencySymbol: currency ?? '',
           occurredAt: now ?? DateTime.now(),
         ),
       );

  final TransactionRepository _repository;
  final SettingsRepository _settingsRepository;
  final AppEventBus _appEventBus;
  final String clientEntryId;

  Future<void> load() async {
    // The dashboard publishes the account's currency for the native shortcut,
    // so a cold start can reach this screen before one has ever loaded. Ask the
    // server rather than guess — the amount is posted in whatever we show.
    if (state.currency.isEmpty) {
      try {
        final settings = await _settingsRepository.fetchSettings();
        emit(
          state.copyWith(
            currency: settings.baseCurrency,
            currencySymbol: settings.baseCurrency,
          ),
        );
      } on ApiException catch (e) {
        AppLogger.error('Failed to resolve base currency for log spend', e);
      }
    }
    await Future.wait([_loadCategories(), _loadCurrencies()]);
  }

  // Both pickers degrade to empty rather than blocking the screen — logging an
  // amount must still work when either list fails to load.
  Future<void> _loadCategories() async {
    try {
      final categories = await _repository.fetchCategories();
      emit(state.copyWith(categories: categories));
    } on ApiException catch (e) {
      AppLogger.error('Failed to load categories for log spend', e);
    }
  }

  Future<void> _loadCurrencies() async {
    try {
      final currencies = await _settingsRepository.fetchCurrencies();
      final match = currencies
          .where((c) => c.code == state.currency)
          .firstOrNull;
      emit(
        state.copyWith(currencies: currencies, currencySymbol: match?.symbol),
      );
    } on ApiException catch (e) {
      AppLogger.error('Failed to load currencies for log spend', e);
    }
  }

  // copyWith drops errorMessage unless it is passed again, so editing a field
  // clears a stale failure on its own.
  void updateAmount(String value) {
    emit(state.copyWith(amount: value));
  }

  void updateDirection(SpendDirection value) {
    emit(state.copyWith(direction: value));
  }

  void updateCategory(String value) {
    emit(state.copyWith(category: value));
  }

  void updateMerchant(String value) {
    emit(state.copyWith(merchant: value));
  }

  void updateOccurredAt(DateTime value) {
    emit(state.copyWith(occurredAt: value));
  }

  void updateCurrency(String code) {
    final match = state.currencies.where((c) => c.code == code).firstOrNull;
    emit(state.copyWith(currency: code, currencySymbol: match?.symbol ?? code));
  }

  Future<void> submit() async {
    final amount = state.parsedAmount;
    if (amount == null || state.status == LogSpendStatus.submitting) return;

    emit(state.copyWith(status: LogSpendStatus.submitting));
    final merchant = state.merchant.trim();
    try {
      final transaction = await _repository.createManualTransaction(
        amount: amount,
        currency: state.currency,
        clientEntryId: clientEntryId,
        occurredAt: state.occurredAt,
        category: state.category,
        merchant: merchant.isEmpty ? null : merchant,
        transactionType: state.direction.wireValue,
      );
      _appEventBus.emit(TransactionUpdatedEvent(transaction));
      emit(state.copyWith(status: LogSpendStatus.success));
    } on ApiException catch (e) {
      emit(
        state.copyWith(status: LogSpendStatus.failure, errorMessage: e.message),
      );
    } catch (e) {
      // Anything else would leave status stuck on submitting, which disables
      // the button for good with nothing shown to the user.
      AppLogger.error('Failed to log spend', e);
      emit(
        state.copyWith(
          status: LogSpendStatus.failure,
          errorMessage: 'Something went wrong. Please try again.',
        ),
      );
    }
  }
}

import 'package:bloc_test/bloc_test.dart';
import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/transactions/cubit/log_spend_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/log_spend_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  setUpAll(() {
    registerFallbackValue(Decimal.zero);
    registerFallbackValue(const DataRefreshRequestedEvent());
  });

  late MockTransactionRepository repository;
  late MockSettingsRepository settingsRepository;
  late MockAppEventBus eventBus;

  setUp(() {
    repository = MockTransactionRepository();
    settingsRepository = MockSettingsRepository();
    eventBus = MockAppEventBus();
  });

  LogSpendCubit buildCubit() => LogSpendCubit(
    repository: repository,
    settingsRepository: settingsRepository,
    appEventBus: eventBus,
    currency: 'USD',
  );

  test('clientEntryId is generated once and reused across submits', () async {
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
        transactionType: any(named: 'transactionType'),
      ),
    ).thenAnswer((_) async => testTransactions.first);

    final cubit = buildCubit();
    final id = cubit.clientEntryId;
    cubit.updateAmount('5.00');

    await cubit.submit();
    await cubit.submit();

    expect(cubit.clientEntryId, id);
    final captured = verify(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: captureAny(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
        transactionType: any(named: 'transactionType'),
      ),
    ).captured;
    expect(captured, [id, id]);
  });

  test('an amount that only double.tryParse accepts is rejected', () async {
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
        transactionType: any(named: 'transactionType'),
      ),
    ).thenAnswer((_) async => testTransactions.first);

    // Validating with double.tryParse but posting Decimal.parse let this
    // through the button and threw at submit.
    final cubit = buildCubit()..updateAmount('Infinity');
    expect(cubit.state.isValid, isFalse);
    await cubit.submit();
    expect(cubit.state.status, LogSpendStatus.idle);
  });

  test('submit sends the merchant, currency and category as entered', () async {
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
        transactionType: any(named: 'transactionType'),
      ),
    ).thenAnswer((_) async => testTransactions.first);
    when(() => settingsRepository.fetchCurrencies()).thenAnswer(
      (_) async => const [
        Currency(
          code: 'GHS',
          name: 'Ghanaian Cedi',
          symbol: 'GH₵',
          decimalPlaces: 2,
        ),
      ],
    );

    when(
      () => repository.fetchCategories(),
    ).thenAnswer((_) async => const <TransactionCategory>[]);

    final cubit = buildCubit();
    await cubit.load();
    cubit
      ..updateAmount('12.50')
      ..updateMerchant('  Melcom  ')
      ..updateCategory('Groceries')
      ..updateCurrency('GHS');

    expect(cubit.state.currencySymbol, 'GH₵');
    await cubit.submit();

    verify(
      () => repository.createManualTransaction(
        amount: Decimal.parse('12.50'),
        currency: 'GHS',
        clientEntryId: cubit.clientEntryId,
        occurredAt: any(named: 'occurredAt'),
        category: 'Groceries',
        merchant: 'Melcom',
        transactionType: 'debit',
      ),
    ).called(1);
  });

  test('a blank merchant is sent as null, not an empty string', () async {
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
        transactionType: any(named: 'transactionType'),
      ),
    ).thenAnswer((_) async => testTransactions.first);

    final cubit = buildCubit()
      ..updateAmount('4.00')
      ..updateMerchant('   ');
    await cubit.submit();

    verify(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: null,
        transactionType: any(named: 'transactionType'),
      ),
    ).called(1);
  });

  test('a credit is submitted with the chosen type and date', () async {
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
        transactionType: any(named: 'transactionType'),
      ),
    ).thenAnswer((_) async => testTransactions.first);

    final yesterday = DateTime(2026, 3, 14);
    final cubit = buildCubit()
      ..updateAmount('80.00')
      ..updateDirection(SpendDirection.credit)
      ..updateOccurredAt(yesterday);

    await cubit.submit();

    verify(
      () => repository.createManualTransaction(
        amount: Decimal.parse('80.00'),
        currency: 'USD',
        clientEntryId: cubit.clientEntryId,
        occurredAt: yesterday,
        category: LogSpendState.defaultCategory,
        merchant: null,
        transactionType: 'credit',
      ),
    ).called(1);
  });

  blocTest<LogSpendCubit, LogSpendState>(
    'submit does nothing when amount is invalid',
    build: buildCubit,
    act: (cubit) => cubit.submit(),
    expect: () => <LogSpendState>[],
    verify: (_) => verifyNever(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
        transactionType: any(named: 'transactionType'),
      ),
    ),
  );

  blocTest<LogSpendCubit, LogSpendState>(
    'submit emits success and posts a TransactionUpdatedEvent',
    build: buildCubit,
    setUp: () {
      when(
        () => repository.createManualTransaction(
          amount: any(named: 'amount'),
          currency: any(named: 'currency'),
          clientEntryId: any(named: 'clientEntryId'),
          occurredAt: any(named: 'occurredAt'),
          category: any(named: 'category'),
          transactionType: any(named: 'transactionType'),
        ),
      ).thenAnswer((_) async => testTransactions.first);
    },
    seed: () => LogSpendState(
      currency: 'USD',
      currencySymbol: r'$',
      occurredAt: DateTime.now(),
      amount: '12.50',
    ),
    act: (cubit) => cubit.submit(),
    expect: () => [
      isA<LogSpendState>().having(
        (s) => s.status,
        'status',
        LogSpendStatus.submitting,
      ),
      isA<LogSpendState>().having(
        (s) => s.status,
        'status',
        LogSpendStatus.success,
      ),
    ],
    verify: (_) {
      verify(
        () => eventBus.emit(any(that: isA<TransactionUpdatedEvent>())),
      ).called(1);
    },
  );

  blocTest<LogSpendCubit, LogSpendState>(
    'submit emits failure with server message on ApiException',
    build: buildCubit,
    setUp: () {
      when(
        () => repository.createManualTransaction(
          amount: any(named: 'amount'),
          currency: any(named: 'currency'),
          clientEntryId: any(named: 'clientEntryId'),
          occurredAt: any(named: 'occurredAt'),
          category: any(named: 'category'),
          transactionType: any(named: 'transactionType'),
        ),
      ).thenThrow(const ApiException(code: 'SERVER_ERROR', message: 'nope'));
    },
    seed: () => LogSpendState(
      currency: 'USD',
      currencySymbol: r'$',
      occurredAt: DateTime.now(),
      amount: '3.00',
    ),
    act: (cubit) => cubit.submit(),
    expect: () => [
      isA<LogSpendState>().having(
        (s) => s.status,
        'status',
        LogSpendStatus.submitting,
      ),
      isA<LogSpendState>()
          .having((s) => s.status, 'status', LogSpendStatus.failure)
          .having((s) => s.errorMessage, 'errorMessage', 'nope'),
    ],
  );
}

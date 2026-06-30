import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockTransactionRepository repository;
  late MockAppEventBus appEventBus;

  setUp(() {
    repository = MockTransactionRepository();
    appEventBus = MockAppEventBus();
  });

  TransactionDetailCubit buildCubit() =>
      TransactionDetailCubit(repository: repository, appEventBus: appEventBus);

  group('TransactionDetailCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, TransactionDetailStatus.initial);
      expect(cubit.state.transaction, isNull);
      expect(cubit.state.isEditing, isFalse);
      expect(cubit.state.hasEdits, isFalse);
    });

    group('loadTransaction', () {
      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'emits [loading, loaded] on success',
        setUp: () {
          when(
            () => repository.fetchTransaction(any()),
          ).thenAnswer((_) async => testTransactionDetail);
          when(
            () => repository.fetchCategories(),
          ).thenAnswer((_) async => testCategories);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadTransaction('txn-detail-1'),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.status,
            'status',
            TransactionDetailStatus.loading,
          ),
          isA<TransactionDetailState>()
              .having((s) => s.status, 'status', TransactionDetailStatus.loaded)
              .having(
                (s) => s.transaction?.id,
                'transaction.id',
                'txn-detail-1',
              )
              .having(
                (s) => s.categories.length,
                'categories.length',
                testCategories.length,
              ),
        ],
      );

      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'emits [loading, failure] on API error',
        setUp: () {
          when(() => repository.fetchTransaction(any())).thenThrow(
            const ApiException(code: '404', message: 'Transaction not found'),
          );
          when(
            () => repository.fetchCategories(),
          ).thenAnswer((_) async => testCategories);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadTransaction('bad-id'),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.status,
            'status',
            TransactionDetailStatus.loading,
          ),
          isA<TransactionDetailState>()
              .having(
                (s) => s.status,
                'status',
                TransactionDetailStatus.failure,
              )
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Transaction not found',
              ),
        ],
      );
    });

    group('editing', () {
      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'startEditing sets isEditing to true',
        build: buildCubit,
        act: (cubit) => cubit.startEditing(),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.isEditing,
            'isEditing',
            isTrue,
          ),
        ],
      );

      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'cancelEditing clears editing state and all edits',
        build: buildCubit,
        seed: () => TransactionDetailState(
          status: TransactionDetailStatus.loaded,
          transaction: testTransactionDetail,
          isEditing: true,
          editedCategory: 'Shopping',
          editedAmount: '99.99',
        ),
        act: (cubit) => cubit.cancelEditing(),
        expect: () => [
          isA<TransactionDetailState>()
              .having((s) => s.isEditing, 'isEditing', isFalse)
              .having((s) => s.editedCategory, 'editedCategory', isNull)
              .having((s) => s.editedAmount, 'editedAmount', isNull)
              .having((s) => s.editedMerchant, 'editedMerchant', isNull),
        ],
      );
    });

    group('field updates', () {
      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'updateCategory sets editedCategory',
        build: buildCubit,
        act: (cubit) => cubit.updateCategory('Shopping'),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.editedCategory,
            'editedCategory',
            'Shopping',
          ),
        ],
      );

      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'updateAmount parses and sets editedAmount',
        build: buildCubit,
        act: (cubit) => cubit.updateAmount('42.50'),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.editedAmount,
            'editedAmount',
            '42.50',
          ),
        ],
      );

      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'updateAmount sets null for invalid input',
        build: buildCubit,
        act: (cubit) => cubit.updateAmount('not-a-number'),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.editedAmount,
            'editedAmount',
            'not-a-number',
          ),
        ],
      );

      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'updateMerchant sets editedMerchant',
        build: buildCubit,
        act: (cubit) => cubit.updateMerchant('New Name'),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.editedMerchant,
            'editedMerchant',
            'New Name',
          ),
        ],
      );
    });

    group('hasEdits', () {
      test('returns false when no fields are edited', () {
        const state = TransactionDetailState();
        expect(state.hasEdits, isFalse);
      });

      test('returns true when any field is edited', () {
        const state = TransactionDetailState(editedCategory: 'Shopping');
        expect(state.hasEdits, isTrue);
      });
    });

    group('saveChanges', () {
      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'emits [saving, saved] and clears edits on success',
        setUp: () {
          when(
            () => repository.updateTransaction(
              any(),
              correctedCategory: any(named: 'correctedCategory'),
              correctedAmount: any(named: 'correctedAmount'),
              correctedMerchant: any(named: 'correctedMerchant'),
            ),
          ).thenAnswer(
            (_) async => testTransactionDetail.copyWith(
              reviewStatus: 'corrected',
              category: 'Shopping',
            ),
          );
        },
        build: buildCubit,
        seed: () => TransactionDetailState(
          status: TransactionDetailStatus.loaded,
          transaction: testTransactionDetail,
          isEditing: true,
          editedCategory: 'Shopping',
        ),
        act: (cubit) => cubit.saveChanges(),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.status,
            'status',
            TransactionDetailStatus.saving,
          ),
          isA<TransactionDetailState>()
              .having((s) => s.status, 'status', TransactionDetailStatus.saved)
              .having((s) => s.isEditing, 'isEditing', isFalse)
              .having((s) => s.editedCategory, 'editedCategory', isNull)
              .having(
                (s) => s.transaction?.reviewStatus,
                'reviewStatus',
                'corrected',
              ),
        ],
        verify: (_) {
          verify(
            () => repository.updateTransaction(
              'txn-detail-1',
              correctedCategory: 'Shopping',
              correctedAmount: null,
              correctedMerchant: null,
            ),
          ).called(1);
        },
      );

      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'emits [saving, loaded] with error on API failure',
        setUp: () {
          when(
            () => repository.updateTransaction(
              any(),
              correctedCategory: any(named: 'correctedCategory'),
              correctedAmount: any(named: 'correctedAmount'),
              correctedMerchant: any(named: 'correctedMerchant'),
            ),
          ).thenThrow(const ApiException(code: '500', message: 'Server error'));
        },
        build: buildCubit,
        seed: () => TransactionDetailState(
          status: TransactionDetailStatus.loaded,
          transaction: testTransactionDetail,
          isEditing: true,
          editedAmount: '99.99',
        ),
        act: (cubit) => cubit.saveChanges(),
        expect: () => [
          isA<TransactionDetailState>().having(
            (s) => s.status,
            'status',
            TransactionDetailStatus.saving,
          ),
          isA<TransactionDetailState>()
              .having((s) => s.status, 'status', TransactionDetailStatus.loaded)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );

      blocTest<TransactionDetailCubit, TransactionDetailState>(
        'does nothing when hasEdits is false',
        build: buildCubit,
        seed: () => TransactionDetailState(
          status: TransactionDetailStatus.loaded,
          transaction: testTransactionDetail,
        ),
        act: (cubit) => cubit.saveChanges(),
        expect: () => <TransactionDetailState>[],
      );
    });
  });
}

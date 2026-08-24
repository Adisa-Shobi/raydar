import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_state.dart';

void main() {
  group('TransactionFilters', () {
    test('empty filters are not active', () {
      const filters = TransactionFilters();
      expect(filters.isActive, isFalse);
      expect(filters.activeCount, 0);
    });

    test('isActive is true when any field is set', () {
      expect(const TransactionFilters(category: 'Food').isActive, isTrue);
      expect(const TransactionFilters(senderId: 's-1').isActive, isTrue);
      expect(TransactionFilters(dateFrom: DateTime(2025)).isActive, isTrue);
      expect(const TransactionFilters(minAmount: 10).isActive, isTrue);
    });

    test('activeCount counts filter groups correctly', () {
      final filters = TransactionFilters(
        senderId: 's-1',
        category: 'Food',
        dateFrom: DateTime(2025),
        dateTo: DateTime(2025, 3),
        minAmount: 10,
      );
      // sender=1, category=1, date range=1, amount range=1
      expect(filters.activeCount, 4);
    });

    test('activeCount counts date range as one', () {
      final filters = TransactionFilters(
        dateFrom: DateTime(2025),
        dateTo: DateTime(2025, 3),
      );
      expect(filters.activeCount, 1);
    });

    test('activeCount counts amount range as one', () {
      const filters = TransactionFilters(minAmount: 10, maxAmount: 100);
      expect(filters.activeCount, 1);
    });

    group('copyWith', () {
      test('updates fields', () {
        const original = TransactionFilters(category: 'Food');
        final updated = original.copyWith(senderId: 's-1');

        expect(updated.category, 'Food');
        expect(updated.senderId, 's-1');
      });

      test('clearSender nullifies sender fields', () {
        const original = TransactionFilters(
          senderId: 's-1',
          senderName: 'Chase',
          category: 'Food',
        );
        final updated = original.copyWith(clearSender: true);

        expect(updated.senderId, isNull);
        expect(updated.senderName, isNull);
        expect(updated.category, 'Food');
      });

      test('clearCategory nullifies category', () {
        const original = TransactionFilters(category: 'Food', senderId: 's-1');
        final updated = original.copyWith(clearCategory: true);

        expect(updated.category, isNull);
        expect(updated.senderId, 's-1');
      });

      test('clearDateRange nullifies both dates', () {
        final original = TransactionFilters(
          dateFrom: DateTime(2025),
          dateTo: DateTime(2025, 3),
        );
        final updated = original.copyWith(clearDateRange: true);

        expect(updated.dateFrom, isNull);
        expect(updated.dateTo, isNull);
      });

      test('clearAmountRange nullifies both amounts', () {
        const original = TransactionFilters(minAmount: 10, maxAmount: 100);
        final updated = original.copyWith(clearAmountRange: true);

        expect(updated.minAmount, isNull);
        expect(updated.maxAmount, isNull);
      });
    });
  });

  group('TransactionListState', () {
    test('isEmpty is true when loaded with no transactions', () {
      const state = TransactionListState(status: TransactionListStatus.loaded);
      expect(state.isEmpty, isTrue);
    });

    test('isEmpty is false when loading', () {
      const state = TransactionListState(status: TransactionListStatus.loading);
      expect(state.isEmpty, isFalse);
    });

    test('isSearching is true when searchQuery is non-empty', () {
      const state = TransactionListState(searchQuery: 'coffee');
      expect(state.isSearching, isTrue);
    });

    test('isSearching is false when searchQuery is empty', () {
      const state = TransactionListState();
      expect(state.isSearching, isFalse);
    });

    test('copyWith allows setting cursor to null', () {
      const state = TransactionListState(cursor: 'abc');
      final updated = state.copyWith(cursor: null);
      expect(updated.cursor, isNull);
    });

    test('copyWith allows setting errorMessage to null', () {
      const state = TransactionListState(errorMessage: 'error');
      final updated = state.copyWith(errorMessage: null);
      expect(updated.errorMessage, isNull);
    });

    test('copyWith preserves cursor when not provided', () {
      const state = TransactionListState(cursor: 'abc');
      final updated = state.copyWith(status: TransactionListStatus.loaded);
      expect(updated.cursor, 'abc');
    });
  });

  group('currencySymbol', () {
    test('defaults to empty until a page loads', () {
      const state = TransactionListState();
      expect(state.currencySymbol, '');
    });

    test('copyWith sets the symbol', () {
      const state = TransactionListState();
      expect(state.copyWith(currencySymbol: '£').currencySymbol, '£');
    });

    test('copyWith with null keeps the previous symbol', () {
      const state = TransactionListState(currencySymbol: '£');
      expect(state.copyWith(currencySymbol: null).currencySymbol, '£');
    });
  });
}

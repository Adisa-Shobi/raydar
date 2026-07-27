import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/models/models.dart';

/// Generic, brand-free sample data for the pre-signin welcome carousel.
final sampleTransactions = [
  Transaction(
    id: 'sample-salary',
    merchantName: 'Salary',
    category: 'Income',
    amount: Decimal.parse('530.00'),
    originalCurrency: 'USD',
    currencySymbol: r'$',
    transactionType: 'credit',
    confidenceScore: 1,
    transactionDate: DateTime(2026, 7, 1),
    reviewStatus: 'approved',
  ),
  Transaction(
    id: 'sample-transfer',
    merchantName: 'Transfer to Alex',
    category: 'Transfer',
    amount: Decimal.parse('75.00'),
    originalCurrency: 'USD',
    currencySymbol: r'$',
    confidenceScore: 1,
    transactionDate: DateTime(2026, 7, 3),
    reviewStatus: 'approved',
  ),
  Transaction(
    id: 'sample-groceries',
    merchantName: 'Groceries',
    category: 'Groceries',
    amount: Decimal.parse('40.00'),
    originalCurrency: 'USD',
    currencySymbol: r'$',
    confidenceScore: 1,
    transactionDate: DateTime(2026, 7, 5),
    reviewStatus: 'approved',
  ),
  Transaction(
    id: 'sample-transport',
    merchantName: 'Transport',
    category: 'Transport',
    amount: Decimal.parse('11.00'),
    originalCurrency: 'USD',
    currencySymbol: r'$',
    confidenceScore: 1,
    transactionDate: DateTime(2026, 7, 6),
    reviewStatus: 'approved',
  ),
  Transaction(
    id: 'sample-coffee',
    merchantName: 'Coffee',
    category: 'Food & Drink',
    amount: Decimal.parse('3.00'),
    originalCurrency: 'USD',
    currencySymbol: r'$',
    confidenceScore: 1,
    transactionDate: DateTime(2026, 7, 6),
    reviewStatus: 'approved',
  ),
];

/// Spend-only rows for the hook screen, filtered by meaning (not position)
/// so reordering sampleTransactions can't silently change what shows.
final sampleSpendRows = sampleTransactions
    .where((t) => t.transactionType != 'credit')
    .toList();

/// Sum of [sampleSpendRows], so the headline total can never drift from
/// the rows shown under it.
final sampleMonthlySpend = sampleSpendRows.fold(
  Decimal.zero,
  (sum, t) => sum + t.amount,
);

/// Illustrative month-over-month change shown on the hook screen.
const sampleSpendTrendPercent = 8;

const sampleCurrencies = [
  (symbol: '₦', name: 'Naira'),
  (symbol: '₵', name: 'Cedi'),
  (symbol: 'KSh', name: 'Shilling'),
  (symbol: 'R', name: 'Rand'),
  (symbol: r'$', name: 'Dollar'),
  (symbol: '···', name: 'Other'),
];

/// Category → icon mapping shared by every sample transaction row.
IconData iconForCategory(String category) => switch (category) {
  'Income' => Icons.south_west_rounded,
  'Transfer' => Icons.north_east_rounded,
  'Groceries' => Icons.shopping_cart_outlined,
  'Transport' => Icons.directions_car_outlined,
  'Food & Drink' => Icons.coffee_outlined,
  _ => Icons.receipt_long_outlined,
};

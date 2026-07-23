import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/bank_coverage.dart';

void main() {
  group('BankCoverage.fromJson', () {
    test('parses valid JSON', () {
      final json = {
        'bank_name': 'Kuda Microfinance Bank',
        'logo_url': 'https://cdn.example.com/kuda.png',
        'taken': [
          {'type': 'debit', 'status': 'live'},
          {'type': 'credit', 'status': 'in_review'},
        ],
      };

      final bank = BankCoverage.fromJson(json);

      expect(bank.bankName, 'Kuda Microfinance Bank');
      expect(bank.logoUrl, 'https://cdn.example.com/kuda.png');
      expect(bank.taken.length, 2);
      expect(bank.taken.first.type, 'debit');
      expect(bank.taken.first.status, 'live');
      expect(bank.takenTypes, {'debit': 'live', 'credit': 'in_review'});
    });

    test('tolerates missing optional fields', () {
      final bank = BankCoverage.fromJson({'bank_name': 'Zenith Bank'});

      expect(bank.bankName, 'Zenith Bank');
      expect(bank.logoUrl, isNull);
      expect(bank.taken, isEmpty);
      expect(bank.takenTypes, isEmpty);
    });

    test('tolerates entirely empty JSON', () {
      final bank = BankCoverage.fromJson(const {});

      expect(bank.bankName, '');
      expect(bank.taken, isEmpty);
    });

    test('keeps unknown statuses as raw strings', () {
      final bank = BankCoverage.fromJson({
        'bank_name': 'Access Bank',
        'taken': [
          {'type': 'debit', 'status': 'quarantined'},
        ],
      });

      expect(bank.takenTypes, {'debit': 'quarantined'});
    });

    test('skips malformed taken entries and empty types', () {
      final bank = BankCoverage.fromJson({
        'bank_name': 'UBA',
        'taken': [
          'not-a-map',
          {'status': 'live'},
          {'type': 'credit', 'status': 'live'},
        ],
      });

      expect(bank.taken.length, 2);
      // entry without a type parses but is excluded from the gating map
      expect(bank.takenTypes, {'credit': 'live'});
    });
  });
}

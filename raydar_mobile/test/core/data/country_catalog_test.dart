import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/data/country_catalog.dart';

void main() {
  group('CountryCatalog', () {
    test('exposes a non-trivial list of countries', () {
      expect(CountryCatalog.all.length, greaterThan(150));
    });

    test('codes are 2-char uppercase ISO 3166-1 alpha-2', () {
      for (final c in CountryCatalog.all) {
        expect(c.code, matches(RegExp(r'^[A-Z]{2}$')), reason: c.name);
      }
    });

    test('is sorted by name', () {
      final names = CountryCatalog.all.map((c) => c.name).toList();
      final sorted = [...names]..sort();
      expect(names, sorted);
    });

    test('contains known countries', () {
      expect(CountryCatalog.nameForCode('NG'), isNotNull);
      expect(CountryCatalog.nameForCode('KE'), isNotNull);
      expect(CountryCatalog.nameForCode('US'), isNotNull);
    });

    test('nameForCode is case-insensitive and null for unknown', () {
      expect(
        CountryCatalog.nameForCode('ng'),
        CountryCatalog.nameForCode('NG'),
      );
      expect(CountryCatalog.nameForCode('ZZ'), isNull);
    });
  });
}

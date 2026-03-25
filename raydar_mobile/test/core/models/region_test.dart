import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/region.dart';

void main() {
  group('Region', () {
    group('fromJson', () {
      test('parses valid JSON', () {
        final json = {'code': 'us', 'name': 'United States'};

        final region = Region.fromJson(json);

        expect(region.code, 'us');
        expect(region.name, 'United States');
      });
    });
  });
}

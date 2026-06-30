import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/feature_flags/override.dart';

void main() {
  group('parseOverride', () {
    final cases = <(String name, String input, Map<String, bool> want)>[
      ('empty', '', <String, bool>{}),
      ('single true', 'a=true', {'a': true}),
      ('single false', 'a=false', {'a': false}),
      ('multiple', 'a=true,b=false,c=on', {'a': true, 'b': false, 'c': true}),
      ('whitespace tolerated', ' a = true , b = 0 ', {'a': true, 'b': false}),
      ('unknown value drops', 'a=maybe,b=true', {'b': true}),
      ('malformed pair drops', 'a,b=true', {'b': true}),
      ('empty key drops', '=true,b=false', {'b': false}),
      ('whitespace-only key drops', '  =true,b=false', {'b': false}),
      ('numeric alias 1/0', 'a=1,b=0', {'a': true, 'b': false}),
      ('off alias', 'a=off,b=on', {'a': false, 'b': true}),
      ('mixed case value', 'a=True,b=FALSE', {'a': true, 'b': false}),
      // Matches Go's strings.Cut behavior: split on the first '=' only.
      ('value contains equals', 'a=b=c,d=true', {'d': true}),
    ];

    for (final c in cases) {
      test(c.$1, () {
        expect(parseOverride(c.$2), equals(c.$3));
      });
    }
  });
}

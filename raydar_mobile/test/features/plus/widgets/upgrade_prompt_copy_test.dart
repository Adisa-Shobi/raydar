import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/features/plus/widgets/upgrade_prompt_copy.dart';

void main() {
  group('UpgradePromptCopy.forTrigger', () {
    test('tenure returns non-empty headline, valueProp, and a glyph', () {
      final copy = UpgradePromptCopy.forTrigger('tenure');
      expect(copy.headline, isNotEmpty);
      expect(copy.valueProp, isNotEmpty);
      expect(copy.glyph, isA<IconData>());
    });

    test('unknown trigger id falls back to generic copy (non-empty)', () {
      final copy = UpgradePromptCopy.forTrigger('unknown_trigger_xyz');
      expect(copy.headline, isNotEmpty);
      expect(copy.valueProp, isNotEmpty);
      expect(copy.glyph, isA<IconData>());
    });

    test('all known trigger ids return distinct headlines', () {
      final tenure = UpgradePromptCopy.forTrigger('tenure');
      final unknown = UpgradePromptCopy.forTrigger('__fallback__');
      // Tenure has dedicated copy, not the generic fallback.
      expect(tenure.headline, isNot(equals(unknown.headline)));
    });
  });
}

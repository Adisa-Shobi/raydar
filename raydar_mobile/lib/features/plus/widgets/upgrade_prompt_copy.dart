import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/conversion/triggers/tenure_trigger.dart';

/// Static presentation copy for each conversion trigger. The dynamic,
/// count-bearing line is owned by the trigger itself (via [PromptRequest.contextLine]);
/// this class provides the fixed framing that doesn't change between shows.
class UpgradePromptCopy {
  const UpgradePromptCopy._({
    required this.headline,
    required this.valueProp,
    required this.glyph,
  });

  final String headline;
  final String valueProp;
  final IconData glyph;

  /// Returns copy for the given trigger id, falling back to generic Plus copy
  /// for unknown ids (keeps future triggers renderable even before copy lands).
  factory UpgradePromptCopy.forTrigger(String triggerId) {
    return switch (triggerId) {
      TenureTrigger.triggerId => const UpgradePromptCopy._(
        headline: 'Make the most of Raydar',
        valueProp:
            'Unlock insights, recurring detection, and multi-currency tracking.',
        glyph: Icons.auto_awesome_rounded,
      ),
      _ => const UpgradePromptCopy._(
        headline: 'Unlock Raydar Plus',
        valueProp: 'Get the full picture of your finances.',
        glyph: Icons.star_rounded,
      ),
    };
  }
}

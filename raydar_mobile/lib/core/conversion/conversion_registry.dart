import 'package:raydar_mobile/core/conversion/conversion_trigger.dart';
import 'package:raydar_mobile/core/conversion/triggers/tenure_trigger.dart';
import 'package:raydar_mobile/core/conversion/triggers/trial_ending_trigger.dart';

/// The single registry of active conversion triggers.
/// To add a new trigger: implement [ConversionTrigger], add it here, add its
/// [Flag] const. No engine or presentation edits needed.
List<ConversionTrigger> buildTriggers() => [
  TenureTrigger(),
  TrialEndingTrigger(),
];

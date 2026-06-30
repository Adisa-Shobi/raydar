import 'package:flutter/foundation.dart';
import 'package:growthbook_sdk_flutter/growthbook_sdk_flutter.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/feature_flags/eval_context.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';
import 'package:raydar_mobile/core/feature_flags/override.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

typedef ExperimentExposureCallback = void Function(GBTrackData data);

class FeatureFlagsService extends ChangeNotifier {
  FeatureFlagsService({
    GrowthBookSDK? sdk,
    Map<String, bool>? overrides,
    this.onExperimentExposure,
  }) : _sdk = sdk,
       _overrides = overrides ?? parseOverride(AppConfig.featureFlagsOverride);

  GrowthBookSDK? _sdk;
  EvalContext? _context;
  final Map<String, bool> _overrides;
  final ExperimentExposureCallback? onExperimentExposure;
  final Map<String, DateTime> _lastLogged = <String, DateTime>{};

  static const Duration _dedupeWindow = Duration(minutes: 5);

  Future<void> initialize() async {
    if (_sdk != null) return;
    if (AppConfig.growthbookClientKey.isEmpty) {
      AppLogger.info('Feature flags: noop mode (client key empty)');
      return;
    }
    try {
      final sdk = await GBSDKBuilderApp(
        apiKey: AppConfig.growthbookClientKey,
        hostURL: AppConfig.growthbookApiHost,
        growthBookTrackingCallBack: _trackingCallback,
        backgroundSync: true,
        refreshHandler: (_) => notifyListeners(),
      ).initialize();
      adoptSdk(sdk);
      AppLogger.info('Feature flags: connected');
    } catch (err, stack) {
      AppLogger.error('Feature flags: init failed', err, stack);
      _sdk = null;
    }
  }

  /// Adopts a ready SDK and flushes any context that was cached before the
  /// SDK existed (the auth stream can fire updateContext mid-init).
  @visibleForTesting
  void adoptSdk(GrowthBookSDK sdk) {
    _sdk = sdk;
    if (_context != null) {
      sdk.setAttributes(_context!.toAttributes());
    }
    notifyListeners();
  }

  Future<void> updateContext(EvalContext context) async {
    _context = context;
    _sdk?.setAttributes(context.toAttributes());
    notifyListeners();
  }

  Future<void> clearContext() async {
    _context = null;
    _sdk?.setAttributes(const <String, dynamic>{});
    notifyListeners();
  }

  bool isEnabled(Flag flag) {
    if (_overrides.containsKey(flag.key)) {
      return _overrides[flag.key]!;
    }
    final sdk = _sdk;
    if (sdk == null) return flag.defaultValue;
    try {
      final result = sdk.evalFeature(flag.key);
      if (result.source == GBFeatureSource.unknownFeature) {
        _logOnce(
          flag.key,
          'unknown_key',
          'Feature flags: key not found, returning default',
        );
        return flag.defaultValue;
      }
      return result.on;
    } catch (err, stack) {
      _logOnce(
        flag.key,
        'eval_error',
        'Feature flags: eval threw, returning default',
      );
      AppLogger.error('Feature flags eval error for ${flag.key}', err, stack);
      return flag.defaultValue;
    }
  }

  EvalContext? get context => _context;

  void _logOnce(String flagKey, String errKind, String message) {
    final key = '$flagKey|$errKind';
    final now = DateTime.now();
    final last = _lastLogged[key];
    if (last != null && now.difference(last) < _dedupeWindow) return;
    _lastLogged[key] = now;
    AppLogger.warning('$message [flag=$flagKey err_kind=$errKind]');
  }

  void _trackingCallback(GBTrackData data) {
    AppLogger.info(
      'Feature flags: experiment exposure '
      '[experiment=${data.experiment.key} '
      'variation=${data.experimentResult.variationID} '
      'in_experiment=${data.experimentResult.inExperiment}]',
    );
    onExperimentExposure?.call(data);
  }
}

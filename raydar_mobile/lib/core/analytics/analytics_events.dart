/// Constants for analytics events and parameters to ensure consistency
/// and prevent typos in string keys across the application.
class AnalyticsEvents {
  static const String experimentViewed = 'Experiment_Viewed';
  static const String screenViewed = 'Screen_Viewed';
  static const String signupCompleted = 'Signup_Completed';
  static const String emailProviderConnected = 'Email_Provider_Connected';
  static const String paywallViewed = 'Paywall_Viewed';
  static const String connectPrimerShown = 'Connect_Primer_Shown';
  static const String connectPrimerContinued = 'Connect_Primer_Continued';
  static const String connectPrimerDismissed = 'Connect_Primer_Dismissed';

  /// Fired once, the first time a user sees a non-empty ledger. Sits between
  /// emailProviderConnected and the trial->paid conversion in the funnel the
  /// trial-metric query reads.
  static const String activationFirstTransaction =
      'Activation_First_Transaction';
}

class AnalyticsParams {
  static const String method = 'Method';
  static const String provider = 'Provider';
  static const String screen = 'Screen';
  static const String placement = 'Placement';
  static const String context = 'Context';
  static const String experiment = 'Experiment';
  static const String variation = 'Variation';
}

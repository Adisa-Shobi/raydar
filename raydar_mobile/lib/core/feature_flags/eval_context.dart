class EvalContext {
  const EvalContext({
    required this.userHash,
    this.countryOfResidence = '',
    this.countriesOfBanking = const <String>[],
    this.planTier = 'free',
    this.platform = '',
    this.appVersion = '',
  });

  final String userHash;
  final String countryOfResidence;
  final List<String> countriesOfBanking;
  final String planTier;
  final String platform;
  final String appVersion;

  Map<String, dynamic> toAttributes() {
    return {
      if (userHash.isNotEmpty) 'id': userHash,
      if (userHash.isNotEmpty) 'user_hash': userHash,
      if (countryOfResidence.isNotEmpty)
        'country_of_residence': countryOfResidence,
      if (countriesOfBanking.isNotEmpty)
        'countries_of_banking': countriesOfBanking,
      if (planTier.isNotEmpty) 'plan_tier': planTier,
      if (platform.isNotEmpty) 'platform': platform,
      if (appVersion.isNotEmpty) 'app_version': appVersion,
    };
  }
}

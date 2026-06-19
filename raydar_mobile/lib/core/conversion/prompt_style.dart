/// How the conversion prompt is presented to the user.
enum PromptStyle {
  /// A compact bottom sheet that frames the offer, then opens the paywall.
  modal,

  /// A slim, bottom-anchored overlay that survives navigation.
  banner,
}

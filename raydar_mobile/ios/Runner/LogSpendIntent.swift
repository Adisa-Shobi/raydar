import AppIntents
import Foundation

/// Logs a spend without opening the app — Siri, Spotlight, or a prebuilt
/// iCloud Shortcut that passes parameters directly.
@available(iOS 16.0, *)
struct LogSpendIntent: AppIntent {
  static let title: LocalizedStringResource = "Log Spend"
  // Together, these two let the intent run without forcing a device unlock.
  static let openAppWhenRun = false
  static let authenticationPolicy: IntentAuthenticationPolicy = .alwaysAllowed

  @Parameter(title: "Amount")
  var amount: Double

  @Parameter(title: "Category", optionsProvider: TopCategoriesProvider())
  var category: String?

  // Non-optional on purpose: App Intents only prompts for parameters it must
  // have, and a spend with no merchant reads as "Unknown" everywhere in the app.
  @Parameter(title: "Merchant")
  var merchant: String

  /// Empty means the account's base currency, which only the server knows.
  @Parameter(title: "Currency")
  var currency: String?

  // Every promptable parameter must appear here or requestValue throws on iOS 18.
  static var parameterSummary: some ParameterSummary {
    Summary("Log \(\.$amount) as \(\.$category) at \(\.$merchant)") {
      \.$currency
    }
  }

  enum LogSpendError: LocalizedError {
    case notSignedIn
    case notSaved
    case badAmount
    case badCurrency
    var errorDescription: String? {
      switch self {
      case .notSaved:
        return "Couldn't save that spend. Unlock your phone and try again."
      case .notSignedIn:
        return "Open Raydar and sign in first"
      case .badAmount:
        return "Enter an amount greater than zero."
      case .badCurrency:
        return "Use a three-letter currency code, like USD."
      }
    }
  }

  // Never await the network here — the intent has a ~30s budget.
  func perform() async throws -> some IntentResult & ProvidesDialog {
    guard KeychainReader.accessToken() != nil else {
      throw LogSpendError.notSignedIn
    }
    // Siri and Shortcuts hand over whatever the user said. An entry the server
    // is certain to reject would sit in the queue as a poison pill, so it never
    // gets queued — and the dialog must not claim it was logged.
    guard amount.isFinite, amount > 0, amount < 10_000_000_000 else {
      throw LogSpendError.badAmount
    }
    let resolvedCurrency =
      currency?.uppercased() ?? UserDefaults.standard.string(forKey: NativeDefaults.currency)
    if let resolvedCurrency, resolvedCurrency.count != 3 {
      throw LogSpendError.badCurrency
    }

    // Stamped here, not server-side, so a late upload keeps the real time.
    let entry = PendingEntry(
      id: UUID(),
      amount: amount,
      category: category,
      merchant: merchant,
      occurredAt: .now,
      currency: resolvedCurrency
    )
    guard PendingQueue.append(entry) else {
      throw LogSpendError.notSaved
    }
    Uploader.enqueue(entry)
    return .result(dialog: IntentDialog(stringLiteral: entry.confirmation))
  }
}

@available(iOS 16.0, *)
struct RaydarShortcuts: AppShortcutsProvider {
  static var appShortcuts: [AppShortcut] {
    AppShortcut(
      intent: LogSpendIntent(),
      phrases: [
        "Log spend in \(.applicationName)",
        "Add a transaction to \(.applicationName)",
      ],
      shortTitle: "Log Spend",
      systemImageName: "plus.viewfinder"
    )
  }
}

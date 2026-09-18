import AppIntents

/// Category picker for `LogSpendIntent`. Reads the user's most-used
/// categories from shared storage; a new user has none, so falls back to a
/// fixed starter list matching what the backend's `categories` reference
/// table seeds (`raydar-backend/internal/core/database/migrations/
/// 000002_create_reference_tables.up.sql`) — kept in sync by hand since
/// native code can't read the backend migration at runtime. Income is left
/// out throughout: this intent only ever logs a spend.
@available(iOS 16.0, *)
struct TopCategoriesProvider: DynamicOptionsProvider {
  static let starterCategories = [
    "Food & Drink",
    "Transport",
    "Shopping",
    "Bills & Utilities",
    "Entertainment",
    "Health & Wellness",
    "Travel",
    "Groceries",
    "Subscriptions",
    "Housing & Rent",
    "Transfers & Payments",
    "Other",
  ]

  func results() async throws -> [String] {
    guard let stored = UserDefaults.standard.stringArray(forKey: NativeDefaults.topCategories)?
      .filter({ $0.caseInsensitiveCompare("Income") != .orderedSame }),
      !stored.isEmpty
    else {
      return Self.starterCategories
    }
    return stored.contains("Other") ? stored : stored + ["Other"]
  }
}

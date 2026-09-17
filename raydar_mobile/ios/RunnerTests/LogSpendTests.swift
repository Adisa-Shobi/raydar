import XCTest

@testable import Runner

final class LogSpendTests: XCTestCase {
  func testConfirmationWithCurrencyAndCategory() {
    let entry = PendingEntry(
      id: UUID(), amount: 1500, category: "Food", merchant: nil,
      occurredAt: .now, currency: "KES")
    // Formatted amount + category, never a raw Double, never "sent"/"uploaded".
    XCTAssertTrue(entry.confirmation.contains("1,500"))
    XCTAssertTrue(entry.confirmation.contains("Food"))
    XCTAssertFalse(entry.confirmation.lowercased().contains("sent"))
  }

  func testConfirmationOmitsCategoryWhenNil() {
    let entry = PendingEntry(
      id: UUID(), amount: 42, category: nil, merchant: nil,
      occurredAt: .now, currency: "USD")
    XCTAssertFalse(entry.confirmation.contains("·"))
  }

  func testConfirmationKeepsCentsForFractionalAmount() {
    let entry = PendingEntry(
      id: UUID(), amount: 12.50, category: nil, merchant: nil,
      occurredAt: .now, currency: "USD")
    // Rounding to whole units understates the spend the server recorded.
    XCTAssertTrue(entry.confirmation.contains("12.50"))
  }

  func testConfirmationFallsBackToPlainNumberWithoutCurrency() {
    let entry = PendingEntry(
      id: UUID(), amount: 99.5, category: nil, merchant: nil,
      occurredAt: .now, currency: nil)
    XCTAssertTrue(entry.confirmation.contains("99.5"))
  }

  func testPendingQueueMarkConfirmedRemovesEntry() {
    let entry = PendingEntry(
      id: UUID(), amount: 10, category: "Other", merchant: "Shop",
      occurredAt: .now, currency: "KES")
    // This writes to the real Application Support store — a failed assertion
    // must not leave the entry behind for the next run.
    defer { PendingQueue.markConfirmed(id: entry.id) }
    XCTAssertTrue(PendingQueue.append(entry))
    XCTAssertTrue(PendingQueue.pendingEntries().contains { $0.id == entry.id })

    PendingQueue.markConfirmed(id: entry.id)
    XCTAssertFalse(PendingQueue.pendingEntries().contains { $0.id == entry.id })
  }

  @available(iOS 16.0, *)
  func testTopCategoriesProviderAlwaysEndsWithOther() async throws {
    defer { UserDefaults.standard.removeObject(forKey: NativeDefaults.topCategories) }
    UserDefaults.standard.removeObject(forKey: NativeDefaults.topCategories)
    let starter = try await TopCategoriesProvider().results()
    XCTAssertEqual(starter.last, "Other")

    UserDefaults.standard.set(["Groceries", "Transport"], forKey: NativeDefaults.topCategories)
    let ranked = try await TopCategoriesProvider().results()
    XCTAssertEqual(ranked.last, "Other")
  }
}

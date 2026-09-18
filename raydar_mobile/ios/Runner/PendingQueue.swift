import Foundation

/// UserDefaults keys written by Flutter — SharedPreferences prefixes every key
/// with `flutter.`, so these must carry it too.
enum NativeDefaults {
  static let currency = "flutter.raydar_currency_code"
  static let topCategories = "flutter.raydar_top_categories"
  static let apiBaseURL = "flutter.raydar_api_base_url"
}

/// One spend logged via the Shortcut, queued until the server confirms it.
/// `id` is the `client_entry_id` every retry reuses, so retries never double-post.
struct PendingEntry: Codable {
  let id: UUID
  let amount: Double
  let category: String?
  let merchant: String?
  let occurredAt: Date
  let currency: String?
  /// When this entry joined the queue. Ages off a permanently-rejected entry
  /// without trusting `occurredAt`, which the user's clock can place in the future.
  var enqueuedAt: Date?

  init(
    id: UUID, amount: Double, category: String?, merchant: String?, occurredAt: Date,
    currency: String?, enqueuedAt: Date? = Date()
  ) {
    self.id = id
    self.amount = amount
    self.category = category
    self.merchant = merchant
    self.occurredAt = occurredAt
    self.currency = currency
    self.enqueuedAt = enqueuedAt
  }

  /// Says what was recorded, not that it was delivered — upload is async.
  var confirmation: String {
    let amountText = Self.amountText(amount, currency: currency)
    guard let category, !category.isEmpty else { return amountText }
    return "\(amountText) · \(category)"
  }

  private static func amountText(_ amount: Double, currency: String?) -> String {
    if let currency {
      let formatter = NumberFormatter()
      formatter.numberStyle = .currency
      formatter.currencyCode = currency
      // Fraction digits come from the currency — 2 for USD, 0 for JPY.
      if let formatted = formatter.string(from: amount as NSNumber) {
        return formatted
      }
    }
    let plain = NumberFormatter()
    plain.numberStyle = .decimal
    plain.maximumFractionDigits = 2
    return plain.string(from: amount as NSNumber) ?? String(amount)
  }
}

/// File-backed queue of pending spends.
enum PendingQueue {
  private static let ioQueue = DispatchQueue(label: "com.raydar.pendingQueue")

  /// The intent decodes the whole file on a ~30s budget, so the queue cannot be
  /// allowed to grow without limit. Oldest entries lose.
  static let maxEntries = 200

  private static var fileURL: URL {
    let dir = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
    return dir.appendingPathComponent("pending_spends.plist")
  }

  private static func load() throws -> [PendingEntry] {
    let data: Data
    do {
      data = try Data(contentsOf: fileURL)
    } catch {
      let nsError = error as NSError
      if nsError.domain == NSCocoaErrorDomain && nsError.code == NSFileReadNoSuchFileError {
        return []
      }
      throw error
    }
    return try PropertyListDecoder().decode([PendingEntry].self, from: data)
  }

  @discardableResult
  private static func save(_ entries: [PendingEntry]) -> Bool {
    guard let data = try? PropertyListEncoder().encode(entries) else { return false }
    let dir = fileURL.deletingLastPathComponent()
    try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
    // The default .complete is unreadable while locked — when this writes.
    do {
      try data.write(
        to: fileURL,
        options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication]
      )
      return true
    } catch {
      return false
    }
  }

  /// False means the entry was not persisted and must not be reported as logged.
  static func append(_ entry: PendingEntry) -> Bool {
    ioQueue.sync {
      var entries: [PendingEntry]
      do {
        entries = try load()
      } catch is DecodingError {
        entries = []  // Unreadable file — nothing left to preserve.
      } catch {
        return false  // Readable later, maybe: never overwrite it with one entry.
      }
      entries.append(entry)
      if entries.count > maxEntries {
        entries.removeFirst(entries.count - maxEntries)
      }
      return save(entries)
    }
  }

  /// Call only on a verified 2xx — a 5xx still completes the task "successfully".
  static func markConfirmed(id: UUID) {
    ioQueue.sync {
      guard var entries = try? load() else { return }
      guard entries.contains(where: { $0.id == id }) else { return }
      entries.removeAll { $0.id == id }
      save(entries)
    }
  }

  static func clear() {
    ioQueue.sync { try? FileManager.default.removeItem(at: fileURL) }
  }

  static func pendingEntries() -> [PendingEntry] {
    ioQueue.sync { (try? load()) ?? [] }
  }
}

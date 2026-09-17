import Foundation
import Security

/// Reads the auth token from flutter_secure_storage's keychain item.
enum KeychainReader {
  private static let service = "flutter_secure_storage_service"
  private static let accessTokenKey = "access_token"

  static func accessToken() -> String? {
    let query: [String: Any] = [
      kSecClass as String: kSecClassGenericPassword,
      kSecAttrService as String: service,
      kSecAttrAccount as String: accessTokenKey,
      kSecReturnData as String: true,
      kSecMatchLimit as String: kSecMatchLimitOne,
    ]
    var result: AnyObject?
    let status = SecItemCopyMatching(query as CFDictionary, &result)
    guard status == errSecSuccess, let data = result as? Data else { return nil }
    return String(data: data, encoding: .utf8)
  }
}

/// Background upload session for pending spends.
enum Uploader {
  private static let sessionIdentifier =
    (Bundle.main.bundleIdentifier ?? "com.raydar.raydarMobile") + ".uploader"

  private static let session: URLSession = {
    let config = URLSessionConfiguration.background(withIdentifier: sessionIdentifier)
    config.sessionSendsLaunchEvents = true
    return URLSession(configuration: config, delegate: UploaderDelegate.shared, delegateQueue: nil)
  }()

  static func bodyFileURL(for id: UUID) -> URL {
    FileManager.default.temporaryDirectory
      .appendingPathComponent(id.uuidString)
      .appendingPathExtension("json")
  }

  static func reconnectBackgroundSession() {
    _ = session
  }

  static func enqueue(_ entry: PendingEntry) {
    // No published host means the app has never launched on this device, so
    // the flavour's API is unknown — guessing one risks posting a dev spend to
    // production. The entry stays queued for PendingSpendDrainService.
    guard let base = UserDefaults.standard.string(forKey: NativeDefaults.apiBaseURL),
      let url = URL(string: base + "/transactions"),
      let token = KeychainReader.accessToken()
    else { return }

    var body: [String: Any] = [
      "amount": String(format: "%.2f", entry.amount),
      // Lowercased: UUID().uuidString is uppercase, and a canonical id keeps
      // this interchangeable with the app's own Dart-generated ones.
      "client_entry_id": entry.id.uuidString.lowercased(),
      "occurred_at": ISO8601DateFormatter().string(from: entry.occurredAt),
    ]
    if let category = entry.category { body["category"] = category }
    if let merchant = entry.merchant { body["merchant"] = merchant }
    // Omitted means the account's base currency.
    if let currency = entry.currency { body["currency"] = currency }

    guard let payload = try? JSONSerialization.data(withJSONObject: body) else { return }

    // Background upload tasks read the body from disk, not memory.
    let tmpURL = bodyFileURL(for: entry.id)
    guard (try? payload.write(to: tmpURL)) != nil else { return }

    var request = URLRequest(url: url)
    request.httpMethod = "POST"
    request.setValue("application/json", forHTTPHeaderField: "Content-Type")
    request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")

    let task = session.uploadTask(with: request, fromFile: tmpURL)
    // Survives app termination — how a relaunched session identifies the entry.
    task.taskDescription = entry.id.uuidString
    task.resume()
  }
}

final class UploaderDelegate: NSObject, URLSessionTaskDelegate {
  static let shared = UploaderDelegate()

  /// Set by AppDelegate on a background relaunch; must be called once every
  /// task has finished.
  var backgroundCompletionHandler: (() -> Void)?

  func urlSession(_ session: URLSession, task: URLSessionTask, didCompleteWithError error: Error?) {
    guard let idString = task.taskDescription, let id = UUID(uuidString: idString) else { return }
    try? FileManager.default.removeItem(at: Uploader.bodyFileURL(for: id))

    guard error == nil,
      let response = task.response as? HTTPURLResponse,
      (200..<300).contains(response.statusCode)
    else { return }
    PendingQueue.markConfirmed(id: id)
  }

  func urlSessionDidFinishEvents(forBackgroundURLSession session: URLSession) {
    DispatchQueue.main.async {
      self.backgroundCompletionHandler?()
      self.backgroundCompletionHandler = nil
    }
  }
}


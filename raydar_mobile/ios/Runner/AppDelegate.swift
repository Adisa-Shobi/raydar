import Flutter
import UIKit
import UserNotifications

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    UNUserNotificationCenter.current().delegate = self
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    PendingQueueChannel.register(with: engineBridge.pluginRegistry)
  }

  // Reattach to the background session so UploaderDelegate can process queued completions.
  override func application(
    _ application: UIApplication,
    handleEventsForBackgroundURLSession identifier: String,
    completionHandler: @escaping () -> Void
  ) {
    UploaderDelegate.shared.backgroundCompletionHandler = completionHandler
    Uploader.reconnectBackgroundSession()
  }
}

/// Flutter access to `PendingQueue` for the app-side drain-on-resume backstop.
enum PendingQueueChannel {
  static let name = "com.raydar.pendingQueue"

  static func register(with registry: FlutterPluginRegistry) {
    guard let registrar = registry.registrar(forPlugin: "PendingQueueChannel") else { return }
    let channel = FlutterMethodChannel(name: name, binaryMessenger: registrar.messenger())
    channel.setMethodCallHandler { call, result in
      switch call.method {
      case "getPendingEntries":
        result(PendingQueue.pendingEntries().map(Self.encode))
      case "markConfirmed":
        guard let args = call.arguments as? [String: Any],
          let idString = args["id"] as? String,
          let id = UUID(uuidString: idString)
        else {
          result(FlutterError(code: "invalid_args", message: "Missing or invalid id", details: nil))
          return
        }
        PendingQueue.markConfirmed(id: id)
        result(nil)
      case "clearPending":
        PendingQueue.clear()
        result(nil)
      default:
        result(FlutterMethodNotImplemented)
      }
    }
  }

  private static func encode(_ entry: PendingEntry) -> [String: Any] {
    var dict: [String: Any] = [
      "id": entry.id.uuidString.lowercased(),
      "amount": entry.amount,
      "occurredAt": ISO8601DateFormatter().string(from: entry.occurredAt),
      // Pre-cap entries have none; they are already at least that old.
      "enqueuedAt": ISO8601DateFormatter().string(from: entry.enqueuedAt ?? entry.occurredAt),
    ]
    if let category = entry.category { dict["category"] = category }
    if let merchant = entry.merchant { dict["merchant"] = merchant }
    if let currency = entry.currency { dict["currency"] = currency }
    return dict
  }
}

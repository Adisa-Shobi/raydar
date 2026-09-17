import AppIntents
import Foundation

/// Member of BOTH Runner and RaydarControls so the type resolves in either process.
@available(iOS 18.0, *)
struct OpenLogSpendIntent: AppIntent {
  static let title: LocalizedStringResource = "Log a spend"
  static let description = IntentDescription("Opens Raydar ready to log a spend.")
  // The system opens the universal link, which launches the app on the route.
  // Opening it from inside the app would bounce to Safari instead.
  static let openAppWhenRun = false
  static let isDiscoverable = false

  // ponytail: domain sniffed from the bundle id, mirroring the associated-domains
  // entitlements. Promote to a build setting if a fourth flavour appears.
  private static var deepLinkDomain: String {
    let id = Bundle.main.bundleIdentifier ?? ""
    let isPreProduction = id.contains(".dev") || id.contains(".staging")
    return isPreProduction ? "link.staging.raydarhq.com" : "link.raydarhq.com"
  }

  func perform() async throws -> some IntentResult & OpensIntent {
    let url = URL(string: "https://\(Self.deepLinkDomain)/log-spend")!
    return .result(opensIntent: OpenURLIntent(url))
  }
}

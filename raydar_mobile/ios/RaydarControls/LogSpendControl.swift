import AppIntents
import SwiftUI
import WidgetKit

@main
struct RaydarControls: WidgetBundle {
  var body: some Widget {
    LogSpendControl()
  }
}

/// Controls can't prompt for an amount, so this opens the app's log-spend screen
/// rather than running `LogSpendIntent` in the extension's own container.
@available(iOS 18.0, *)
struct LogSpendControl: ControlWidget {
  static let kind = "com.raydar.raydarMobile.LogSpendControl"

  var body: some ControlWidgetConfiguration {
    StaticControlConfiguration(kind: Self.kind) {
      ControlWidgetButton(action: OpenLogSpendIntent()) {
        Label("Log a spend", systemImage: "plus.viewfinder")
      }
    }
    .displayName("Log a spend")
    .description("Open Raydar ready to log a spend.")
  }
}

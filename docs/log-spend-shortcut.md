# Log Spend — authoring the iCloud shortcut

`LOG_SPEND_SHORTCUT_URL` in each `env*.json` holds the iCloud link the
"Add to Shortcuts" buttons open (`settings_screen.dart`, `empty_dashboard.dart`).
Empty falls back to `shortcuts://`, which just opens the Shortcuts app.

This is a manual, once-per-flavour step. It cannot be scripted — there is no
API for creating or sharing a shortcut.

## What already works without any of this

`RaydarShortcuts: AppShortcutsProvider` (`ios/Runner/LogSpendIntent.swift`)
registers the Log Spend action at install. Siri, Spotlight and the Shortcuts
app find it with no link and no user setup. The iCloud link only exists to give
users a prebuilt shortcut with the parameters already filled in.

## Why one link per flavour

A shortcut stores the bundle id of the app whose action it runs. Against a
different bundle id Shortcuts shows "This action requires APPNAME but it may
not be installed", and there is no user-facing way to re-point it — the
shortcut has to be rebuilt on a device running the correct build. Exporting a
`.shortcut` file carries the same references, so it is not a way around this.

| Flavour | Bundle id | Display name |
|---|---|---|
| dev | `com.raydar.raydarMobile.dev` | Raydar Dev |
| staging | `com.raydar.raydarMobile.staging` | Raydar Staging |
| production | `com.raydar.raydarMobile` | Raydar |

`APP_DISPLAY_NAME` (set per build configuration in `project.pbxproj`, read by
`Info.plist`) is what makes these distinguishable in the Shortcuts app when
more than one flavour is installed.

## Authoring

No prerequisite settings. ("Allow Untrusted Shortcuts" was removed in iOS 15 —
Apple's Shortcuts guide still documents it, but the toggle is gone and shared
shortcuts are signed automatically. Ignore any instructions mentioning it.)

Per flavour:

1. Install that flavour's build on the device.
2. Shortcuts → **+** → add the **Log Spend** action, choosing it under the
   matching display name from the table above. Name and save it.
3. Open the shortcut's **editor** — the share control is inside the editor,
   reached from the button on the shortcut tile, not from the shortcut list.
4. Share icon → **Copy iCloud Link** → **Copy Link**.
5. Paste into that flavour's `env*.json` as `LOG_SPEND_SHORTCUT_URL`.

The auto-registered App Shortcut (the one Siri and Spotlight already find)
cannot itself be shared — step 2 builds your own shortcut wrapping the same
action, and that is what gets the link.

Author from an Apple ID the team controls. The link is public and static — the
same URL for every recipient, no per-user or per-device id — and "Stop Sharing"
invalidates it for everyone at once.

## Known unknown

A developer reports that the same iCloud link offers only "Add", without the
import/setup questions, when opened from inside an iOS app rather than from
Mail ([forum thread](https://developer.apple.com/forums/thread/759049), no
replies). Our buttons open it from inside the app via `url_launcher`, so we are
on that path. Our shortcut has no import questions, so this should not matter —
but it is unconfirmed either way. Worth watching when testing on device.

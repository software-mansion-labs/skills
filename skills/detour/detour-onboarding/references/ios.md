# Detour iOS SDK: setup reference

Docs (Markdown): https://detour.swmansion.com/docs/sdk/ios/sdk-installation.md, https://detour.swmansion.com/docs/sdk/ios/sdk-usage.md, https://detour.swmansion.com/docs/sdk/ios/testing.md, https://detour.swmansion.com/docs/sdk/ios/api-reference.md

## Contents
- Requirements
- Install
- Register the Detour host
- Initialize and handle links
- Analytics
- Platform testing notes
- Check the installed SDK

## Requirements

- iOS 15+ deployment target. Xcode 14 or newer: the manifests declare Swift 5.5, but the sources use Swift 5.7 syntax (`if let x {`).
- An app built with the iOS 27 SDK must use the UIScene lifecycle (SceneDelegate or SwiftUI `App`). Without it, the app crashes at launch on iOS 27.
- `resolveInitialLink` is unavailable in app extensions. Call Detour from the app target only.

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-installation.md, section "Requirements"

## Install

Swift Package Manager in Xcode: File > Add Package Dependencies…, enter `https://github.com/software-mansion-labs/ios-detour`, and add the product `Detour` to the app target. In a `Package.swift`:

```swift
.package(url: "https://github.com/software-mansion-labs/ios-detour", from: "1.3.0"),
// in the app target's dependencies:
.product(name: "Detour", package: "ios-detour"),
```

CocoaPods: the CocoaPods trunk ends at `Detour` 1.2.0, so point the pod at the release tag. Add the `pod` line to the app target in the existing Podfile, raise `platform :ios` to `'15.0'` if it is lower, run `pod install`, and open the `.xcworkspace`.

```ruby
platform :ios, '15.0'
pod 'Detour', :git => 'https://github.com/software-mansion-labs/ios-detour.git', :tag => '1.3.0'   # inside the app target block
```

The package bundles `PrivacyInfo.xcprivacy`; there is nothing to configure. Tell the user that the App Store Connect privacy answers must cover the data Detour collects.

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-installation.md, section "Swift Package Manager"; https://detour.swmansion.com/docs/sdk/ios/privacy.md, section "App Store Connect questionnaire"

## Register the Detour host

Universal Links: in Xcode select the app target > Signing & Capabilities > + Capability > Associated Domains, and add the Associated Domains entry that the Dashboard generates for the app. The entitlements file then contains:

```xml
<key>com.apple.developer.associated-domains</key>
<array>
  <string>applinks:YOUR_ORG.godetour.link</string>
</array>
```

- If the app is assigned to a custom domain, the Dashboard generates the entry for that domain. Add only the host the app is assigned to. A host change needs a new build.
- Detour serves `/.well-known/apple-app-site-association` itself, built from the Bundle ID and Team ID saved in the Dashboard. Do not add server files.
- Manual signing: enable Associated Domains on the App ID in the Apple Developer portal (Certificates, Identifiers & Profiles > Identifiers > the App ID > Edit), save, and regenerate the provisioning profiles that use that App ID. This is not done in App Store Connect.

Custom scheme (optional; the Dashboard does not generate it). Add it under the target's Info > URL Types, or in `Info.plist`:

```xml
<key>CFBundleURLTypes</key>
<array>
  <dict>
    <key>CFBundleURLSchemes</key>
    <array><string>myapp</string></array>
  </dict>
</array>
```

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-installation.md, section "Link capabilities"

## Initialize and handle links

Read the key and App ID from build settings, not from Swift literals. In the target's `.xcconfig` (or as User-Defined build settings):

```text
// Publishable API Key from the Detour Dashboard
DETOUR_API_KEY = YOUR_API_KEY
// App ID from the Detour Dashboard
DETOUR_APP_ID = YOUR_APP_ID
```

In `Info.plist`, add the String keys `DetourAPIKey` = `$(DETOUR_API_KEY)` and `DetourAppID` = `$(DETOUR_APP_ID)`. Build the config once and pass the same value to every call:

```swift
// DetourConfig+App.swift
import Foundation
import Detour

extension DetourConfig {
    static let app = DetourConfig(
        apiKey: Bundle.main.object(forInfoDictionaryKey: "DetourAPIKey") as? String ?? "",
        appID: Bundle.main.object(forInfoDictionaryKey: "DetourAppID") as? String ?? ""
        // Defaults: shouldUseClipboard: true, linkProcessingMode: .all
    )
}
```

Default path, UIKit with a SceneDelegate:

```swift
// SceneDelegate.swift
import UIKit
import Detour

final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession,
               options connectionOptions: UIScene.ConnectionOptions) {
        // ... existing window setup ...
        // Returns the link that opened this scene, or the deferred link. Also mounts analytics.
        Detour.shared.resolveInitialLink(config: .app, connectionOptions: connectionOptions) { result in
            Task { @MainActor in self.handle(result) }
        }
    }

    // Universal Links that arrive while the app runs
    func scene(_ scene: UIScene, continue userActivity: NSUserActivity) {
        guard userActivity.activityType == NSUserActivityTypeBrowsingWeb,
              let url = userActivity.webpageURL else { return }
        Task { @MainActor in
            let result = await Detour.shared.processLink(url, config: .app)
            self.handle(result)
        }
    }

    // Custom scheme links that arrive while the app runs (optional)
    func scene(_ scene: UIScene, openURLContexts URLContexts: Set<UIOpenURLContext>) {
        guard let url = URLContexts.first?.url else { return }
        Task { @MainActor in
            let result = await Detour.shared.processLink(url, config: .app)
            self.handle(result)
        }
    }

    private func handle(_ result: DetourResult) {
        guard let link = result.link else { return } // no link, not matched, or over the click limit
        // link.type: .deferred, .verified (Universal Link), .scheme
        // link.route: "/products/42?color=red" (percent-encoded), link.pathname, link.params
        // Navigate to link.route with the app's router.
    }
}
```

Other lifecycles (check `Info.plist` for `UIApplicationSceneManifest` and the sources for `@main struct …: App`):
- SwiftUI `App`: call `Detour.shared.processLink(url, config: .app)` in `.onOpenURL` on the root view. SwiftUI delivers Universal Links and the link that opened the app there, not to `.onContinueUserActivity`. For the deferred link, call `resolveInitialLink(config: .app, launchOptions: launchOptions)` in `application(_:didFinishLaunchingWithOptions:)` of an app delegate attached with `@UIApplicationDelegateAdaptor`. That completion returns only the deferred link.
- AppDelegate without scenes (only for an app built with an SDK older than iOS 27): call the same `launchOptions` overload in `didFinishLaunchingWithOptions` and return `true`. Call `processLink(url, config:)` in `application(_:continue:restorationHandler:)` and `application(_:open:options:)`. The link that opened the app arrives there, not in the completion.

Rules:
- In a scene app, iOS does not call the AppDelegate `continue` and `open url` callbacks, so put runtime handling in the SceneDelegate. Do not also call the `launchOptions` overload from the AppDelegate: the first call takes the deferred link, and the scene call then returns an empty result (`InitialLinkSession.swift`).
- Call `resolveInitialLink` in `scene(_:willConnectTo:options:)` for every scene. It runs once per session; a later call returns an empty result unless `connectionOptions` carries a link.
- Call the async `processLink(_:config:)` for every runtime link, even if the app's router also handles the URL. It resolves short links and records the Universal Link click. The synchronous `processLink(_:)` does neither.
- A link that opens the app while the deferred match runs replaces the deferred link, and the completion returns an empty result. The completion waits until the app is active.
- `route` keeps percent-encoding; `params` are decoded (`+` becomes a space). For web links the first path segment (`APP_HASH`) is removed; for `myapp://products/42` the route is `/products/42`.
- `Detour` and `DetourAnalytics` are `@MainActor`. Call them from the main actor.
- `shouldUseClipboard` (default `true`) reads a web URL from the clipboard on first launch for matching. iOS can show its paste alert before the app's UI. `false` removes the alert and lowers the iOS match rate; ask the user before changing it.
- `linkProcessingMode: .deferredOnly` makes `processLink` return empty results and record no clicks for runtime links. Use it only if the app's own router handles runtime links.

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-usage.md, sections "Resolve the initial link", "Handle runtime links", "Handle resolved links"

## Analytics

```swift
DetourAnalytics.logEvent(.purchase, data: ["value": 29.99, "currency": "USD"]) // predefined name
DetourAnalytics.logEvent("promo_banner_tap", data: ["placement": "home_top"])  // custom name
DetourAnalytics.logRetention("day_7_return")                                   // retention stream only
```

- `logEvent` takes a `DetourEventName` or a `String` (custom name). Cases: `.login`, `.search`, `.share`, `.signUp`, `.tutorialBegin`, `.tutorialComplete`, `.reEngage`, `.invite`, `.openedFromPushNotification`, `.addPaymentInfo`, `.addShippingInfo`, `.addToCart`, `.removeFromCart`, `.refund`, `.viewItem`, `.beginCheckout`, `.purchase`, `.adImpression`.
- Custom names must match `^[a-z0-9_]{1,64}$`. Names that start with `af_` or `dt_` and the name `opened_via_universal_link` are reserved. From 1.3.0 the SDK drops an invalid name and logs `[Detour:ANALYTICS] Event "…" dropped: …`. 1.2.0 sends any string without a check, and Detour stores it, so follow the rules yourself there. Keep names fixed and put changing values such as IDs in `data`: up to 500 custom names per app; `data` at most 2,048 bytes as JSON.
- `data` must contain JSON types only. Otherwise the SDK sends the event without `data` (`AnalyticsNetwork.swift`).
- `logRetention(name)` feeds the retention stream only and takes no `data`.
- `resolveInitialLink` mounts analytics. Call `Detour.shared.mountAnalytics(config: .app)` only if the app uses `processLink` without `resolveInitialLink`. A second mount does nothing.
- Events logged before analytics are mounted are dropped, with the log `Analytics not initialized` (`AnalyticsEmitter.swift`).
- The SDK sends `app_open` itself. Never log `app_open` and never call `logRetention("app_open")`.

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-usage.md, section "Analytics"; https://detour.swmansion.com/docs/platform/fundamentals/analytics.md, section "Custom event names"

## Platform testing notes

- Before App Store release, a deferred test runs on a simulator: uninstall, open the link in Safari on the simulator, then build and run from Xcode.
- Each deferred test needs a new click: uninstall, click, install, open. To iterate without reinstalling, call `Detour.shared.resetSession(allowDeferredRetry: true)` inside `#if DEBUG` before `resolveInitialLink`, and still click the link again before each run.
- On a device, tap the link in Notes or Messages. Typing it into the Safari address bar does not open the app.
- Apple's CDN refetches the association file within 24 hours, and devices refresh it about once a week.
- Most SDK log messages are debug level. On a device, use Console.app with the subsystem `com.swmansion.detour` and debug messages turned on. `[Detour:CLICK_LIMIT_ERROR]` means the plan's click limit blocked a Universal Link.

```bash
xcrun simctl openurl booted "myapp://products/42"                                  # expect .scheme, route /products/42
xcrun simctl openurl booted "https://YOUR_ORG.godetour.link/APP_HASH/products/42"  # expect .verified, route /products/42
curl -s https://YOUR_ORG.godetour.link/.well-known/apple-app-site-association      # what Detour serves
curl -s https://app-site-association.cdn-apple.com/a/v1/YOUR_ORG.godetour.link     # what Apple's CDN holds
xcrun simctl spawn booted log stream --level debug --predicate 'subsystem == "com.swmansion.detour"'
```

Full version: https://detour.swmansion.com/docs/sdk/ios/testing.md, sections "Testing runtime links", "Debugging"; https://detour.swmansion.com/docs/sdk/ios/custom-storage.md, section "Reset for testing"

## Check the installed SDK

This reference matches ios-detour 1.3.0. Find the installed version and sources:

```bash
grep -A6 '"ios-detour"' *.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved *.xcworkspace/xcshareddata/swiftpm/Package.resolved 2>/dev/null
ls ~/Library/Developer/Xcode/DerivedData/*/SourcePackages/checkouts/ios-detour/Sources/Detour/   # SPM sources
grep -n "Detour (" Podfile.lock && ls Pods/Detour/Sources/Detour/                                  # CocoaPods
git ls-remote --tags https://github.com/software-mansion-labs/ios-detour                           # latest release
```

Public API in `Sources/Detour/` (list it with `grep -n "public" *.swift`): `Detour.swift` (`Detour.shared`, `resolveInitialLink`, `processLink`, `mountAnalytics`, `resetSession`), `Models.swift` (`DetourConfig`, `DetourResult`, `DetourLink`, `LinkType`, `LinkProcessingMode`), `DetourAnalytics.swift` (`logEvent`, `logRetention`), `AnalyticsTypes.swift` (`DetourEventName`), `DetourConstants.swift` (`sdkVersion`). If the installed sources differ from this file, follow the sources and tell the user what differed.

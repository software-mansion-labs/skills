# iOS: Branch / AppsFlyer to Detour

Docs (Markdown): https://detour.swmansion.com/docs/sdk/ios/sdk-installation.md, https://detour.swmansion.com/docs/sdk/ios/sdk-usage.md, https://detour.swmansion.com/docs/sdk/ios/testing.md, https://detour.swmansion.com/docs/sdk/ios/api-reference.md

## Contents
- Find the old SDK
- Links: replace the domain
- Install: add Detour
- Initialization and link handling
- Analytics calls
- Remove leftovers

## Find the old SDK

Run from the iOS project root:

```bash
# Dependencies: Podfile, Podfile.lock, Package.swift, Package.resolved, Xcode project
grep -rniE "branch|appsflyer" --include='Podfile' --include='Podfile.lock' --include='Package.swift' --include='Package.resolved' --include='project.pbxproj' .
# Code (Swift and Objective-C)
grep -rnE "BranchSDK|import Branch|Branch/Branch\.h|Branch\.getInstance|Branch getInstance|BranchScene|BranchEvent|BranchUniversalObject|AppsFlyerLib|AFEvent|DeepLinkDelegate|didResolveDeepLink|onConversionData" --include='*.swift' --include='*.m' --include='*.h' .
# Info.plist, entitlements, build settings
grep -rnE "branch_key|branch_universal_link_domains|app\.link|onelink\.me|NSUserTrackingUsageDescription|NSAdvertisingAttributionReportEndpoint" --include='*.plist' --include='*.entitlements' --include='*.xcconfig' .
grep -rniE "branch|appsflyer|af_dev" --include='*.xcconfig' --include=".env*" .
```

What the hits mean:
- Branch: `pod 'BranchSDK'` (older: `pod 'Branch'`), SPM package `ios-branch-sdk-spm`, `import BranchSDK` (older: `import Branch`), `Info.plist` keys `branch_key` and `branch_universal_link_domains`, SceneDelegate calls on `BranchScene.shared()`.
- AppsFlyer: `pod 'AppsFlyerFramework'` (or `AppsFlyerFramework/Strict`), SPM packages `AppsFlyerFramework-Static`, `-Dynamic` or `-Strict` with product `AppsFlyerLib`, `import AppsFlyerLib`, dev key and Apple App ID set on `AppsFlyerLib.shared()`.
- Check whether the app has a SceneDelegate (`UIApplicationSceneManifest` in `Info.plist`) or a SwiftUI `@main struct …: App`. That decides the Detour variant below.

## Links: replace the domain

Before (Branch), entitlements:

```xml
<string>applinks:yourapp.app.link</string>
<string>applinks:yourapp-alternate.app.link</string>
```

Before (AppsFlyer), entitlements:

```xml
<string>applinks:yourapp.onelink.me</string>
```

After (Detour): add the Associated Domains entry that the Dashboard generates for the app (target > Signing & Capabilities > Associated Domains):

```xml
<key>com.apple.developer.associated-domains</key>
<array>
  <string>applinks:YOUR_ORG.godetour.link</string>
</array>
```

- If the app is assigned to a custom domain, the Dashboard generates the entry for that domain. Add only the host the app is assigned to.
- Detour serves `/.well-known/apple-app-site-association` itself, built from the Bundle ID and Team ID saved in the Dashboard. No server work is needed.
- Manual signing: Associated Domains must be enabled on the App ID in the Apple Developer portal (Certificates, Identifiers & Profiles > Identifiers > the App ID > Edit). It already is if the old SDK used Universal Links. Regenerate the provisioning profiles after any change.
- Ask the user before removing the old `applinks:` entries: without them, old Branch or AppsFlyer links no longer open the app directly. Links created in Branch or AppsFlyer are not Detour links; recreate the ones still in use in Detour.
- Keep the `CFBundleURLTypes` schemes the app still opens. Detour handles them as `.scheme` links.

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-installation.md, section "Link capabilities"

## Install: add Detour

Add Detour now and keep the old SDK until every old call is replaced, so the project keeps building in between. Remove the old package in "Remove leftovers". How to remove it then:
- SPM: Xcode > project > Package Dependencies, select `ios-branch-sdk-spm` or the `AppsFlyerFramework-*` package, click −. Check the target's Frameworks, Libraries list for the old product.
- CocoaPods: delete the `pod 'BranchSDK'` / `pod 'Branch'` / `pod 'AppsFlyerFramework'` line and run `pod install`.

Add Detour (iOS 15+ deployment target). Swift Package Manager in Xcode: File > Add Package Dependencies…, enter `https://github.com/software-mansion-labs/ios-detour`, and add the product `Detour` to the app target. In a `Package.swift`:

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

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-installation.md, section "Swift Package Manager"

## Initialization and link handling

Before (Branch), AppDelegate:

```swift
import BranchSDK // older SDKs: import Branch

func application(_ application: UIApplication,
                 didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
    Branch.getInstance().initSession(launchOptions: launchOptions) { params, error in
        // params["$canonical_url"] ... navigate
    }
    return true
}

func application(_ app: UIApplication, open url: URL,
                 options: [UIApplication.OpenURLOptionsKey: Any] = [:]) -> Bool {
    Branch.getInstance().application(app, open: url, options: options)
    return true
}

func application(_ application: UIApplication, continue userActivity: NSUserActivity,
                 restorationHandler: @escaping ([UIUserActivityRestoring]?) -> Void) -> Bool {
    Branch.getInstance().continue(userActivity)
    return true
}
// Scene apps: BranchScene.shared().scene(scene, continue: userActivity)
//             BranchScene.shared().scene(scene, openURLContexts: URLContexts)
```

Before (AppsFlyer), AppDelegate:

```swift
import AppsFlyerLib

class AppDelegate: UIResponder, UIApplicationDelegate, AppsFlyerLibDelegate, DeepLinkDelegate {
    func application(_ application: UIApplication,
                     didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
        AppsFlyerLib.shared().appsFlyerDevKey = "YOUR_AF_DEV_KEY"
        AppsFlyerLib.shared().appleAppID = "YOUR_APPLE_APP_ID"
        AppsFlyerLib.shared().delegate = self
        AppsFlyerLib.shared().deepLinkDelegate = self
        return true
    }

    func applicationDidBecomeActive(_ application: UIApplication) {
        AppsFlyerLib.shared().start() // scene apps: in a didBecomeActiveNotification observer
    }

    // Unified Deep Linking: deferred and direct links
    func didResolveDeepLink(_ result: DeepLinkResult) {
        guard result.status == .found, let deepLink = result.deepLink else { return }
        let value = deepLink.deeplinkValue // deepLink.isDeferred: deferred or direct
    }

    // Conversion data (older integrations also read deferred deep links here)
    func onConversionDataSuccess(_ installData: [AnyHashable: Any]) {}
    func onConversionDataFail(_ error: Error!) {}

    func application(_ app: UIApplication, open url: URL,
                     options: [UIApplication.OpenURLOptionsKey: Any] = [:]) -> Bool {
        AppsFlyerLib.shared().handleOpen(url, options: options)
        return true
    }

    func application(_ application: UIApplication, continue userActivity: NSUserActivity,
                     restorationHandler: @escaping ([UIUserActivityRestoring]?) -> Void) -> Bool {
        AppsFlyerLib.shared().continue(userActivity, restorationHandler: nil)
        return true
    }
}
```

After (Detour). Read the key and App ID from build settings, not from Swift literals. In the target's `.xcconfig` (or as User-Defined build settings):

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

Other lifecycles:
- SwiftUI `App`: call `Detour.shared.processLink(url, config: .app)` in `.onOpenURL` on the root view. SwiftUI delivers Universal Links and the link that opened the app there, not to `.onContinueUserActivity`. For the deferred link, call `resolveInitialLink(config: .app, launchOptions: launchOptions)` in `application(_:didFinishLaunchingWithOptions:)` of an app delegate attached with `@UIApplicationDelegateAdaptor`. That completion returns only the deferred link.
- AppDelegate without scenes (only for an app built with an SDK older than iOS 27): call the same `launchOptions` overload in `didFinishLaunchingWithOptions` and return `true`. Call `processLink(url, config:)` in `application(_:continue:restorationHandler:)` and `application(_:open:options:)`. The link that opened the app arrives there, not in the completion.

Migration notes:
- Old integrations are often AppDelegate-only, like the "Before" code. An app built with the iOS 27 SDK must adopt the UIScene lifecycle, or it crashes at launch on iOS 27. Ask the user whether to adopt scenes now or use the AppDelegate variant.
- In a scene app, iOS does not call the AppDelegate `continue` and `open url` callbacks. Move link handling to the SceneDelegate, and do not also call the `launchOptions` overload from the AppDelegate: the first call takes the deferred link, and the scene call then returns an empty result.
- Branch `initSession` params, AppsFlyer `didResolveDeepLink` and `onConversionDataSuccess` all become one `handle(_:)`. `$canonical_url` and `deeplinkValue` map to `link.route` (the path after `APP_HASH`) and `link.params`; `deepLink.isDeferred` maps to `link.type == .deferred`.
- Call the async `processLink(_:config:)` for every runtime link, even if the app's router also handles the URL. It resolves short links and records the Universal Link click.
- A link that opens the app while the deferred match runs replaces the deferred link, and the completion returns an empty result.
- `Detour` and `DetourAnalytics` are `@MainActor`. `shouldUseClipboard` (default `true`) can show the iOS paste alert on first launch; ask the user before setting it to `false`, which lowers the iOS match rate.

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-usage.md, sections "Resolve the initial link", "Handle runtime links", "Handle resolved links"

## Analytics calls

Before (Branch):

```swift
let event = BranchEvent.standardEvent(.purchase)
event.currency = .USD
event.revenue = 29.99
event.customData = ["product_id": "abc123"]
event.logEvent()
BranchEvent.customEvent(withName: "Promo_Banner_Tap").logEvent()
```

Before (AppsFlyer):

```swift
AppsFlyerLib.shared().logEvent(AFEventPurchase, withValues: [AFEventParamRevenue: 29.99, AFEventParamCurrency: "USD"])
AppsFlyerLib.shared().logEvent("promo_banner_tap", withValues: [:])
```

After (Detour):

```swift
DetourAnalytics.logEvent(.purchase, data: ["value": 29.99, "currency": "USD"]) // predefined name
DetourAnalytics.logEvent("promo_banner_tap", data: ["placement": "home_top"])  // custom name
DetourAnalytics.logRetention("day_7_return")                                   // retention stream only
```

- Map predefined events with the table in SKILL.md. AppsFlyer `AFEvent*` constants hold the `af_*` strings in that table (`AFEventInvite` is `af_invite`, so it becomes `.invite`). Branch Swift cases are the camelCase form of the Branch column (`.completeRegistration` is `COMPLETE_REGISTRATION`, so it becomes `.signUp`). `DetourEventName` cases: `.login`, `.search`, `.share`, `.signUp`, `.tutorialBegin`, `.tutorialComplete`, `.reEngage`, `.invite`, `.openedFromPushNotification`, `.addPaymentInfo`, `.addShippingInfo`, `.addToCart`, `.removeFromCart`, `.refund`, `.viewItem`, `.beginCheckout`, `.purchase`, `.adImpression`. There is no case for `opened_via_universal_link`, a reserved name.
- `logEvent` on iOS also takes a `String`, so keep custom events as `logEvent("name", data:)`, not `logRetention`. Rename them to match `^[a-z0-9_]{1,64}$` (`Promo_Banner_Tap` becomes `promo_banner_tap`). Names that start with `af_` or `dt_` and the name `opened_via_universal_link` are reserved. From 1.3.0 the SDK drops an invalid name and logs an error; 1.2.0 sends it unchecked.
- Move revenue, currency and custom data into `data`, with JSON types only. Otherwise the SDK sends the event without `data`.
- Analytics are mounted by `resolveInitialLink`. Events logged before that, for example in `didFinishLaunchingWithOptions` of a scene app, are dropped.
- The SDK sends `app_open` itself. Do not port session or app-open events, and never call `logRetention("app_open")`.

Full version: https://detour.swmansion.com/docs/sdk/ios/sdk-usage.md, section "Analytics"; https://detour.swmansion.com/docs/platform/fundamentals/analytics.md, section "Custom event names"

## Remove leftovers

Ask the user before removing each item.

- [ ] The grep in "Find the old SDK" returns no imports or calls in code.
- [ ] The old package is gone from Package Dependencies or the Podfile, and from `Package.resolved` or `Podfile.lock` after `pod install`.
- [ ] `Info.plist`: `branch_key` and `branch_universal_link_domains` removed.
- [ ] Entitlements: old `applinks:` domains removed, if the user agreed.
- [ ] AppDelegate: `AppsFlyerLibDelegate` and `DeepLinkDelegate` conformances, `start()` in `applicationDidBecomeActive` or a `didBecomeActiveNotification` observer, and old calls in `continue` / `open url` removed. SceneDelegate: `BranchScene` calls removed.
- [ ] Build settings, `.xcconfig` files and CI secrets: Branch key, AppsFlyer dev key and Apple App ID. Do not rename variables without the user's permission.
- [ ] ATT: Detour declares itself non-tracking and needs no ATT prompt. Keep `NSUserTrackingUsageDescription` and the `ATTrackingManager` request only if other code needs them.
- [ ] `NSAdvertisingAttributionReportEndpoint` in `Info.plist`: remove only if it points at the old vendor.
- [ ] App Store Connect privacy answers: add the data Detour collects and remove what only the old SDK collected.
- [ ] Clean build folder, then run the deferred test. Each test needs a new click: uninstall, click, install, open.

Full version: https://detour.swmansion.com/docs/sdk/ios/privacy.md, section "App Store Connect questionnaire"

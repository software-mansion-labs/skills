# Flutter: Branch / AppsFlyer to Detour

Docs (Markdown): https://detour.swmansion.com/docs/sdk/flutter/sdk-installation.md, https://detour.swmansion.com/docs/sdk/flutter/sdk-usage.md, https://detour.swmansion.com/docs/sdk/flutter/testing.md, https://detour.swmansion.com/docs/sdk/flutter/api-reference.md

## Contents

- Find the old SDK
- Links: replace the domain
- Install: add Detour
- Initialization and link handling
- Analytics calls
- Remove leftovers

## Find the old SDK

```bash
grep -nE "flutter_branch_sdk|appsflyer_sdk|branch-config\.json" pubspec.yaml
grep -rnE "package:(flutter_branch_sdk|appsflyer_sdk)/|FlutterBranchSdk|BranchEvent|BranchUniversalObject|AppsflyerSdk|AppsFlyerSdk|AppsFlyerOptions" lib test
grep -nE "io\.branch|branch_key|branch_universal_link_domains|key_live_|key_test_|app\.link|onelink\.me|deeplinking_enabled|DeepLinkingEnabled" \
  android/app/src/main/AndroidManifest.xml ios/Runner/Info.plist ios/Runner/*.entitlements
grep -nE "io\.branch|appsflyer" android/app/build.gradle* android/app/proguard-rules.pro ios/Podfile 2>/dev/null
grep -rnE "BRANCH|AF_DEV_KEY|APPSFLYER" --include="*.json" --include=".env*" --include="*.yaml" --include="*.dart" . | grep -v "/build/"
```

- Branch: package `flutter_branch_sdk` (Branch's supported Flutter SDK). `FlutterBranchSdk.init(...)` (usually in `main()`), the `FlutterBranchSdk.listSession()` stream, `getFirstReferringParams()` / `getLatestReferringParams()`, events through `BranchEvent` with `FlutterBranchSdk.trackContent` / `trackContentWithoutBuo`. Keys in `AndroidManifest.xml` `<meta-data>` (`io.branch.sdk.BranchKey`, `io.branch.sdk.BranchKey.test`, `io.branch.sdk.TestMode`), in `Info.plist` (`branch_key`, `branch_universal_link_domains`), or in `assets/branch-config.json` declared under `flutter: assets:` in `pubspec.yaml`.
- AppsFlyer: package `appsflyer_sdk`. Version 6.x uses `AppsFlyerOptions` + `AppsflyerSdk(options)` + `initSdk(...)`; version 7.x uses `AppsFlyerSdk.instance`, `init(devKey:, appId:)`, and `start()`. The dev key is usually in Dart code or an env file.
- Both vendors tell apps to set `flutter_deeplinking_enabled` (manifest) and `FlutterDeepLinkingEnabled` (`Info.plist`) to `false`. See "Remove leftovers" before you touch them.

## Links: replace the domain

### Before (Branch)

`Runner.entitlements`: `applinks:example.app.link`, `applinks:example-alternate.app.link`. `AndroidManifest.xml`: an `autoVerify` intent filter with the hosts `example.app.link` and `example-alternate.app.link` (`*.test-app.link` for the test key).

### Before (AppsFlyer)

`Runner.entitlements`: `applinks:example.onelink.me`. `AndroidManifest.xml`: an `autoVerify` intent filter with `android:host="example.onelink.me"` and the OneLink template `android:pathPrefix`.

### After (Detour)

Replace the old Associated Domains entry with the one that the Dashboard generates for the app:

```xml
<key>com.apple.developer.associated-domains</key>
<array>
  <string>applinks:YOUR_ORG.godetour.link</string>
</array>
```

Replace the old App Link intent filter with the intent-filter snippet that the Dashboard generates for the app. Do not write it by hand. Shape for recognition only:

```xml
<activity
    android:name=".MainActivity"
    android:exported="true"
    android:launchMode="singleTop">
    <!-- Shape only. Copy the real snippet from the Detour Dashboard: it carries
         pathPrefix="/APP_HASH" and the short-link prefixes for this app. -->
    <intent-filter android:autoVerify="true">
        <action android:name="android.intent.action.VIEW" />
        <category android:name="android.intent.category.DEFAULT" />
        <category android:name="android.intent.category.BROWSABLE" />
        <data android:scheme="https" />
        <data android:host="YOUR_ORG.godetour.link" />
        <data android:pathPrefix="/APP_HASH" />
    </intent-filter>
</activity>
```

- Keep `android:launchMode="singleTop"`: the plugin receives links that arrive while the app runs through `onNewIntent`.
- Remove the old hosts in the same change. Do not keep the old host next to the Detour host: on Android 11 and lower, one host without a valid `assetlinks.json` breaks verification for all hosts. Old `app.link` / `onelink.me` links then no longer open the app as Universal Links or App Links; tell the user before the release.
- A custom-scheme filter or `CFBundleURLTypes` entry that the old SDK used can stay. The plugin processes scheme links with the default `LinkProcessingMode.all`.
- Delegates: no Detour code goes into `AppDelegate`, `SceneDelegate`, or `MainActivity`. A custom `SceneDelegate` must subclass `FlutterSceneDelegate`, and overridden link callbacks must call `super` (in `AppDelegate` too). A project created with Flutter 3.41 needs no Swift changes. Details: installation page, section "Delegate forwarding".

Full version: https://detour.swmansion.com/docs/sdk/flutter/sdk-installation.md, section "Platform integration"

## Install: add Detour

Add Detour now and keep the old SDK until every old call is replaced, so the project keeps building in between. Remove the old package in "Remove leftovers". Then run `flutter pub remove flutter_branch_sdk` or `flutter pub remove appsflyer_sdk`, and `pod install` in `ios/`.

```bash
flutter pub add detour_flutter_plugin   # pubspec.yaml: detour_flutter_plugin: ^1.3.0
```

- Native SDKs come with the plugin; do not add them to the app. Android: `detour-sdk:1.2.0`. iOS with Swift Package Manager (Flutter's default from 3.44): `Detour` 1.3.0 or newer. iOS with CocoaPods: `Detour ~> 1.2.0` (the trunk does not publish 1.3.0 and later); run `cd ios && pod install`. Keep the project's current dependency manager.
- With CocoaPods, after the old package is removed, `pod install` drops the old native pods (`BranchSDK`, or `AppsFlyerFramework` / `AppsFlyerRPC` / `PurchaseConnector`). Check `ios/Podfile.lock` afterwards, and check `android/app/build.gradle(.kts)` and `ios/Podfile` for direct `io.branch` or `appsflyer` entries.
- Requirements: `detour_flutter_plugin` 1.3.0, Flutter 3.41.0 or higher (Dart `^3.11.0`; Xcode 27 needs Flutter 3.44.8 or higher), Android `minSdk` 24, iOS 15.0 (with CocoaPods, `platform :ios, '15.0'` in `ios/Podfile`).
- Credentials: create `detour.json` (add it to `.gitignore`) with `{ "DETOUR_API_KEY": "YOUR_API_KEY", "DETOUR_APP_ID": "YOUR_APP_ID" }` and pass `--dart-define-from-file=detour.json` to every `flutter run` / `flutter build`, in CI too. If the app already reads keys from a config layer (for example `flutter_dotenv`), add the two values there instead. Ask before you rename or delete the old env keys.

Full version: https://detour.swmansion.com/docs/sdk/flutter/sdk-installation.md, section "Install package"

## Initialization and link handling

### Before (Branch)

```dart
import 'dart:async';
import 'package:flutter_branch_sdk/flutter_branch_sdk.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await FlutterBranchSdk.init(enableLogging: false);
  runApp(const MyApp());
}

// In a State:
StreamSubscription<Map>? _branchSub;

void _listenBranch() {
  _branchSub = FlutterBranchSdk.listSession().listen((data) {
    if (data.containsKey('+clicked_branch_link') && data['+clicked_branch_link'] == true) {
      // Read the destination from Branch link data ($-keys or custom keys) and navigate.
    }
  }, onError: (error) {});
}
```

### Before (AppsFlyer 6.x)

```dart
import 'package:appsflyer_sdk/appsflyer_sdk.dart';

final options = AppsFlyerOptions(
  afDevKey: 'YOUR_AF_DEV_KEY',
  appId: '123456789', // iOS App Store ID
  showDebug: false,
);
final appsflyerSdk = AppsflyerSdk(options);

// Deferred deep link, first install
appsflyerSdk.onInstallConversionData((res) {
  final deepLinkValue = res['payload']?['deep_link_value'];
});

// Unified deep linking, app installed or deferred
appsflyerSdk.onDeepLinking((DeepLinkResult res) {
  final deepLinkValue = res.deepLink?.deepLinkValue;
});

await appsflyerSdk.initSdk(
  registerConversionDataCallback: true,
  registerOnDeepLinkingCallback: true,
);
```

### Before (AppsFlyer 7.x)

```dart
final appsflyer = AppsFlyerSdk.instance;
await appsflyer.registerDeepLinkListener(onDeepLinking: (result) {
  if (result.status == DeepLinkStatus.found) {
    final deepLinkValue = result.deepLink?.deepLinkValue;
  }
});
await appsflyer.init(devKey: 'YOUR_AF_DEV_KEY', appId: '123456789');
await appsflyer.registerSessionReadyListener(() async {
  await appsflyer.start();
});
```

### After (Detour)

In the `State` of the root widget (`MyApp` is a `StatefulWidget`):

```dart
import 'package:detour_flutter_plugin/detour_flutter_plugin.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:go_router/go_router.dart';

class _MyAppState extends State<MyApp> {
  final _detour = DetourService();
  final _router = GoRouter(routes: [/* the app's routes */]);

  @override
  void initState() {
    super.initState();
    _detour.addListener(_onDetourChanged);
    _startDetour();
  }

  Future<void> _startDetour() async {
    try {
      await _detour.start(
        const DetourConfig(
          apiKey: String.fromEnvironment('DETOUR_API_KEY'), // Publishable API Key from the Detour Dashboard
          appID: String.fromEnvironment('DETOUR_APP_ID'), // App ID from the Detour Dashboard
        ),
      );
    } on PlatformException catch (e) {
      debugPrint('Detour start failed: ${e.code} ${e.message}');
    }
  }

  void _onDetourChanged() {
    final intent = _detour.pendingIntent;
    if (intent == null) return;
    _router.go(intent.link.route); // for example "/products/42?color=red"
    _detour.consumePendingIntent();
  }

  @override
  void dispose() {
    _detour.removeListener(_onDetourChanged);
    _detour.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => MaterialApp.router(routerConfig: _router);
}
```

- One listener replaces `listSession()`, `onInstallConversionData`, and `onDeepLinking` / `registerDeepLinkListener`. `intent.link.type` tells them apart: `LinkType.deferred` (first launch after install), `verified` (Universal Link or App Link), `scheme`.
- Detour has no `deep_link_value` or Branch `$`-keys. The destination is the link path: `intent.link.route` (path and query, app hash removed), `intent.link.pathname`, and `intent.link.params` (`Map<String, String>`, without the URL fragment). `route` and `pathname` stay percent-encoded; decode with `Uri.decodeComponent` before comparing them with plain strings. Where the old code built a route from `deep_link_value` or a Branch key, navigate to `route` directly, or map `pathname` to the app's routes.
- Remove the old init call from `main()`; `DetourService.start()` replaces it. Navigate through the router instance or a `GlobalKey<NavigatorState>`, not the `context` of the widget that builds `MaterialApp`.
- No equivalent: `getFirstReferringParams()` / `getLatestReferringParams()` (Detour returns a deferred link once, on the first launch), `validateSDKIntegration()`, `registerSessionReadyListener` / `start()` gating (Detour has no consent API).

Full version: https://detour.swmansion.com/docs/sdk/flutter/sdk-usage.md, section "Handle resolved links"

## Analytics calls

Before (Branch):

```dart
final event = BranchEvent.standardEvent(BranchStandardEvent.PURCHASE);
event.revenue = 9.99;
FlutterBranchSdk.trackContentWithoutBuo(branchEvent: event);
```

Before (AppsFlyer 6.x; in 7.x the values go in the named `eventValues:` argument):

```dart
await appsflyerSdk.logEvent('af_purchase', {'af_revenue': 9.99, 'af_currency': 'USD'});
```

After (Detour):

```dart
await _detour.logEvent(DetourEventName.purchase, data: {'value': 9.99, 'currency': 'USD'});
await _detour.logCustomEvent('add_to_wishlist', data: {'sku': 'abc123'}); // no enum value, plugin 1.3.0+
```

Flutter enum names are camelCase. The SKILL.md table maps to these values:

| Branch `BranchStandardEvent` | AppsFlyer | Detour `DetourEventName` |
| --- | --- | --- |
| `PURCHASE` | `af_purchase` | `purchase` |
| `ADD_TO_CART` | `af_add_to_cart` | `addToCart` |
| `VIEW_ITEM` | `af_content_view` | `viewItem` |
| `INITIATE_PURCHASE` | `af_initiated_checkout` | `beginCheckout` |
| `ADD_PAYMENT_INFO` | `af_add_payment_info` | `addPaymentInfo` |
| `LOGIN` | `af_login` | `login` |
| `COMPLETE_REGISTRATION` | `af_complete_registration` | `signUp` |
| `SEARCH` | `af_search` | `search` |
| `SHARE` | `af_share` | `share` |

- `logEvent` takes only a `DetourEventName` value. Events with no enum value (`BranchEvent.customEvent('...')`, custom AppsFlyer names, the custom names in the SKILL.md table) go to `logCustomEvent(name, data:)`, plugin 1.3.0 or later. A custom name matches `^[a-z0-9_]{1,64}$`, does not start with `af_` or `dt_` (rename AppsFlyer names), and is not `opened_via_universal_link`; `logCustomEvent` drops an invalid name and prints `[Detour:ANALYTICS] Event "…" dropped: …`.
- `logRetention('name')` records a name for the retention charts only, without data. It does not replace events.
- Move revenue and currency into `data` (`Map<String, dynamic>`, at most 2,048 bytes as JSON).
- Drop app-open events (`af_app_opened`). Do not call `logRetention('app_open')`: the native SDK sends `app_open` itself after `start()`.
- Call analytics after `start()` completes; on Android an earlier call (`logCustomEvent` too) throws `PlatformException` with code `NOT_CONFIGURED`.

Full version: https://detour.swmansion.com/docs/platform/fundamentals/analytics.md, section "Custom event names"

## Remove leftovers

Remove only what the user confirms.

- [ ] `flutter_branch_sdk` / `appsflyer_sdk` removed from `pubspec.yaml`; `flutter pub get` and `pod install` ran; `ios/Podfile.lock` no longer lists `BranchSDK`, `AppsFlyerFramework`, `AppsFlyerRPC`, or `PurchaseConnector`.
- [ ] No `package:flutter_branch_sdk` or `package:appsflyer_sdk` imports, and no `FlutterBranchSdk`, `BranchEvent`, `BranchUniversalObject`, `AppsflyerSdk`, `AppsFlyerSdk`, or `AppsFlyerOptions` symbols left in `lib/` and `test/`.
- [ ] Branch `<meta-data>` entries (`io.branch.sdk.BranchKey`, `io.branch.sdk.BranchKey.test`, `io.branch.sdk.TestMode`) removed from `AndroidManifest.xml`.
- [ ] `branch_key` and `branch_universal_link_domains` removed from `Info.plist`; `assets/branch-config.json` and its `pubspec.yaml` asset entry removed.
- [ ] `*.app.link`, `*-alternate.app.link`, `*.test-app.link`, and `*.onelink.me` removed from `Runner.entitlements` and from the intent filters.
- [ ] `-keep` rules for `io.branch` or `com.appsflyer` removed from `android/app/proguard-rules.pro`, if present.
- [ ] Old env keys (Branch keys, `AF_DEV_KEY`, AppsFlyer app ID) removed from env files and CI, after the user confirms.
- [ ] `flutter_deeplinking_enabled` / `FlutterDeepLinkingEnabled` set to `false`: leave them. Flutter asks apps that use a deep-link plugin to keep its built-in deep linking off (https://docs.flutter.dev/release/breaking-changes/deep-links-flag-change); with it on, Flutter can also pass the raw link path (with the `/APP_HASH` segment) to the app's router.
- [ ] `NSUserTrackingUsageDescription` and ATT prompt code kept only if something other than the old SDK uses them.
- [ ] Rebuild the app (not a hot reload), then run the deferred, App Link / Universal Link, and scheme tests: https://detour.swmansion.com/docs/sdk/flutter/testing.md, sections "Recommended deferred test flow" and "Runtime link tests".

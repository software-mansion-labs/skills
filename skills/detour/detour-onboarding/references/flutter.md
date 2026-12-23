# Detour Flutter SDK: setup reference

Docs (Markdown): https://detour.swmansion.com/docs/sdk/flutter/sdk-installation.md, https://detour.swmansion.com/docs/sdk/flutter/sdk-usage.md, https://detour.swmansion.com/docs/sdk/flutter/testing.md, https://detour.swmansion.com/docs/sdk/flutter/api-reference.md

## Contents

- Requirements
- Install
- Register the Detour host (App Links, Universal Links, custom scheme)
- Initialize and handle links
- Analytics
- Platform testing notes
- Check the installed SDK

## Requirements

- Flutter 3.41.0 or higher (Dart `^3.11.0`). Building for iOS with Xcode 27 needs Flutter 3.44.8 or higher.
- Android `minSdk` 24 (the value of `flutter.minSdkVersion` in Flutter 3.41).
- iOS 15.0 or higher. With CocoaPods, set `platform :ios, '15.0'` (or higher) in `ios/Podfile`.
- Links are processed on Android and iOS only. On web, macOS, Linux, and Windows the plugin is a no-op, so call it from shared code without platform checks.

Full version: https://detour.swmansion.com/docs/sdk/flutter/sdk-installation.md, section "Requirements"

## Install

```bash
flutter pub add detour_flutter_plugin   # pubspec.yaml: detour_flutter_plugin: ^1.3.0
```

- The plugin pulls in the native SDKs. Do not add them to the app. Keep `google()` and `mavenCentral()` in the Android repositories.
  - Android: `com.swmansion.detour:detour-sdk:1.2.0`.
  - iOS with Swift Package Manager (Flutter's default from 3.44): `Detour` 1.3.0 or newer. Flutter downloads it during the build.
  - iOS with CocoaPods: `Detour ~> 1.2.0`, because the CocoaPods trunk does not publish 1.3.0 and later. Run `cd ios && pod install` after changing iOS dependencies.
  - Which manager the project uses: `flutter config --enable-swift-package-manager` or `--no-enable-swift-package-manager` switches it. Keep the project's current choice unless the user asks.

Credentials: pass the key and the App ID at build time instead of writing them into Dart files. Create `detour.json` in the project root, add it to `.gitignore`, and pass it to every `flutter run` / `flutter build` command, in CI too:

```bash
echo '{ "DETOUR_API_KEY": "YOUR_API_KEY", "DETOUR_APP_ID": "YOUR_APP_ID" }' > detour.json
flutter run --dart-define-from-file=detour.json
```

The code below reads the values with `String.fromEnvironment`. If the project already has a config layer (the plugin's example app uses `flutter_dotenv`), read the two values from it instead. An empty value makes `start()` throw `PlatformException` with code `INVALID_ARGS` on Android.

Full version: https://detour.swmansion.com/docs/sdk/flutter/sdk-installation.md, section "Credentials"

## Register the Detour host

### Android

Do not write the App Link intent filter by hand. Copy the intent-filter snippet that the Dashboard generates for the app into `MainActivity` in `android/app/src/main/AndroidManifest.xml`. Shape for recognition only:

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

- Keep `android:launchMode="singleTop"` (the Flutter template sets it). The plugin receives links that arrive while the app runs through `onNewIntent`, which reaches the running activity only in `singleTop` or `singleTask` mode. No Kotlin code is needed.
- If the snippet is not available yet, leave `<!-- TODO: paste the intent filter from the Detour Dashboard -->` in the activity and tell the user. Do not add hosts that the Dashboard did not generate: on Android 11 and lower, one unverifiable host breaks verification for all hosts.
- Custom scheme (optional, the Dashboard does not generate it): a separate `<intent-filter>` in the same activity with the same action and categories and `<data android:scheme="myapp" />`.

### iOS

In Xcode, open `ios/Runner.xcworkspace`, select the Runner target > Signing & Capabilities > + Capability > Associated Domains, and add the Associated Domains entry that the Dashboard generates for the app. `ios/Runner/Runner.entitlements` then contains:

```xml
<key>com.apple.developer.associated-domains</key>
<array>
  <string>applinks:YOUR_ORG.godetour.link</string>
</array>
```

- A new Flutter project has no `Runner.entitlements`. If you create the file without Xcode, also set `CODE_SIGN_ENTITLEMENTS = Runner/Runner.entitlements;` in the Runner target's Debug, Release, and Profile configurations in `ios/Runner.xcodeproj/project.pbxproj`, as the plugin's example app does.
- Custom scheme (optional): add `myapp` under `CFBundleURLTypes` > `CFBundleURLSchemes` in `ios/Runner/Info.plist` (Xcode: Runner target > Info > URL Types).
- Delegates: the plugin receives link callbacks through Flutter's app delegate and scene delegate chain. A project created with Flutter 3.41 has `class SceneDelegate: FlutterSceneDelegate` and a `UIApplicationSceneManifest` in `Info.plist`; keep them, no Swift code is needed. A custom `SceneDelegate` must subclass `FlutterSceneDelegate` (or forward scene events through `FlutterSceneLifeCycleProvider`). An overridden link callback must call `super` (in `AppDelegate`, return the `super` result of `application(_:open:options:)` and `application(_:continue:restorationHandler:)`):

```swift
override func scene(_ scene: UIScene, continue userActivity: NSUserActivity) {
  super.scene(scene, continue: userActivity)
}
override func scene(_ scene: UIScene, openURLContexts URLContexts: Set<UIOpenURLContext>) {
  super.scene(scene, openURLContexts: URLContexts)
}
```

Rebuild after native changes. Hot reload and hot restart do not apply entitlements, `Info.plist`, or manifest changes.

If the app's router also receives the link (for example go_router shows an unknown `/APP_HASH/...` route), turn off Flutter's built-in deep linking, as Flutter asks for apps that use a deep-link plugin (https://docs.flutter.dev/release/breaking-changes/deep-links-flag-change): `<meta-data android:name="flutter_deeplinking_enabled" android:value="false" />` inside `MainActivity`, and `<key>FlutterDeepLinkingEnabled</key><false/>` in `Info.plist`.

Full version: https://detour.swmansion.com/docs/sdk/flutter/sdk-installation.md, section "Platform integration"

## Initialize and handle links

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

- `DetourService` delivers deferred, Universal Link / App Link, and custom-scheme links to one listener. Create one instance at the app root. `start()` configures the native SDK once; later calls do nothing until `stop()`.
- Navigate through the router instance or a `GlobalKey<NavigatorState>`. The `context` of the widget that builds `MaterialApp` is above the router, so `context.go` or `Navigator.of(context)` there fails.
- Call `consumePendingIntent()` after navigating. Until then `pendingIntent` keeps the same intent and the next listener call routes again.
- `intent.link`: `route` (path and query, app hash removed), `pathname`, `params` (`Map<String, String>`, without the URL fragment), `url`, `type` (`LinkType.deferred`, `verified`, `scheme`). `route` and `pathname` stay percent-encoded (`/hello%20world`): decode with `Uri.decodeComponent` before comparing them with plain strings. `intent.source`: `DetourIntentSource.initial`, `runtime`, `manual`.
- `isInitialLinkProcessed` becomes `true` when the startup resolve ends, with or without a link; use it to hold a splash screen. If `start()` throws, it stays `false`. On Android `start()` throws `NATIVE_ERROR` when the first-launch match request fails (`[401]` wrong key or App ID, `[402]` plan click limit, `[429]` rate limit), and `NO_ACTIVITY` in a background engine: call it from UI code.
- `DetourConfig` defaults: `shouldUseClipboard: true` (iOS only; reads the clipboard during the startup resolve and can show the iOS paste prompt) and `linkProcessingMode: LinkProcessingMode.all`. If the router library already handles Universal Links and App Links, use `LinkProcessingMode.deferredOnly`; `webOnly` drops custom-scheme links.
- A URL from another source (for example a push payload): `await _detour.processLink(url)` resolves it and emits an intent with source `manual`; `emitIntent: false` only returns the `DetourResult`.

Full version: https://detour.swmansion.com/docs/sdk/flutter/sdk-usage.md, section "Service setup"

## Analytics

```dart
await _detour.logEvent(DetourEventName.purchase, data: {'value': 9.99, 'currency': 'USD'});
await _detour.logCustomEvent('level_complete', data: {'level': 3}); // custom name, plugin 1.3.0+
await _detour.logRetention('day_7_return');
```

- `logEvent` takes a `DetourEventName` value (camelCase: `signUp`, `addToCart`, `viewItem`, `beginCheckout`). For an action with no enum value, use `logCustomEvent(name, data:)` (plugin 1.3.0 or later). `data` is an optional `Map<String, dynamic>`, at most 2,048 bytes as JSON.
- A custom name matches `^[a-z0-9_]{1,64}$`, does not start with `af_` or `dt_`, and is not `opened_via_universal_link`. `logCustomEvent` drops an invalid name and prints `[Detour:ANALYTICS] Event "…" dropped: …`. Keep names fixed and put changing values such as IDs in `data`: an app can have up to 500 custom names.
- `logRetention(name)` feeds the retention stream only and takes no data. Use the same name format.
- Do not call `logRetention('app_open')` and do not log `app_open` in any other way. After `start()`, the native SDK sends `app_open` once per session itself.
- Call analytics after `start()` completes; on Android an earlier call (`logCustomEvent` too) throws `PlatformException` with code `NOT_CONFIGURED`.

Full version: https://detour.swmansion.com/docs/platform/fundamentals/analytics.md, section "Custom event names"

## Platform testing notes

Deferred test: each test needs a new click (uninstall, click, install, open). `flutter run` over an installed app keeps its data, and the SDK looks for a deferred link only on the first launch.

```bash
adb uninstall com.example.app            # iOS simulator: xcrun simctl uninstall booted com.example.app
adb shell am start -a android.intent.action.VIEW -d "https://YOUR_ORG.godetour.link/APP_HASH/products/42"
# iOS simulator: xcrun simctl openurl booted "https://YOUR_ORG.godetour.link/APP_HASH/products/42"
# With the app not installed, the link opens in the browser and Detour records the click.
flutter run --dart-define-from-file=detour.json
```

Expect one intent with `LinkType.deferred` and `DetourIntentSource.initial`; a relaunch does not return it again. iOS clipboard matching also needs the link copied before the install, `shouldUseClipboard: true`, and the copy-link option enabled for the iOS app in the Dashboard.

Runtime links with the app installed (expect `LinkType.verified` or `LinkType.scheme`; source `initial` on a cold start, `runtime` while the app runs):

```bash
adb shell am start -a android.intent.action.VIEW -d "https://YOUR_ORG.godetour.link/APP_HASH/products/42" com.example.app
adb shell am start -a android.intent.action.VIEW -d "myapp://products/42" com.example.app
xcrun simctl openurl booted "https://YOUR_ORG.godetour.link/APP_HASH/products/42"
xcrun simctl openurl booted "myapp://products/42"
```

- Android App Link opens the browser: the SHA-256 in the Dashboard does not match the key that signed the installed build. `flutter run` and a `flutter build apk --release` without a release keystore both sign with `~/.android/debug.keystore` (`keytool -list -v -keystore ~/.android/debug.keystore -storepass android`). `apksigner verify --print-certs build/app/outputs/flutter-apk/app-debug.apk` reads a build. Google Play builds use the Play App Signing key.
- Logs: `adb logcat | grep -i detour`; iOS simulator: `xcrun simctl spawn booted log stream --predicate 'subsystem == "com.swmansion.detour"'`. A Universal Link or App Link over the plan's click limit never reaches Dart; the native log shows `[Detour:CLICK_LIMIT_ERROR]`. A `429` during repeated deferred tests: wait between reinstalls.

Full version: https://detour.swmansion.com/docs/sdk/flutter/testing.md, section "Testing Android App Links"

## Check the installed SDK

```bash
flutter pub deps --style=compact | grep detour_flutter_plugin               # plugin version
grep -E "^  - Detour \(" ios/Podfile.lock                                   # iOS native SDK, CocoaPods
grep -rA3 '"ios-detour"' ios/ --include=Package.resolved                     # iOS native SDK, Swift Package Manager
grep -A2 '"name": "detour_flutter_plugin"' .dart_tool/package_config.json   # rootUri = package folder
```

The package folder is usually `~/.pub-cache/hosted/pub.dev/detour_flutter_plugin-<version>/`. Public Dart API: `lib/src/detour_service.dart` (`DetourService`, `DetourIntent`, `DetourIntentSource`), `lib/src/models.dart` (`DetourConfig`, `DetourLink`, `DetourResult`, `LinkType`, `LinkProcessingMode`, `DetourEventName`), and `lib/detour_flutter_plugin.dart` (low-level `DetourFlutterPlugin`; exports the other two). If `DetourService` has no `logCustomEvent`, the installed plugin is older than 1.3.0 and cannot log custom event names: upgrade it.

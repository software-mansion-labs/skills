# Detour React Native SDK: setup reference

Docs (Markdown): https://detour.swmansion.com/docs/sdk/react-native/sdk-installation.md, https://detour.swmansion.com/docs/sdk/react-native/sdk-usage.md, https://detour.swmansion.com/docs/sdk/react-native/testing.md, https://detour.swmansion.com/docs/sdk/react-native/api-reference.md

## Contents
- Requirements
- Install
- Register the Detour host
- Initialize and handle links
- Analytics
- Platform testing notes
- Check the installed SDK

## Requirements

- Package `@swmansion/react-native-detour`; peer dependencies `react` 18+ and `react-native` 0.72+. Works with Expo (managed or prebuild) and bare React Native CLI; a bare project needs Expo Modules.
- A development build for every link test. Expo Go cannot register Associated Domains, intent filters, or a custom scheme.
- On Expo Web, `DetourProvider` is a no-op (`isLinkProcessed: true`, `link: null`), so shared code can keep it.

## Install

```bash
npm install @swmansion/react-native-detour   # or: yarn add / pnpm add / bun add
# Expo:
npx expo install expo-application expo-clipboard expo-constants expo-localization expo-device @react-native-async-storage/async-storage
# Bare React Native CLI:
npm install expo-application expo-clipboard expo-constants expo-localization expo-device @react-native-async-storage/async-storage
npx install-expo-modules@latest && npx expo install --fix && (cd ios && pod install)
```

- Bare only: `install-expo-modules` links the `expo-*` modules, raises the iOS deployment target, and bundles with Expo CLI, so `metro.config.js` must extend `expo/metro-config`: `module.exports = mergeConfig(getDefaultConfig(__dirname), {/* custom settings */})`, with `getDefaultConfig` from `expo/metro-config` and `mergeConfig` from `@react-native/metro-config`.
- Device info provider: install exactly one of `expo-device` or `react-native-device-info` (keep the latter if the project has it; with both, the SDK uses `expo-device`). With neither, the SDK throws `[react-native-detour] No device info library found…`, deferred matching fails, and Universal/App Link clicks are not recorded.
- `@react-native-async-storage/async-storage` can be skipped only when `config.storage` gets a custom adapter (https://detour.swmansion.com/docs/sdk/react-native/custom-storage.md). With neither, `DetourProvider` throws.

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-installation.md, sections "Peer dependencies (Expo)", "Expo Modules setup (React Native CLI)", "Device info provider"

## Register the Detour host

Do not write the App Link intent filter or the `applinks:` host by hand. Copy the snippet that the Dashboard generates for the app: it carries `pathPrefix="/APP_HASH"` and the legacy short-link prefixes. The shapes below are for recognition only.

Expo: paste the generated values into `app.json` or `app.config.(js|ts)`, then run `npx expo prebuild --clean` and `npx expo run:ios` / `run:android` (or make a new EAS development build). A Metro reload or an OTA update does not apply native settings.

```jsonc
{
  "expo": {
    "scheme": "myapp", // optional custom scheme; the Dashboard does not generate it
    "ios": { "associatedDomains": ["applinks:YOUR_ORG.godetour.link"] },
    "android": { "intentFilters": [{
      "action": "VIEW", "autoVerify": true, "category": ["BROWSABLE", "DEFAULT"],
      // copy the real "data" array from the Dashboard snippet
      "data": [{ "scheme": "https", "host": "YOUR_ORG.godetour.link", "pathPrefix": "/APP_HASH" }]
    }] }
  }
}
```

Bare iOS: add the Associated Domains capability with `applinks:YOUR_ORG.godetour.link`; for a custom scheme add `CFBundleURLTypes` > `CFBundleURLSchemes` > `myapp` to `Info.plist`. Forward both callbacks to `RCTLinkingManager` in `AppDelegate`, merged with existing handlers. In `AppDelegate.mm`, forward `continueUserActivity:restorationHandler:` and `openURL:options:` the same way after `#import <React/RCTLinkingManager.h>`.

```swift
import React
func application(_ application: UIApplication, continue userActivity: NSUserActivity,
                 restorationHandler: @escaping ([UIUserActivityRestoring]?) -> Void) -> Bool {
  return RCTLinkingManager.application(application, continue: userActivity, restorationHandler: restorationHandler)
}
func application(_ app: UIApplication, open url: URL,
                 options: [UIApplication.OpenURLOptionsKey: Any] = [:]) -> Bool {
  return RCTLinkingManager.application(app, open: url, options: options)
}
```

Bare Android: paste the Dashboard filter into `MainActivity` in `AndroidManifest.xml` and set `android:launchMode="singleTask"`. A standard `ReactActivity` needs no Detour code. A custom scheme needs its own hand-written `<intent-filter>` (VIEW, DEFAULT, BROWSABLE, `<data android:scheme="myapp" />`).

```xml
<!-- Copy the real filter from the Dashboard (pathPrefix="/APP_HASH" plus short-link prefixes) -->
<intent-filter android:autoVerify="true">
  <action android:name="android.intent.action.VIEW" />
  <category android:name="android.intent.category.DEFAULT" />
  <category android:name="android.intent.category.BROWSABLE" />
  <data android:scheme="https" />
  <data android:host="YOUR_ORG.godetour.link" />
  <data android:pathPrefix="/APP_HASH" />
</intent-filter>
```

Custom domain: assign it to the app before copying the snippet, and list only the hosts the Dashboard generates (on Android 11 and lower, one host without a valid `assetlinks.json` breaks verification for all hosts). Add the same host to `hosts` of the Expo Router handler.

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-installation.md, section "Native link configuration"

## Initialize and handle links

Put the values in `.env` as `EXPO_PUBLIC_DETOUR_API_KEY=YOUR_API_KEY` and `EXPO_PUBLIC_DETOUR_APP_ID=YOUR_APP_ID`. If `process.env.EXPO_PUBLIC_*` is `undefined` at runtime (some bare setups), read them from the project's existing config layer.

### Expo Router (default)

`app/+native-intent.tsx`, next to the root `_layout.tsx` (intercept mode: a URL on a Detour host opens `""`, the home screen, and `DetourProvider` resolves it):

```tsx
import { createDetourNativeIntentHandler } from "@swmansion/react-native-detour/expo-router";
export const redirectSystemPath = createDetourNativeIntentHandler();
```

`app/_layout.tsx`:

```tsx
import { useEffect } from "react";
import { Stack, useRouter } from "expo-router";
import { type Config, DetourProvider, useDetourContext } from "@swmansion/react-native-detour";

const detourConfig: Config = {
  apiKey: process.env.EXPO_PUBLIC_DETOUR_API_KEY!, // Publishable API Key from the Detour Dashboard
  appID: process.env.EXPO_PUBLIC_DETOUR_APP_ID!, // App ID from the Detour Dashboard
};

function RootNavigator() {
  const { isLinkProcessed, link, clearLink } = useDetourContext();
  const router = useRouter();
  useEffect(() => {
    if (!isLinkProcessed || !link) return;
    router.replace({ pathname: link.pathname, params: link.params });
    clearLink();
  }, [clearLink, isLinkProcessed, link, router]);
  if (!isLinkProcessed) return null;
  return <Stack />;
}

export default function RootLayout() {
  return (
    <DetourProvider config={detourConfig}>
      <RootNavigator />
    </DetourProvider>
  );
}
```

- Import `createDetourNativeIntentHandler` from `@swmansion/react-native-detour/expo-router` only; the package root does not export it. It takes options (`hosts`, `fallbackPath`, `config`, `mapToRoute`), not a `Config`.
- Mount exactly one `DetourProvider` (a second one disables analytics). Call `clearLink()` after navigating, or the link redirects again. With typed routes, cast the `router.replace` argument to `Href`.
- `link` has `pathname`, `params` (all strings), `route` (path plus query), `type` (`'deferred' | 'verified' | 'scheme'`), and `url`. The app hash segment is already removed.
- `shouldUseClipboard` (default `true`, iOS only) sends the clipboard text for deferred matching. Declare it in the App Store privacy answers, or set it to `false`.
- Resolve mode routes Universal/App Links and short links before the first render: pass `config: { apiKey, appID }` to `createDetourNativeIntentHandler` and set `linkProcessingMode: "deferred-only"` in `detourConfig`. Deferred links still arrive through `useDetourContext()`; target screens read query params with `useLocalSearchParams()`.
- Pairing: no `config` (intercept) needs `'all'` (default) or `'web-only'`; `config` (resolve) needs `'deferred-only'`. Intercept with `'deferred-only'` leaves Universal/App Links unresolved. Without `+native-intent`, keep `'all'` and add a catch-all route (usage page, "Alternative: catch-all route").
- Custom domain: `hosts: ["links.example.com", /\.godetour\.link$/i]`. `hosts` replaces the default `[/\.godetour\.link$/i]`, so keep that entry.

### React Navigation

```tsx
import { type LinkingOptions, NavigationContainer } from "@react-navigation/native";
import { DETOUR_LINKING_PREFIX, Detour, DetourProvider } from "@swmansion/react-native-detour";

const linking: LinkingOptions<RootStackParamList> = {
  prefixes: [DETOUR_LINKING_PREFIX],
  getInitialURL: () => Detour.getInitialURL(),
  subscribe(listener) {
    const subscription = Detour.addEventListener("url", ({ url }) => listener(url));
    return () => subscription.remove();
  },
  config: { screens: { Home: "", Details: "details" } }, // the app's existing mapping
};
// <DetourProvider config={detourConfig}><NavigationContainer linking={linking}>…</NavigationContainer></DetourProvider>
```

- `DetourProvider` (same `detourConfig` as above) must wrap `NavigationContainer`. Do not map pathnames to screens by hand; React Navigation parses the route.
- The adapter emits `detour://<route>` plus `fromDeepLink=true` and `linkType` (`deferred` | `verified` | `scheme`) query params, which arrive as route params.
- Sign-in or onboarding gates: render screens conditionally and set `UNSTABLE_routeNamesChangeBehavior="lastUnhandled"` on the navigator (React Navigation 7; version 8 names it `routeNamesChangeBehavior`).
- Other navigation: read `useDetourContext()` as in the Expo Router layout and navigate with the app's own API.

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-usage.md, sections "Expo Router integration", "React Navigation integration"

## Analytics

```ts
import { DetourAnalytics, DetourEventNames } from "@swmansion/react-native-detour";

DetourAnalytics.logEvent(DetourEventNames.Purchase, { value: 9.99, currency: "USD" });
DetourAnalytics.logEvent("level_complete", { level: 3 }); // custom name, SDK 2.5.0+
DetourAnalytics.logRetention("day_7_return"); // retention stream only, name only
```

- `logEvent(name, data?)` takes a `DetourEventNames` value (enum member or string) or a custom name. Custom names require SDK 2.5.0 or later.
- A custom name matches `^[a-z0-9_]{1,64}$`, does not start with `af_` or `dt_`, and is not `opened_via_universal_link`. The SDK drops an invalid name and logs `🔗[Detour:ANALYTICS_ERROR]`.
- Server limits: 500 custom names per app (enum values do not count) and `data` up to 2,048 bytes as JSON. Refused events are not retried.
- `logRetention(name)` feeds the retention stream only and takes no data. Do not use it for custom events. Calls need a mounted `DetourProvider`; without one they are dropped with `🔗[Detour:ANALYTICS_WARNING]`.
- Do not call `logRetention("app_open")` or log `app_open`: the provider sends it once per cold start. `shouldTrackAutomaticEvents: false` turns it off for consent flows; manual calls still send.

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-usage.md, section "Analytics"

## Platform testing notes

- Each deferred test needs a new click: uninstall, click, install, open. Reopening after a used click logs `🔗[Detour:WARNING] No matching deferred link found`. Before store release this test also runs on a simulator or emulator.
- Test URLs start with the app hash: `https://YOUR_ORG.godetour.link/APP_HASH/details?id=1` gives `link.pathname === "/details"`.

```bash
xcrun simctl openurl booted "https://YOUR_ORG.godetour.link/APP_HASH/details?id=1"
adb shell am start -a android.intent.action.VIEW -d "https://YOUR_ORG.godetour.link/APP_HASH/details?id=1" com.example.app
adb shell pm verify-app-links --re-verify com.example.app && adb shell pm get-app-links com.example.app  # Android 12+, expect: verified
curl -s https://YOUR_ORG.godetour.link/.well-known/assetlinks.json
```

- On a device, tap the link in Messages or Notes; a URL typed into the address bar does not open the app. iOS in development: if Universal Links open the browser, use `applinks:YOUR_ORG.godetour.link?mode=developer` and turn on Developer Mode on the device. Remove the suffix before release.
- Android App Links need the Dashboard SHA-256 of the key that signed the installed build: Play (any track) uses the Play App Signing key, `eas build` the EAS keystore (`eas credentials -p android`), `run:android` / `run-android` the `android/app/debug.keystore` (`./gradlew signingReport`). Check an APK with `apksigner verify --print-certs app-debug.apk`.
- Logs go to the JS console (Metro, React Native DevTools); filter on `Detour`. `NETWORK_ERROR`: check the API key. `CLICK_LIMIT_ERROR`: plan limit reached, link not delivered. `RUNTIME_ERROR`: `useDetourContext()` outside the provider. Same screen opened twice: missing `clearLink()`, two providers, or resolve mode without `'deferred-only'`.
- Bare build after `install-expo-modules`: iOS startup crash `TypeError: Cannot read property '…' of undefined` means Expo Modules are not linked (rerun `npx install-expo-modules@latest`, reinstall pods); Android release `Serializer did not return expected format` means `metro.config.js` does not extend `expo/metro-config`; `NODE_ENV … required` needs `NODE_ENV=production`.

Full version: https://detour.swmansion.com/docs/sdk/react-native/testing.md, sections "Testing Android App Links", "Common issues", "Bare React Native CLI build issues", "Debugging"

## Check the installed SDK

```bash
npm ls @swmansion/react-native-detour; npm view @swmansion/react-native-detour version   # installed, latest
P=$(dirname "$(node -p "require.resolve('@swmansion/react-native-detour/package.json')")")
cat "$P/src/index.ts" "$P/src/expo-router/index.ts"   # root and /expo-router exports
cat "$P/src/links/types/index.ts" "$P/src/analytics/types/index.ts"   # Config, DetourLink, DetourEventNames
```

Root exports: `DetourProvider`, `useDetourContext`, `Detour`, `DETOUR_LINKING_PREFIX`, `DetourAnalytics`, `DetourEventNames`, `getDetourDeviceId` (2.6.0+), and the types `Config`, `DetourLink`, `DetourContextType`, `DetourStorage`, `DetourEventName`, `LinkType`, `DetourUrlEvent`, `DetourUrlSubscription`. The `/expo-router` subpath exports `createDetourNativeIntentHandler` and its `DetourNativeIntent*` types. If a symbol used here is missing from the installed package, follow the installed package or upgrade it.

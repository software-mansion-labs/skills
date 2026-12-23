# React Native: Branch / AppsFlyer to Detour

Docs (Markdown): https://detour.swmansion.com/docs/sdk/react-native/sdk-installation.md, https://detour.swmansion.com/docs/sdk/react-native/sdk-usage.md, https://detour.swmansion.com/docs/sdk/react-native/testing.md, https://detour.swmansion.com/docs/sdk/react-native/api-reference.md

## Contents
- Find the old SDK
- Links: replace the domain
- Install: add Detour
- Initialization and link handling
- Analytics calls
- Remove leftovers

## Find the old SDK

Run from the project root and keep the output as the removal list:

```bash
grep -n -E 'react-native-branch|react-native-appsflyer' package.json
grep -n -i -E 'branch|appsflyer' app.json app.config.* eas.json .env* 2>/dev/null   # Expo plugins, keys, env
grep -rn -E "react-native-(branch|appsflyer)|branch\.|BranchEvent|BranchUniversalObject|appsFlyer\.|AppsFlyer\." \
  --exclude-dir=node_modules --include='*.ts' --include='*.tsx' --include='*.js' --include='*.jsx' .
grep -rn -i -E 'RNBranch|io\.branch|branch_|appsflyer|app\.link|onelink\.me' ios android \
  --include='*.plist' --include='*.entitlements' --include='*.swift' --include='*.m' --include='*.mm' \
  --include='*.xml' --include='*.kt' --include='*.java' --include='*.gradle' --include='*.pro' 2>/dev/null
```

What the matches usually are:
- Branch JS: `branch.subscribe`, `getLatestReferringParams`, `getFirstReferringParams`, `setIdentity`, `logout`, `createBranchUniversalObject`, `generateShortUrl`, `new BranchEvent(...)`.
- AppsFlyer JS (6.x API): `appsFlyer.initSdk`, `onDeepLink`, `onInstallConversionData`, `logEvent`, `setCustomerUserId`. The 7.x package uses `init`, `start`, `registerDeepLinkListener`, `registerConversionListener` instead.
- Branch native: `RNBranch.initSession` / `RNBranch.application(_:open:options:)` / `RNBranch.continue` in `AppDelegate`; `RNBranchModule.getAutoInstance(this)` in `MainApplication`; `RNBranchModule.initSession` / `onNewIntent` / `reInitSession` in `MainActivity`; Branch keys in `Info.plist` and `AndroidManifest.xml`.
- Expo: the `@config-plugins/react-native-branch` or `react-native-appsflyer` entry in `plugins`.
- Hosts: `*.app.link` (Branch), `*.onelink.me` (AppsFlyer) in entitlements, `associatedDomains`, and intent filters.

## Links: replace the domain

Before (Branch): `applinks:yourapp.app.link` (and any other `*.app.link` host); Android filters with `android:host="yourapp.app.link"`.

Before (AppsFlyer): `applinks:yourapp.onelink.me`; Android filters with `android:host="yourapp.onelink.me"`.

After (Detour): remove the old hosts and copy the snippet that the Dashboard generates for the app. Do not write the App Link filter by hand: the generated one carries `pathPrefix="/APP_HASH"` and the legacy short-link prefixes. List only hosts the Dashboard generates (on Android 11 and lower, one host without a valid `assetlinks.json` breaks verification for all hosts). Shapes for recognition only:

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

Bare iOS: replace the `RNBranch` (or AppsFlyer) link callbacks in `AppDelegate` with `RCTLinkingManager` forwarding for both callbacks. In `AppDelegate.mm`, forward `continueUserActivity:restorationHandler:` and `openURL:options:` the same way after `#import <React/RCTLinkingManager.h>`.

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

Bare Android: keep `android:launchMode="singleTask"` on `MainActivity`. A standard `ReactActivity` needs no Detour code.

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-installation.md, section "Native link configuration"

## Install: add Detour

Add Detour now and keep the old SDK until every old call is replaced, so the project keeps building in between. Remove the old package in "Remove leftovers". Then run `npm uninstall react-native-branch @config-plugins/react-native-branch` (Branch, skip the plugin if absent) or `npm uninstall react-native-appsflyer`.

```bash
npm install @swmansion/react-native-detour   # or: yarn add / pnpm add / bun add
# Expo:
npx expo install expo-application expo-clipboard expo-constants expo-localization expo-device @react-native-async-storage/async-storage
# Bare React Native CLI:
npm install expo-application expo-clipboard expo-constants expo-localization expo-device @react-native-async-storage/async-storage
npx install-expo-modules@latest && npx expo install --fix && (cd ios && pod install)
```

- Expo: after adding Detour, run `npx expo prebuild --clean` and `npx expo run:ios` / `run:android`. Remove the Branch/AppsFlyer entry from `plugins` together with the old package.
- Bare only: `install-expo-modules` makes the build bundle with Expo CLI, so `metro.config.js` must be `module.exports = mergeConfig(getDefaultConfig(__dirname), {/* custom settings */})`, with `getDefaultConfig` from `expo/metro-config` and `mergeConfig` from `@react-native/metro-config`.
- Device info provider: install exactly one of `expo-device` or `react-native-device-info` (keep the latter if the project has it). With neither, the SDK throws `[react-native-detour] No device info library found…` and deferred matching fails.
- `@react-native-async-storage/async-storage` can be skipped only when `config.storage` gets a custom adapter.

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-installation.md, sections "Peer dependencies (Expo)", "Expo Modules setup (React Native CLI)", "Device info provider"

## Initialization and link handling

Before (Branch):

```tsx
import branch from "react-native-branch";

useEffect(() => {
  const unsubscribe = branch.subscribe({
    onOpenComplete: ({ error, params }) => {
      if (error || !params?.["+clicked_branch_link"]) return;
      const canonicalUrl = params["$canonical_url"]; // or custom keys set on the link
      // navigate…
    },
  });
  return unsubscribe;
}, []);
```

Before (AppsFlyer, 6.x API):

```tsx
import appsFlyer from "react-native-appsflyer";

appsFlyer.onDeepLink((res) => {
  if (res?.deepLinkStatus !== "NOT_FOUND") {
    const value = res?.data.deep_link_value; // navigate…
  }
});
appsFlyer.onInstallConversionData((res) => { /* res.data.af_status, res.data.is_first_launch */ });
appsFlyer.initSdk({ devKey: "AF_DEV_KEY", appId: "APPLE_APP_ID", isDebug: false, onDeepLinkListener: true });
```

Map the old data to Detour:
- The destination is the link path. Create Detour links whose path (after `/APP_HASH`) matches an app route; a hand-written key-to-route mapping (`$canonical_url`, custom Branch keys, `deep_link_value`) can then go. Other values go in the query string and arrive as `link.params` (all strings).
- First-install handling (`+is_first_session`, `onInstallConversionData`) maps to `link.type === "deferred"`, delivered through the same `useDetourContext()` / adapter path.

After (Detour): put the values in `.env` as `EXPO_PUBLIC_DETOUR_API_KEY=YOUR_API_KEY` and `EXPO_PUBLIC_DETOUR_APP_ID=YOUR_APP_ID`, and remove the old SDK keys.

Expo Router: `app/+native-intent.tsx`, next to the root `_layout.tsx` (intercept mode: a URL on a Detour host opens `""`, the home screen, and `DetourProvider` resolves it):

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

- Import `createDetourNativeIntentHandler` from `@swmansion/react-native-detour/expo-router` only; it takes options (`hosts`, `fallbackPath`, `config`, `mapToRoute`), not a `Config`.
- Resolve mode (routes before the first render): pass `config: { apiKey, appID }` to the handler and set `linkProcessingMode: "deferred-only"` in `detourConfig`. Intercept mode (no `config`) needs `'all'` (default) or `'web-only'`.
- Mount exactly one `DetourProvider`; call `clearLink()` after navigating.

React Navigation:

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

- `DetourProvider` (same `detourConfig` as above) must wrap `NavigationContainer`. Replace the old `getInitialURL` / `subscribe` that read Branch or AppsFlyer; do not map pathnames to screens by hand.
- Resolved URLs carry `fromDeepLink=true` and `linkType` (`deferred` | `verified` | `scheme`) as route params.
- Sign-in gates: `UNSTABLE_routeNamesChangeBehavior="lastUnhandled"` on the navigator (React Navigation 7; version 8 names it `routeNamesChangeBehavior`).

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-usage.md, sections "Expo Router integration", "React Navigation integration"

## Analytics calls

Before (Branch):

```tsx
import { BranchEvent } from "react-native-branch";

new BranchEvent(BranchEvent.Purchase, [buo], { revenue: 9.99, currency: "USD" }).logEvent();
new BranchEvent("level_complete", undefined, { customData: { level: "3" } }).logEvent();
```

Before (AppsFlyer, 6.x API):

```tsx
appsFlyer.logEvent("af_purchase", { af_revenue: "9.99", af_currency: "USD" });
appsFlyer.logEvent("level_complete", { level: 3 });
```

After (Detour):

```ts
import { DetourAnalytics, DetourEventNames } from "@swmansion/react-native-detour";

DetourAnalytics.logEvent(DetourEventNames.Purchase, { value: 9.99, currency: "USD" });
DetourAnalytics.logEvent("level_complete", { level: 3 }); // custom name, SDK 2.5.0+
DetourAnalytics.logRetention("day_7_return"); // retention stream only, name only
```

- Standard events: use the `DetourEventNames` value from the mapping table in SKILL.md.
- Custom events: pass the custom name to `logEvent` and keep the data (up to 2,048 bytes as JSON). Do not route them to `logRetention`, which takes a name only and feeds the retention stream. Custom names require SDK 2.5.0 or later.
- Rename old custom names to match `^[a-z0-9_]{1,64}$`: lowercase, no spaces, no `af_` or `dt_` prefix (an AppsFlyer-style `af_` name is reserved), and not `opened_via_universal_link`. The SDK drops an invalid name and logs `🔗[Detour:ANALYTICS_ERROR]`. An app can have 500 custom names.
- Delete calls that only log app opens or sessions. Do not call `logRetention("app_open")` or log `app_open`: `DetourProvider` sends it once per cold start.
- The Detour SDK exports no user-ID setter. Remove `branch.setIdentity` / `logout` and `setCustomerUserId` with the old SDK.

Full version: https://detour.swmansion.com/docs/sdk/react-native/sdk-usage.md, section "Analytics"

## Remove leftovers

- [ ] `package.json` and the lockfile: no `react-native-branch`, `react-native-appsflyer`, `@config-plugins/react-native-branch`.
- [ ] `app.json` / `app.config.*`: no Branch or AppsFlyer plugin entry or key; no `*.app.link` / `*.onelink.me` in `associatedDomains` or `intentFilters`.
- [ ] iOS: no `RNBranch` or AppsFlyer calls in `AppDelegate`, and the `RCTLinkingManager` forwarding is in place; no Branch keys or old domains in `Info.plist` and `*.entitlements`; `pod install` run.
- [ ] Android: no `RNBranchModule` calls in `MainApplication` / `MainActivity` (delete a Branch-only `onStart` / `onNewIntent` override: `ReactActivity` already forwards intents to `Linking`); no Branch meta-data or old-host filters in `AndroidManifest.xml`; no Branch/AppsFlyer rules in `proguard-rules.pro`.
- [ ] No Branch or AppsFlyer keys in `.env*`, `eas.json`, or CI configuration.
- [ ] No JS calls to `branch.*`, `BranchEvent`, `appsFlyer.*`, including the old `linking.getInitialURL` / `subscribe`.
- [ ] The grep from "Find the old SDK" returns nothing outside `node_modules`.
- [ ] A new native build (`npx expo prebuild --clean` or a bare rebuild) opens a Detour link; each deferred test uses a new click.

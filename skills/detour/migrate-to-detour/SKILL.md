---
name: migrate-to-detour
description: "Migrates a React Native, iOS, Android, or Flutter app from Branch or AppsFlyer deep linking to Detour: Detour Dashboard setup, replacing the link domain for Universal Links and App Links, swapping the SDK initialization and link callbacks, mapping analytics events, and removing the old SDK. Use when the user wants to replace Branch or AppsFlyer with Detour, switch their deep linking or attribution SDK to Detour, mentions app.link, onelink.me, or OneLink links that should become Detour links, or asks how Branch or AppsFlyer concepts and events map to Detour. For an app with no deep linking yet, use detour-onboarding instead."
---

# Migrate to Detour

Detour is Software Mansion's deferred deep linking platform. It handles deferred
links (the link survives the store install), Universal Links and App Links, and
custom scheme links, and returns all of them through one callback. This skill
replaces a Branch or AppsFlyer setup with Detour.

## Where facts come from

Use these sources in this order, and tell the user when two of them disagree:

1. **The Detour SDK installed in the user's project** for API names, signatures,
   enum values, and config fields. Check every symbol you write against it once
   it is installed. Before that, use the reference file and the docs. The public
   API is in:
   - React Native: `node_modules/@swmansion/react-native-detour/src/`
     (`index.ts`, `expo-router/index.ts`, `links/types/index.ts`,
     `analytics/types/index.ts`).
   - iOS: `Sources/Detour/` of the `ios-detour` package (SPM checkouts under
     DerivedData `SourcePackages/checkouts/`, or `Pods/Detour/`).
   - Android: the `detour-sdk` AAR in
     `~/.gradle/caches/modules-2/files-2.1/com.swmansion.detour/`. Read its
     `-sources.jar`, or list signatures with `javap`.
   - Flutter: `lib/src/` of `detour_flutter_plugin` (its folder is in
     `.dart_tool/package_config.json`).
2. **The Detour docs page for the step**, as Markdown at the `.md` URLs in this
   file and in the reference files. If you can fetch web pages, read the page
   before you write Detour code for that step. If a `.md` page ends early or
   lacks the section you need, read the HTML page instead: the same URL without
   `.md`, ending in `/`.
3. **This skill and its reference files.** They work without network access. If
   you cannot fetch pages, use them and give the user the docs URL to check.

The Branch and AppsFlyer code in the reference files shows what to look for.
The user's project is the source of truth for what is actually there.

## Standing rules

- After each phase, ask: "Did everything work? Any errors before we move on?"
  Wait for the answer. If the user asks about one phase only, go straight to it.
- In code, use placeholders (`YOUR_API_KEY`, `YOUR_APP_ID`, `YOUR_ORG`) and read
  the real values from build config or environment variables. Do not ask the user
  to paste keys into the chat. The file that holds the values must not be
  committed: check `.gitignore` and add the file if needed.
- Environment variables named after the old provider (`BRANCH_KEY`,
  `AF_DEV_KEY`, `APPSFLYER_APP_ID`): ask before you rename them.
- Remove nothing without the user's confirmation. Removing the old SDK is the
  last step.
- Copy the Associated Domains entry and the Android intent filter from the snippets
  the Dashboard generates for the app. Never write the intent filter by hand: it
  carries the app's `pathPrefix` and the short-link prefixes.
- When a Branch or AppsFlyer feature has no Detour equivalent, say so. Do not
  build an approximation.

## Starting the migration

Infer first, ask only what is still unclear, in one message:

1. **From what**: Branch (`react-native-branch`, `io.branch.sdk.android`,
   `BranchSDK`, `flutter_branch_sdk`, `*.app.link`) or AppsFlyer
   (`react-native-appsflyer`, `com.appsflyer:af-android-sdk`, `AppsFlyerLib`,
   `appsflyer_sdk`, `*.onelink.me`).
2. **Which platforms**: Android, iOS, React Native, Flutter (several possible).

If the evidence is clear, state what you found and continue. Do Phase 1 once.
Then do Phases 2–4 for each platform, in this order: Android, iOS, React Native,
Flutter.

## Phase 1: Detour Dashboard

Docs: https://detour.swmansion.com/docs/platform/fundamentals/getting-started.md

1. The user signs up at https://godetour.dev/auth/signup and confirms the email.
2. Create an organization. Its subdomain replaces the Branch `app.link` or
   AppsFlyer `onelink.me` domain: `https://YOUR_ORG.godetour.link`.
3. Create the app (**App Name**). The **App configuration** tab, card
   **SDK credentials**, shows the **App ID** and the **Publishable API Key**. The
   SDK needs both.
4. **Link settings** tab: set **Redirect URL for web fallback**. It replaces
   Branch `$desktop_url` and the OneLink desktop or fallback URL.
5. **App configuration** tab: fill in the iOS card (**Bundle ID**, **Team ID**,
   **App Store ID**, all required) and the Android card (**Package name**,
   **SHA-256 certificate fingerprint**) and save. Detour then hosts
   `apple-app-site-association` and `assetlinks.json` and generates the snippets
   for Phase 2.

If the user already created the app, only check that **Redirect URL for web
fallback** is set, that the iOS and Android cards are filled in and saved, and
that the user knows where the **App ID** and the **Publishable API Key** are.

The old provider's dashboard already holds the bundle ID, Team ID, package name,
and fingerprints. Suggest copying them from there. Where the values come from in
the project:

- Bundle ID: Xcode → target → **General** → **Bundle Identifier**; Expo
  `expo.ios.bundleIdentifier`; Flutter `PRODUCT_BUNDLE_IDENTIFIER` in
  `ios/Runner.xcodeproj/project.pbxproj`.
- Package name: `applicationId` in `android/app/build.gradle(.kts)`, or Expo
  `expo.android.package`.
- SHA-256: one fingerprint per key that signs a build the user installs. Local
  debug builds: `keytool -list -v -keystore <keystore> -storepass android | grep SHA256`.
  EAS: `eas credentials -p android`. Installs from Google Play: Play Console →
  **Protected with Play** → **Manage Play app signing** →
  **App signing key certificate** (not the upload key). Details:
  https://detour.swmansion.com/docs/platform/fundamentals/universal-app-links.md,
  section "Finding your Android SHA-256 fingerprint".

If you can operate a browser on the user's computer and the user wants you to do
these steps: the user signs up, signs in, and solves any CAPTCHA; you never type
a password. Ask before you create an organization or an app, save a form, or
click **Generate new key** (it revokes the previous key). You can read the
**App ID** and **Publishable API Key** from the page, and write them only to an
uncommitted file the user agrees to. Do not touch the **Secret API Key**.
Without a browser tool, give the user one step at a time with the exact labels.

## Phase 2: Universal Links and App Links

Detour hosts the verification files, so nothing changes on the user's servers.
In the app, replace the old domain (`yourapp.app.link`, `yourapp.onelink.me`, or a
custom domain set up with the old provider) with the Detour host.

Register only the host the Detour app is assigned to: the subdomain or the custom
domain attached in Detour, not both. On Android 11 and lower, one host in the
manifest without a valid `assetlinks.json` fails verification for all hosts. This
also applies to the old provider's host: keep it only while the old provider
still serves its verification files, for example while old links are in
circulation. When you remove it, tell the user that links on the old domain stop
opening the app.

Platform steps: the "Links" section of the reference file.

## Phase 3: SDK swap

Read the reference file for the platform:

- Android: `references/android.md`
- iOS: `references/ios.md`
- React Native: `references/react-native.md`. Check whether the app uses Expo
  Router or React Navigation (`package.json`, an `app/` routes folder, imports)
  before you write link handling.
- Flutter: `references/flutter.md`

Explain the differences to the user:

- **One callback.** Branch splits deferred data (`getFirstReferringParams`) from
  opens (`subscribe` / `initSession`). AppsFlyer splits
  `onInstallConversionData` from `onDeepLink` / `onAppOpenAttribution`. Detour
  returns every link through one callback, and the link's `type` says where it
  came from: deferred, verified (Universal Link or App Link), or custom scheme.
- **A ready route.** Branch returns `$`-prefixed params such as `$canonical_url`,
  AppsFlyer returns `deep_link_value` and `af_sub1`–`af_sub5`. Detour returns the
  route (path plus query) ready for navigation, the path alone, the parsed query
  params, and the original URL. Put the in-app destination in the link path,
  for example `https://YOUR_ORG.godetour.link/APP_HASH/products/123`.
- **Link processing modes.** All sources (default), web links and deferred only,
  or deferred only. Deferred only lets another library keep handling direct links
  during a gradual migration.

## Phase 4: Analytics

Docs: https://detour.swmansion.com/docs/platform/fundamentals/analytics.md

Every Detour SDK sends `app_open` by itself, and Detour counts clicks and
installs without app code. Drop calls that log app opens (AppsFlyer
`af_app_opened`), and do not log `app_open` yourself.

Map each event the app logs. The table uses the React Native and Android
spelling (`DetourEventNames.Purchase`). iOS and Flutter use camelCase cases of
`DetourEventName` (`.purchase`, `DetourEventName.signUp`).

| Detour (`DetourEventNames`) | Branch | AppsFlyer |
| --- | --- | --- |
| `Login` | `LOGIN` | `af_login` |
| `SignUp` | `COMPLETE_REGISTRATION` | `af_complete_registration` |
| `Search` | `SEARCH` | `af_search` |
| `Share` | `SHARE` | `af_share` |
| `Invite` | `INVITE` | `af_invite` |
| `TutorialBegin` | — | — |
| `TutorialComplete` | `COMPLETE_TUTORIAL` | `af_tutorial_completion` |
| `ReEngage` | — | `af_re_engage` |
| `OpenedFromPushNotification` | — | `af_opened_from_push_notification` |
| `ViewItem` | `VIEW_ITEM` | `af_content_view` |
| `AddToCart` | `ADD_TO_CART` | `af_add_to_cart` |
| `RemoveFromCart` | — | — |
| `BeginCheckout` | `INITIATE_PURCHASE` | `af_initiated_checkout` |
| `AddPaymentInfo` | `ADD_PAYMENT_INFO` | `af_add_payment_info` |
| `AddShippingInfo` | — | — |
| `Purchase` | `PURCHASE` | `af_purchase` |
| `Refund` | — | — |
| `AdImpression` | `VIEW_AD` | `af_ad_view` |

Events with no predefined Detour name get a custom name, for example:

| Branch | AppsFlyer | Custom name |
| --- | --- | --- |
| `ADD_TO_WISHLIST` | `af_add_to_wishlist` | `add_to_wishlist` |
| `VIEW_ITEMS` | `af_list_view` | `view_item_list` |
| `VIEW_CART` | — | `view_cart` |
| `CLICK_AD` | `af_ad_click` | `ad_click` |
| `RATE` | `af_rate` | `rate` |
| `SPEND_CREDITS` | `af_spent_credits` | `spend_credits` |
| `SUBSCRIBE` | `af_subscribe` | `subscribe` |
| `START_TRIAL` | `af_start_trial` | `start_trial` |
| `ACHIEVE_LEVEL` | `af_level_achieved` | `level_achieved` |
| `UNLOCK_ACHIEVEMENT` | `af_achievement_unlocked` | `achievement_unlocked` |
| Custom event | Custom event | The same name, if it fits the rules below |

Custom name rules: the name matches `^[a-z0-9_]{1,64}$`, does not start with
`af_` or `dt_` (so AppsFlyer names must be renamed), and is not
`opened_via_universal_link`. An app can have up to 500 custom names.

Where a custom name goes depends on the platform:

- **React Native 2.5.0+, Android 1.2.0+, iOS:** `DetourAnalytics.logEvent("name", data)`.
  iOS checks the name from 1.3.0; 1.2.0 sends it unchecked.
- **Flutter 1.3.0+:** `logCustomEvent("name", data: …)`. `logEvent` takes only
  the enum.
- An older Android or Flutter SDK accepts only the enum. Upgrade it rather than
  map the event to an enum value that only looks close, or tell the user the
  event has no equivalent there. `logRetention("name")` is not a substitute: it
  records the name for the retention charts only, without event data.

Not every plan shows the **Events** view. If logged events do not appear, check
the plan on https://detour.swmansion.com/docs/platform/fundamentals/billing.md.

After mapping, check every call site for type errors: a raw string passed to
Flutter `logEvent` (it takes only the enum), and AppsFlyer revenue or currency
parameters that now go in the event data. The exact calls are in the reference file.

### Features with no Detour equivalent

Tell the user; they can remove this code:

| Feature | Branch | AppsFlyer | Detour |
| --- | --- | --- | --- |
| Link creation in the SDK | `generateShortUrl`, `BranchUniversalObject` | `generateInviteLink` | Create links in the Dashboard, or on a server with the Platform API (secret key). See https://detour.swmansion.com/docs/platform/advanced/api-management.md, section "Create a short link". |
| QR codes in the SDK | `BranchQRCode` | — | The Dashboard shows a QR code for the app link and each short link. No SDK API. |
| Share sheet | `showShareSheet` | — | None |
| User identity | `setIdentity` / `logout` | `setCustomerUserId` | None |
| Purchase validation, ad revenue | — | `validateAndLogInAppPurchase`, `logAdRevenue` | None |
| ATT, SKAdNetwork, consent | `setConsumerProtectionAttributionLevel` | `waitForATTUserAuthorization`, `disableSKAD`, `enableTCFDataCollection`, `setConsentData` | No consent API. The React Native SDK can turn off its automatic event (`shouldTrackAutomaticEvents`). |

## After all platforms

1. **Build.** Ask the user for a clean build and fix any errors or warnings they
   share.
2. **Test.** Propose tests for what was set up
   (https://detour.swmansion.com/docs/platform/fundamentals/testing.md):
   - Deferred link: uninstall the app, open a Detour link in a mobile browser on
     the device, install a build, open it within the matching window (15 minutes
     by default), and check that the callback returns a deferred link. Each test
     needs a new click and a fresh install. A store install needs a real device.
     Before the app is published, a simulator or an emulator with a development
     build works.
   - Universal Link or App Link: with the app installed, tap the link in another
     app such as Notes or Messages. Typing it into the address bar is not a test.
     On Android, verify with
     `adb shell pm verify-app-links --re-verify com.example.app` and
     `adb shell pm get-app-links com.example.app` (expect `verified`). A failure
     usually means a SHA-256 in the Dashboard that does not match the installed
     build.
   - Custom scheme: `adb shell am start -a android.intent.action.VIEW -d "myapp://products/42" com.example.app`
     or `xcrun simctl openurl booted "myapp://products/42"`.
   - Expo Router with `+native-intent`: check that the route resolves before the
     navigator mounts.
3. **Clean up.** Ask: "Do you want me to remove the remaining Branch or AppsFlyer
   code?" If yes, use the "Remove leftovers" list in the reference file: imports,
   packages, config keys, environment variables, old link hosts, dead code. Remove
   nothing the user did not confirm.

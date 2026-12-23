---
name: detour-onboarding
description: "Sets up Detour, Software Mansion's deferred deep linking platform, in a React Native (Expo or bare), iOS, Android, or Flutter app: the app in the Detour Dashboard, Universal Links and App Links, SDK initialization and link handling, analytics events, and a deferred-link test. Use when the user asks what Detour is, wants to get started with Detour, wants to add deferred deep links or deep linking to an app that has none, installs or configures the Detour SDK, configures the Detour Dashboard, or tests Detour links. For an app that already uses Branch or AppsFlyer, use migrate-to-detour instead."
---

# Detour onboarding

Detour sends a user to specific content in a mobile app, also when the app is not
installed yet: Detour records the click, the user installs the app from the store,
and on first open the SDK asks Detour for the link and returns it. When the app is
installed, Detour links open it directly as Universal Links (iOS) or App Links
(Android). Docs: https://detour.swmansion.com/docs/platform/fundamentals/introduction.md

## Where facts come from

Use these sources in this order, and tell the user when two of them disagree:

1. **The SDK installed in the user's project** for API names, signatures, enum
   values, and config fields. Check every symbol you write against it once it is
   installed. Where each SDK keeps its public API is in the platform reference
   file.
2. **The Detour docs page for the step**, as Markdown at the `.md` URLs in this
   file and in the reference files. If you can fetch web pages, read the page
   before you write code for that step. The docs change with each release, and
   this skill does not. If a `.md` page ends early or lacks the section you need,
   read the HTML page instead: the same URL without `.md`, ending in `/`.
3. **This skill and its reference files.** They work without network access. If
   you cannot fetch pages, use them and give the user the docs URL to check.

## Standing rules

- Work through the phases in order. After each phase, ask the user whether it
  worked before you start the next one. If the user asks about one phase only,
  go straight to it.
- In code, use placeholders (`YOUR_API_KEY`, `YOUR_APP_ID`, `YOUR_ORG`) and read
  the real values from build config or environment variables. Do not ask the user
  to paste keys into the chat. The file that holds the values must not be
  committed: check `.gitignore` and add the file if needed. The publishable key
  ends up in the app binary anyway, so this keeps it out of the repository, not
  out of the app.
- Copy the Associated Domains entry and the Android intent filter from the snippets
  the Dashboard generates for the app. Never write the intent filter by hand: it
  carries the app's `pathPrefix` and the short-link prefixes.
- Register only the host the app is assigned to: the organization subdomain
  (`YOUR_ORG.godetour.link`) or the custom domain, not both. On Android 11 and
  lower, one host without `assetlinks.json` fails verification for all hosts.
- Check the project's README or `package.json` scripts for the run command
  before you run the app.

## Step 0: what you need to know

Infer from the project first: `package.json` (`react-native`, `expo`,
`expo-router`, `@react-navigation/*`), `pubspec.yaml`, an `.xcodeproj` or
`Package.swift`, `build.gradle(.kts)`. Ask only what is still unclear, in one
message:

1. Which platform: React Native (Expo or bare), iOS (Swift), Android (Kotlin or
   Java), or Flutter.
2. Whether the user already has a Detour account and an app in the Dashboard. If
   yes, skip to Phase 2.

## Phase 1: Dashboard

Docs: https://detour.swmansion.com/docs/platform/fundamentals/getting-started.md

1. **Account** — the user signs up at https://godetour.dev/auth/signup and
   confirms the email.
2. **Organization** — create one or join one by invitation. Its subdomain is the
   host of every link: `https://YOUR_ORG.godetour.link`.
3. **App** — create it with an **App Name**. Detour generates the **App ID**, the
   **Publishable API Key**, and the app link
   `https://YOUR_ORG.godetour.link/APP_HASH`. The path and query after `APP_HASH`
   are the in-app destination.
4. **Link settings** tab — set **Redirect URL for web fallback** (where desktop
   and other non-app traffic goes). Leave **Short links** and
   **Matching configuration** for later.
5. **App configuration** tab:
   - The **SDK credentials** card shows the **App ID** and the
     **Publishable API Key**. The SDK needs both.
   - iOS card: **Bundle ID**, **Team ID**, and **App Store ID** (all required;
     for an app that is not published yet, create its record in App Store
     Connect to get the ID). The card also has a copy link option. With it on,
     an iOS click shows a page where the user can copy the link, and the SDK
     (`shouldUseClipboard`, on by default) reads it on first open. With it off,
     iOS matching runs without the clipboard signal.
   - Android card: **Package name**, a production SHA-256 certificate
     fingerprint, and optional debug fingerprints. Saving needs at least one
     fingerprint.
   - Saving generates the integration snippets used in Phase 2.

Where the user finds the platform values:

| Value | Where to find it |
| --- | --- |
| Bundle ID | Xcode → target → **General** → **Bundle Identifier**; Expo `expo.ios.bundleIdentifier`; Flutter `PRODUCT_BUNDLE_IDENTIFIER` in `ios/Runner.xcodeproj/project.pbxproj` |
| Team ID | Apple Developer account → **Membership details**, or Xcode **Signing & Capabilities** |
| App Store ID | App Store Connect → the app → **App Information** → **Apple ID**, or the number in the App Store URL |
| Package name | `applicationId` in `android/app/build.gradle(.kts)`, or Expo `expo.android.package` |

SHA-256: add one fingerprint for each key that signs a build the user installs.
If it does not match the installed build, App Links open in the browser. If the
user has no release key yet, start with the debug fingerprint and add the others
before testing App Links on those builds. An Expo project without an `android/`
folder has no debug keystore until `npx expo prebuild` or `npx expo run:android`
creates it. With EAS, read the fingerprint from EAS.

- Local debug builds: `keytool -list -v -keystore android/app/debug.keystore -storepass android | grep SHA256`
  (React Native and Expo projects), or `~/.android/debug.keystore` (Flutter and
  native Android). `keytool` prints the colon-separated format the Dashboard
  expects.
- EAS builds: `eas credentials -p android`, then the build profile, then
  **Keystore**.
- Installs from Google Play, internal testing included: Play Console →
  **Protected with Play** → **Manage Play app signing** →
  **App signing key certificate**. Play re-signs every build it delivers, so the
  upload key fingerprint does not match these installs.

Details: https://detour.swmansion.com/docs/platform/fundamentals/universal-app-links.md, section "Finding your Android SHA-256 fingerprint".

### Doing the Dashboard steps

Default: give the user one step at a time with the exact labels above, and wait
for confirmation.

If you can operate a browser on the user's computer (for example Claude in
Chrome, the Codex browser, or an IDE browser tool) and the user wants you to,
you can do the steps yourself in their signed-in session. Then:

- The user signs up, signs in, confirms the email, and solves any CAPTCHA. Never
  type a password.
- Ask before you create an organization or an app, save a form, or click
  **Generate new key**. A new key revokes the previous one immediately, and apps
  built with it stop matching links.
- You can read the **App ID** and the **Publishable API Key** from the page. Ask
  before you write them to a file, and write them only to a file that is not
  committed (check `.gitignore`).
- Do not open, generate, or copy the **Secret API Key**. The SDK does not use it.
- If the page does not match these steps, follow the page, check the docs page,
  and tell the user what differed.

## Phase 2: SDK and links

Read the reference file for the platform and follow its sections in order:
install, register the Detour host, initialize, handle links.

- React Native (Expo or bare): read `references/react-native.md`. Before writing
  link handling, check whether the app uses Expo Router or React Navigation.
- iOS: read `references/ios.md`. Check whether the app uses a SceneDelegate,
  SwiftUI, or only an AppDelegate.
- Android: read `references/android.md`.
- Flutter: read `references/flutter.md`.

What every platform shares:

- One callback or listener returns every link. Its `type` says where it came from:
  deferred (clicked before install), verified (Universal Link or App Link), or a
  custom scheme. The exact field names and casing are in the reference file.
- The link carries a ready route (path plus query), the path alone, the parsed
  query params, and the original URL. Navigate with the route, then mark the link
  as handled so the app does not navigate again on resume.
- Link processing modes: all sources (default), web links and deferred only, or
  deferred only. Keep the default unless another deep linking SDK still handles
  some link types. The app's own router (Expo Router, React Navigation) does not
  count: the reference file shows how Detour works with it.
- Deferred links work without Universal Links or App Links. Without them, a Detour
  link does not open the app when it is already installed.

## Phase 3: Analytics

Docs: https://detour.swmansion.com/docs/platform/fundamentals/analytics.md

If the user asked only about links, offer this phase instead of doing it.

- Detour counts clicks, installs via link, fallbacks, and organic vs non-organic
  installs without app code. Every SDK also sends an `app_open` event by itself.
  Do not log `app_open` or call `logRetention("app_open")` yourself.
- Log other actions with `logEvent` and the predefined event names (`Login`,
  `SignUp`, `Purchase`, `AddToCart`, `ViewItem`, and others in the SDK's enum;
  camelCase on iOS and Flutter).
- Custom event names: `logEvent("name", data)` on React Native from 2.5.0,
  Android from 1.2.0, and iOS (the SDK checks the name from 1.3.0);
  `logCustomEvent("name", data:)` on Flutter from 1.3.0. Older Android and
  Flutter versions accept only the enum: upgrade instead of mapping to an enum
  value that only looks close. A custom name matches `^[a-z0-9_]{1,64}$`, does
  not start with `af_` or `dt_`, and is not `opened_via_universal_link`. Keep
  names fixed and put changing values such as IDs in the event data: an app can
  have up to 500 custom names.
- `logRetention(name)` feeds the retention charts only (up to 30 days per
  cohort). It is not a substitute for events.
- Not every plan shows the **Events** view. If logged events do not appear,
  check the plan on https://detour.swmansion.com/docs/platform/fundamentals/billing.md.

The exact calls are in the platform reference file.

## Phase 4: Test

Docs: https://detour.swmansion.com/docs/platform/fundamentals/testing.md

An install from the App Store or Google Play needs a real device. Before the app
is published, the deferred test also runs on a simulator or an emulator with a
development build. There the match is probabilistic only.

Deferred link, before the app is published:

1. Uninstall the app.
2. Open the app link (`https://YOUR_ORG.godetour.link/APP_HASH/some/path`) in a
   mobile browser on the same device. The redirect ends on the web fallback or a
   missing store page. The click is recorded anyway.
3. Install a development build and open it, within the matching window (15
   minutes by default, set in **Matching configuration**).
4. Check the link the SDK returns.

After the app is published, the same steps go through the real store listing.

Each deferred test needs a new click and a fresh install: Detour matches a click
only once, and the SDK asks for a deferred link only on the first launch. Test
with the app link before you test short links.

Universal Link or App Link: with the app installed, tap the link in another app
such as Notes or Messages. Typing it into the browser address bar does not open
the app. Platform commands (for example Android App Link verification) are in the
reference file.

## How matching works

Read this only when the user asks why a link did or did not match.

- **Deterministic** — on Android, the Play Install Referrer carries the click's
  `click_id`. Installs from outside Google Play have no referrer.
- **Probabilistic** — otherwise Detour compares signals from the click and the
  first open (IP address, device and system version, screen, locale, timezone,
  and on iOS the clipboard when the user allows the paste) and returns the best
  click above a threshold, within a time window. Both are set per app in
  **Matching configuration**.
- Limits: VPNs and iCloud Private Relay change the IP, a click on one device never
  matches an install on another, and the match is best effort. Do not route
  sensitive data through deferred links.

Weights, defaults, and ranges change. Take them from
https://detour.swmansion.com/docs/platform/architecture/matching.md and
https://detour.swmansion.com/docs/platform/architecture/architecture-limitations.md.

# Android: Branch / AppsFlyer to Detour

Docs (Markdown): https://detour.swmansion.com/docs/sdk/android/sdk-installation.md, https://detour.swmansion.com/docs/sdk/android/sdk-usage.md, https://detour.swmansion.com/docs/sdk/android/testing.md, https://detour.swmansion.com/docs/sdk/android/api-reference.md

## Contents

- Find the old SDK
- Links: replace the domain
- Install: add Detour
- Initialization and link handling
- Analytics calls
- Remove leftovers

## Find the old SDK

```bash
grep -rnE "io\.branch|Branch\.|app\.link|BranchKey|BRANCH_|key_live_|key_test_|com\.appsflyer|AppsFlyerLib|AFInAppEvent|AF_DEV_KEY|APPSFLYER|onelink\.me" \
  --include='*.kt' --include='*.java' --include='*.xml' --include='*.gradle' --include='*.kts' \
  --include='*.toml' --include='*.properties' --include='*.pro' .
```

- Gradle: `io.branch.sdk.android:library` or `com.appsflyer:af-android-sdk` in `app/build.gradle(.kts)` or `gradle/libs.versions.toml`.
- Manifest: Branch `<meta-data>` entries `io.branch.sdk.BranchKey`, `io.branch.sdk.BranchKey.test`, `io.branch.sdk.TestMode`. Intent filters with the hosts `*.app.link`, `*-alternate.app.link`, `*.test-app.link` (Branch) or `*.onelink.me` with a template `pathPrefix` (AppsFlyer). A custom-scheme filter that the old SDK used.
- Code: an `Application` subclass that calls `Branch.getAutoInstance` or `AppsFlyerLib.getInstance().init` / `start`; `Branch.sessionBuilder` in the activity's `onStart` / `onNewIntent`; `subscribeForDeepLink`; `BranchEvent` and `AppsFlyerLib.getInstance().logEvent` calls.
- Keys: Branch `key_live_…` / `key_test_…`; the AppsFlyer dev key in code, `BuildConfig` fields, `gradle.properties`, `local.properties`, or CI variables.
- R8/ProGuard: `-keep` rules for `io.branch` or `com.appsflyer` in `proguard-rules.pro`.

## Links: replace the domain

### Before (Branch)

```xml
<intent-filter android:autoVerify="true">
    <action android:name="android.intent.action.VIEW" />
    <category android:name="android.intent.category.DEFAULT" />
    <category android:name="android.intent.category.BROWSABLE" />
    <data android:scheme="https" android:host="example.app.link" />
    <data android:scheme="https" android:host="example-alternate.app.link" />
</intent-filter>
```

### Before (AppsFlyer)

```xml
<intent-filter android:autoVerify="true">
    <action android:name="android.intent.action.VIEW" />
    <category android:name="android.intent.category.DEFAULT" />
    <category android:name="android.intent.category.BROWSABLE" />
    <data android:scheme="https" android:host="example.onelink.me" android:pathPrefix="/ABCD" />
</intent-filter>
```

### After (Detour)

Do not write the App Link intent filter by hand. Copy the intent-filter snippet that the Dashboard generates for the app into the activity that passes intents to Detour (the activity with `DetourDelegate`, `android:exported="true"`). The snippet has this shape, shown for recognition only:

```xml
<!-- Shape only. Copy the real snippet from the Detour Dashboard: it carries pathPrefix="/APP_HASH" and the short-link prefixes. -->
<intent-filter android:autoVerify="true">
    <action android:name="android.intent.action.VIEW" />
    <category android:name="android.intent.category.DEFAULT" />
    <category android:name="android.intent.category.BROWSABLE" />
    <data android:scheme="https" />
    <data android:host="YOUR_ORG.godetour.link" />
    <data android:pathPrefix="/APP_HASH" />
</intent-filter>
```

- Replace the old `autoVerify` filter with the snippet. Do not add the Detour host to the old filter, and do not keep old hosts by default. On Android 11 and lower, one host without a valid `assetlinks.json` for this app makes verification fail for every host. Keep an old host only if the user asks for it and the old provider serves that file for this app.
- If the snippet is not available yet, keep the old filter, add `<!-- TODO: paste the intent filter from the Detour Dashboard -->` next to it, and tell the user. Do not guess the prefixes.
- The package name in the Dashboard must equal the installed build's `applicationId`, including any `applicationIdSuffix`.
- Keep a custom-scheme filter if the app's own links use it; the Dashboard does not generate one. Detour handles it with `LinkProcessingMode.ALL` and turns the scheme host into the first route segment: `myapp://open/products/42` returns the route `/open/products/42`.

Full version: https://detour.swmansion.com/docs/sdk/android/sdk-installation.md, section "Manifest integration"

## Install: add Detour

```kotlin
// app/build.gradle.kts
dependencies {
    implementation("com.swmansion.detour:detour-sdk:1.2.0")
    // Keep the old SDK line until every old call is replaced, then remove it
    // in "Remove leftovers", for example:
    // implementation("io.branch.sdk.android:library:5.x.x")
    // implementation("com.appsflyer:af-android-sdk:6.x.x")
}
```

- Detour is on Maven Central (`mavenCentral()`); do not add another repository. The latest version is the `<release>` value in https://repo1.maven.org/maven2/com/swmansion/detour/detour-sdk/maven-metadata.xml.
- Requirements: `minSdk` 21+, `compileSdk` 34+ (required by the SDK's `androidx.core` dependency), Kotlin 2.0+, JVM target 11+. Check the Kotlin Gradle plugin version in the root `build.gradle(.kts)`, `settings.gradle(.kts)`, or `gradle/libs.versions.toml`, and `jvmTarget` / `compileOptions` in `app/build.gradle(.kts)`. Do not add network permissions or R8/ProGuard rules for Detour; the AAR brings both.
- Detour declares `com.android.installreferrer:installreferrer` as its own dependency. Remove an explicit `installreferrer` line only if nothing else in the app uses it.

Credentials: pass the key and the App ID through `BuildConfig`, as the SDK example app does. Put `DETOUR_API_KEY=YOUR_API_KEY` and `DETOUR_APP_ID=YOUR_APP_ID` in `secrets.properties` in the project root, and add that file to `.gitignore`. On CI, set the same names as environment variables. Gradle does not load `secrets.properties` or `local.properties` into `project.findProperty`, so load the file with `java.util.Properties` in `app/build.gradle.kts`:

```kotlin
import java.util.Properties // first line of the file, above plugins { }

val secrets = Properties().apply {
    val file = rootProject.file("secrets.properties")
    if (file.exists()) file.inputStream().use { load(it) }
}

android {
    defaultConfig {
        buildConfigField("String", "DETOUR_API_KEY", "\"${secrets["DETOUR_API_KEY"] ?: System.getenv("DETOUR_API_KEY") ?: ""}\"")
        buildConfigField("String", "DETOUR_APP_ID", "\"${secrets["DETOUR_APP_ID"] ?: System.getenv("DETOUR_APP_ID") ?: ""}\"")
    }
    buildFeatures {
        buildConfig = true // AGP 8+ does not generate BuildConfig fields without this
    }
}
```

If the project already passes the old SDK key through `BuildConfig` (from a properties file or environment variables), reuse that source and only add the two Detour fields. If a value is empty, `Detour.initialize` logs `[Detour] apiKey or appId is missing` and does not initialize.

Full version: https://detour.swmansion.com/docs/sdk/android/sdk-installation.md, sections "Requirements", "Add dependency" and "Credentials"

## Initialization and link handling

### Before (Branch)

```kotlin
class MyApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        Branch.getAutoInstance(this)
    }
}

// MainActivity
override fun onStart() {
    super.onStart()
    Branch.sessionBuilder(this).withCallback { branchUniversalObject, linkProperties, error ->
        // navigate using branchUniversalObject / linkProperties
    }.withData(this.intent.data).init()
}

override fun onNewIntent(intent: Intent?) {
    super.onNewIntent(intent)
    setIntent(intent)
    if (intent != null && intent.getBooleanExtra("branch_force_new_session", false)) {
        Branch.sessionBuilder(this).withCallback { referringParams, error -> /* … */ }.reInit()
    }
}
```

### Before (AppsFlyer)

```kotlin
class MyApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        AppsFlyerLib.getInstance().init("AF_DEV_KEY", null, this)
        AppsFlyerLib.getInstance().subscribeForDeepLink { result ->
            if (result.status == DeepLinkResult.Status.FOUND) {
                val value = result.deepLink?.deepLinkValue // isDeferred marks a deferred link
                // navigate using value
            }
        }
        AppsFlyerLib.getInstance().start(this)
    }
}
```

### After (Detour)

```kotlin
import android.content.Intent
import android.os.Bundle
import android.util.Log
import androidx.appcompat.app.AppCompatActivity
import com.swmansion.detour.Detour
import com.swmansion.detour.DetourConfig
import com.swmansion.detour.DetourDelegate
import com.swmansion.detour.models.LinkResult

class MainActivity : AppCompatActivity() {

    private val detourDelegate = DetourDelegate(
        lifecycleOwner = this,
        config = DetourConfig(
            apiKey = BuildConfig.DETOUR_API_KEY, // Publishable API Key from the Detour Dashboard
            appId = BuildConfig.DETOUR_APP_ID,   // App ID from the Detour Dashboard
        ),
        onLinkResult = { result -> handleLinkResult(result) },
    )

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        Detour.initialize(this, detourDelegate.config) // the delegate does not initialize the SDK; a second call only logs a warning
        detourDelegate.onCreate(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        detourDelegate.onNewIntent(intent)
    }

    private fun handleLinkResult(result: LinkResult) {
        when (result) {
            // route: path and query without the app hash, for example "/products/42?ref=mail"
            // type: LinkType.DEFERRED, LinkType.VERIFIED (App Link) or LinkType.SCHEME
            is LinkResult.Success -> navigateTo(result.route, result.params)
            is LinkResult.NotFirstLaunch -> Unit // the deferred lookup already ran for this install
            is LinkResult.NoLink -> Unit         // no link, or an App Link over the plan's click limit
            is LinkResult.Error -> Log.e("Detour", "Link error", result.exception)
        }
    }

    private fun navigateTo(route: String, params: Map<String, String>) { /* map the route to the app's screens */ }
}
```

- Delete the old SDK code from the `Application` subclass and the activity. Detour needs no `Application` code. `Detour.initialize` can move to `Application.onCreate()` if it runs before the first link is processed; call it once per process.
- Data mapping: a Detour link carries the destination in its path and query (`https://YOUR_ORG.godetour.link/APP_HASH/products/42?ref=mail`). Values that came from `branchUniversalObject` / `linkProperties` / `referringParams` or from AppsFlyer `deepLinkValue` and `deep_link_sub*` now come from `result.route`, `result.pathname`, and `result.params`.
- Deferred check: Branch first-session data and AppsFlyer `isDeferred` become `result.type == LinkType.DEFERRED` (`com.swmansion.detour.models.LinkType`).
- Keep the activity's `android:launchMode` (Branch setups use `singleTask`). `onNewIntent` is called only for `singleTop` or `singleTask`. Keep `setIntent(intent)`.
- If the app's navigation library handles App Links and scheme links itself, use `linkProcessingMode = LinkProcessingMode.DEFERRED_ONLY` and call `Detour.getDeferredLink()` in `lifecycleScope.launch` instead of the delegate; see the usage page, section "Deferred-only flow".

Full version: https://detour.swmansion.com/docs/sdk/android/sdk-usage.md, section "Delegate setup"

## Analytics calls

### Before (Branch)

```kotlin
BranchEvent(BRANCH_STANDARD_EVENT.PURCHASE)
    .setCurrency(CurrencyType.USD)
    .setRevenue(29.99)
    .addCustomDataProperty("product_id", "abc123")
    .logEvent(context)
```

### Before (AppsFlyer)

```kotlin
AppsFlyerLib.getInstance().logEvent(
    context,
    AFInAppEventType.PURCHASE,
    mapOf(
        AFInAppEventParameterName.REVENUE to 29.99,
        AFInAppEventParameterName.CURRENCY to "USD",
        AFInAppEventParameterName.CONTENT_ID to "abc123",
    ),
)
```

### After (Detour)

```kotlin
import com.swmansion.detour.analytics.DetourAnalytics
import com.swmansion.detour.analytics.DetourEventNames

DetourAnalytics.logEvent(
    DetourEventNames.Purchase,
    mapOf("value" to 29.99, "currency" to "USD", "product_id" to "abc123"),
)
```

- Map events with the table in SKILL.md. An event with no enum value there (custom events, `BranchEvent("name")`, AppsFlyer names outside the table) keeps its own name: `DetourAnalytics.logEvent("add_to_wishlist", mapOf("sku" to "abc123"))`, SDK 1.2.0 or later. Do not pick a different enum value that only looks close.
- A name matches `^[a-z0-9_]{1,64}$`, does not start with `af_` or `dt_` (rename AppsFlyer names), and is not `opened_via_universal_link`. `logEvent` drops an invalid name and logs `[Detour:ANALYTICS] Event "…" dropped: …`. Keep names fixed and put changing values such as IDs in `data`: an app can have up to 500 custom names.
- `data` is any Gson-serializable value, at most 2,048 bytes as JSON. Parameter keys are free-form.
- `logRetention(name)` feeds the retention stream only and takes no data. It does not replace events. Use the same name format.
- Do not log `DetourEventNames.OpenedViaUniversalLink`. It is deprecated and `logEvent` drops it: Detour records App Link opens as clicks.
- Drop the old session, install, and app-open events. `Detour.initialize` sends `app_open` itself; do not call `logRetention("app_open")`.

Full version: https://detour.swmansion.com/docs/platform/fundamentals/analytics.md, section "Custom event names"

## Remove leftovers

- [ ] Old Gradle dependency lines and version-catalog entries are removed (after every old call is replaced), and Gradle sync passes.
- [ ] Branch `<meta-data>` entries (`io.branch.sdk.BranchKey`, `io.branch.sdk.BranchKey.test`, `io.branch.sdk.TestMode`) are removed from `AndroidManifest.xml`.
- [ ] The old hosts are gone from every `autoVerify` intent filter. The https filter is the Dashboard snippet.
- [ ] `Branch.getAutoInstance`, `Branch.enableLogging`, `Branch.sessionBuilder` (`init` / `reInit`), `AppsFlyerLib.getInstance()` calls, and `subscribeForDeepLink` are removed. If the `Application` subclass is now empty, ask the user before deleting it and its `android:name` attribute.
- [ ] Old keys are removed from code, `BuildConfig` fields, `gradle.properties`, `local.properties`, and CI variables.
- [ ] `-keep` rules for `io.branch` and `com.appsflyer` are removed from `proguard-rules.pro`.
- [ ] Every old event call is replaced or deliberately dropped.
- [ ] The grep from "Find the old SDK" returns no Branch or AppsFlyer matches.
- [ ] On an Android 12+ device with the new build installed, `adb shell pm get-app-links com.example.app` shows the Detour host as `verified` and no Branch or AppsFlyer host. If the Detour host is not verified, fix the package name or SHA-256 in the Dashboard; do not force-approve with `pm set-app-links`.

Full version: https://detour.swmansion.com/docs/sdk/android/testing.md, section "App Link verification and the SHA-256 fingerprint"

# Detour Android SDK: setup reference

Docs (Markdown): https://detour.swmansion.com/docs/sdk/android/sdk-installation.md, https://detour.swmansion.com/docs/sdk/android/sdk-usage.md, https://detour.swmansion.com/docs/sdk/android/testing.md, https://detour.swmansion.com/docs/sdk/android/api-reference.md

## Contents

- Requirements
- Install
- Register the Detour host
- Initialize and handle links
- Analytics
- Platform testing notes
- Check the installed SDK

## Requirements

- `minSdk` 21 or higher.
- `compileSdk` 34 or higher (the SDK's AndroidX dependencies require it).
- Kotlin 2.0 or higher.
- JVM target 11 or higher: `compileOptions` with `JavaVersion.VERSION_11` and `kotlinOptions { jvmTarget = "11" }`.
- Do not add `INTERNET` / `ACCESS_NETWORK_STATE` permissions or R8/ProGuard rules for Detour. The AAR declares both permissions and ships its own consumer rules.

Full version: https://detour.swmansion.com/docs/sdk/android/sdk-installation.md, section "Requirements"

## Install

The SDK is on Maven Central. Check that `settings.gradle(.kts)` lists `mavenCentral()` in `dependencyResolutionManagement`. Do not add any other repository.

```kotlin
// app/build.gradle.kts
dependencies {
    implementation("com.swmansion.detour:detour-sdk:1.2.0")
}
```

Groovy: `implementation "com.swmansion.detour:detour-sdk:1.2.0"`. With a version catalog, add the coordinate to `gradle/libs.versions.toml`. The latest version is the `<release>` value in https://repo1.maven.org/maven2/com/swmansion/detour/detour-sdk/maven-metadata.xml.

### Credentials

Pass the key and the App ID through `BuildConfig`, as the SDK example app does. Put `DETOUR_API_KEY=YOUR_API_KEY` and `DETOUR_APP_ID=YOUR_APP_ID` in `secrets.properties` in the project root, and add that file to `.gitignore`. On CI, set the same names as environment variables. Gradle does not load `secrets.properties` or `local.properties` into `project.findProperty`, so load the file with `java.util.Properties` in `app/build.gradle.kts`:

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

If the project already has a secrets mechanism, use it and keep the two field names. If a value is empty, `Detour.initialize` logs `[Detour] apiKey or appId is missing` and does not initialize, and every link call returns `LinkResult.Error` ("Detour SDK not initialized").

Full version: https://detour.swmansion.com/docs/sdk/android/sdk-installation.md, sections "Add dependency" and "Credentials"

## Register the Detour host

### App Links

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

- If the snippet is not available yet, leave `<!-- TODO: paste the intent filter from the Detour Dashboard -->` and tell the user. Do not guess the prefixes. A manifest change needs a new native build.
- Do not add hosts that the Dashboard did not generate, for example both the Detour subdomain and a custom domain. On Android 11 and lower, one host without a valid `assetlinks.json` makes verification fail for all hosts.
- The package name in the Dashboard must equal the installed build's `applicationId`, including any `applicationIdSuffix`. The SHA-256 must belong to the key that signed the installed build (see Platform testing notes).

### Custom scheme (optional)

The Dashboard does not generate custom-scheme registration. Add a separate `<intent-filter>` (no `autoVerify`) to the same activity with the `VIEW` action, the `DEFAULT` and `BROWSABLE` categories, and `<data android:scheme="myapp" />`. The SDK processes scheme links only with `LinkProcessingMode.ALL` (the default). `myapp://products/42` returns the route `/products/42`.

Full version: https://detour.swmansion.com/docs/sdk/android/sdk-installation.md, section "Manifest integration"

## Initialize and handle links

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
        Detour.initialize(this, detourDelegate.config) // the delegate does not initialize the SDK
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

- Call `Detour.initialize` once per process; a second call logs a warning and changes nothing. It can go in `Application.onCreate()` instead if it runs before the first link is processed.
- `onNewIntent` runs only when an existing instance receives the link (`singleTop` or `singleTask`). Keep `setIntent(intent)`.
- `DetourDelegate` accepts any `LifecycleOwner`: `ComponentActivity` (Compose apps), `AppCompatActivity`, or `Fragment`.
- Navigation library already handles App Links and scheme links: set `linkProcessingMode = LinkProcessingMode.DEFERRED_ONLY` (`com.swmansion.detour.models`) and call `Detour.getDeferredLink()` in `lifecycleScope.launch` instead of the delegate; see the usage page, section "Deferred-only flow". Without the delegate in general: `Detour.processLink(intent)` in `lifecycleScope.launch`. Java: `DetourConfig.Builder(apiKey, appId).build()`.

Full version: https://detour.swmansion.com/docs/sdk/android/sdk-usage.md, section "Delegate setup"

## Analytics

```kotlin
import com.swmansion.detour.analytics.DetourAnalytics
import com.swmansion.detour.analytics.DetourEventNames

DetourAnalytics.logEvent(DetourEventNames.Purchase, mapOf("value" to 9.99, "currency" to "USD"))
DetourAnalytics.logEvent("level_complete", mapOf("level" to 3)) // custom name, SDK 1.2.0+
DetourAnalytics.logRetention("day_7_return")
```

- `logEvent` takes a `DetourEventNames` value or a custom name.
- Custom names (SDK 1.2.0 or later): `DetourAnalytics.logEvent("level_complete", mapOf("level" to 3))`. A name matches `^[a-z0-9_]{1,64}$`, does not start with `af_` or `dt_`, and is not `opened_via_universal_link`. `logEvent` drops an invalid name and logs `[Detour:ANALYTICS] Event "…" dropped: …`. Keep names fixed and put changing values such as IDs in `data`: an app can have up to 500 custom names.
- `data` is any Gson-serializable value (map, primitive, data class), at most 2,048 bytes as JSON.
- `logRetention(name)` feeds the retention stream only and takes no data. Use the same name format.
- Do not log `DetourEventNames.OpenedViaUniversalLink`. It is deprecated and `logEvent` drops it: Detour records App Link opens as clicks.
- Do not call `logRetention("app_open")` and do not log `app_open` in any other way. `Detour.initialize` sends `app_open` itself.
- Call analytics only after `Detour.initialize`. Earlier calls log `[Detour:ANALYTICS] Analytics not initialized` and are dropped.

Full version: https://detour.swmansion.com/docs/platform/fundamentals/analytics.md, section "Custom event names"

## Platform testing notes

Deferred test on an emulator or a device. Each test needs a new click: uninstall, click, install, open.

```bash
adb uninstall com.example.app
# With the app not installed, this opens the link in the browser and records the click:
adb shell am start -a android.intent.action.VIEW -d "https://YOUR_ORG.godetour.link/APP_HASH/products/42"
./gradlew :app:installDebug   # then open the app
```

A build installed with adb or Android Studio has no Play Install Referrer, so the match is probabilistic. Expect `Success` with `type = DEFERRED`; a relaunch returns `NotFirstLaunch`.

App Link and scheme link with the app installed, from a cold start and a warm start. Expect `type = VERIFIED` and `type = SCHEME`, both with the route `/products/42`. Keep `/APP_HASH` in the https URL: the intent filter matches only that prefix.

```bash
adb shell am start -a android.intent.action.VIEW -d "https://YOUR_ORG.godetour.link/APP_HASH/products/42" com.example.app
adb shell am start -a android.intent.action.VIEW -d "myapp://products/42" com.example.app
```

If an App Link opens the browser instead of the app (Android 12+):

```bash
curl -s https://YOUR_ORG.godetour.link/.well-known/assetlinks.json   # package and SHA-256 that Detour serves
adb shell pm verify-app-links --re-verify com.example.app
adb shell pm get-app-links com.example.app                            # expect: YOUR_ORG.godetour.link: verified
```

- Wait a few minutes after `--re-verify`. `none` means the verifier has not finished. Any other state, including a number of 1024 or higher (a verifier-specific error code), means the domain is not verified.
- The usual cause is a Dashboard SHA-256 that does not belong to the key that signed the installed build. Android Studio run or `./gradlew installDebug`: `keytool -list -v -keystore ~/.android/debug.keystore -storepass android | grep SHA256`. Any Google Play track: the Play App Signing key, not the upload key. Other builds: `./gradlew signingReport` (per variant) or `apksigner verify --print-certs app.apk`.
- Do not force-approve the domain with `adb shell pm set-app-links --package com.example.app 2 all` or `pm set-app-links-user-selection`. That opens links on this one device only and hides a wrong fingerprint, so links keep failing for users.
- Logs: `adb logcat | grep -i detour`. An App Link over the plan's click limit returns `NoLink` and logs `[Detour:CLICK_LIMIT_ERROR]`.

Full version: https://detour.swmansion.com/docs/sdk/android/testing.md, section "App Link verification and the SHA-256 fingerprint"

## Check the installed SDK

```bash
grep -rn "detour-sdk" --include='*.gradle' --include='*.kts' --include='*.toml' .   # declared version
find ~/.gradle/caches/modules-2/files-2.1/com.swmansion.detour/detour-sdk -name "*.aar" -o -name "*-sources.jar"
unzip -o <path-to>/detour-sdk-<version>.aar classes.jar -d /tmp/detour-sdk
javap -cp /tmp/detour-sdk/classes.jar com.swmansion.detour.analytics.DetourAnalytics
```

The SDK is an AAR in the Gradle cache. Read the `-sources.jar` if Gradle downloaded it; otherwise list signatures with `javap`. Public classes: `com.swmansion.detour` (`Detour`, `DetourConfig`, `DetourDelegate`), `com.swmansion.detour.models` (`LinkResult`, `LinkType`, `LinkProcessingMode`, `ShortLinkResponse`), `com.swmansion.detour.analytics` (`DetourAnalytics`, `DetourEventNames`), `com.swmansion.detour.storage` (`DetourStorage`). If `javap` shows no `logEvent(java.lang.String, …)` overload, the installed SDK is older than 1.2.0 and cannot log custom event names: upgrade it.

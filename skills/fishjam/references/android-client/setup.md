# Setup

Package: `io.fishjam.android.client`. Group `io.fishjam`, artifact `android-client`. Use the latest version on Maven Central. The snippets below say `<version>` for that release. `io.fishjam:android-client-voip` uses the same version.

Minimum Android 7.0 (API 24). Java 17. Native code ships for `arm64-v8a` and `x86_64` only. An ABI filter that drops both of those will not load the SDK.

`VideoView` is a `@Composable`. Enable Compose in the app module.

## Gradle

`settings.gradle.kts`:

```kotlin
dependencyResolutionManagement {
    repositories {
        google()
        mavenCentral()
        maven { url = uri("https://www.jitpack.io") }
    }
}
```

JitPack stays. The SDK depends on `com.github.fishjam-cloud:webrtc` from JitPack. Maven Central alone cannot resolve that dependency.

App module, Kotlin DSL:

```kotlin
android {
    compileSdk = 35
    defaultConfig {
        minSdk = 24
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    buildFeatures {
        compose = true
    }
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
    }
}

dependencies {
    implementation("io.fishjam:android-client:<version>")
}
```

Groovy:

```groovy
implementation 'io.fishjam:android-client:<version>'
```

The artifact brings `org.webrtc` and `kotlinx-serialization-json` onto the compile classpath (`api`). It ships consumer ProGuard rules for WebRTC, JNA, and the UniFFI classes. Leave those rules in place when the app uses R8.

VoIP calls use a second artifact, `io.fishjam:android-client-voip`, at the same version. That artifact already depends on `io.fishjam:android-client`.

## Permissions the SDK manifest already merges

The AAR manifest includes:

- `INTERNET`
- `ACCESS_NETWORK_STATE`
- `CAMERA`
- `RECORD_AUDIO`
- `MODIFY_AUDIO_SETTINGS`
- `POST_NOTIFICATIONS`
- `FOREGROUND_SERVICE`
- `android.hardware.camera` with `required="false"`

It also registers `PermissionRequestActivity` (camera and microphone prompts) and `ScreenCaptureConsentActivity` (the MediaProjection consent dialog). Do not declare those activities again.

## What the app manifest adds

Background camera, microphone, or screen share needs the typed foreground-service permissions and the service. The AAR does not merge this block. Copy it into the app manifest:

```xml
<uses-permission android:name="android.permission.FOREGROUND_SERVICE" />
<uses-permission android:name="android.permission.FOREGROUND_SERVICE_CAMERA" />
<uses-permission android:name="android.permission.FOREGROUND_SERVICE_MICROPHONE" />
<uses-permission android:name="android.permission.FOREGROUND_SERVICE_MEDIA_PROJECTION" />
<uses-permission android:name="android.permission.POST_NOTIFICATIONS" />

<application>
    <service
        android:name="io.fishjam.android.client.FishjamForegroundService"
        android:exported="false"
        android:foregroundServiceType="camera|microphone|mediaProjection" />
</application>
```

Drop a `foregroundServiceType` you do not use, and drop its `FOREGROUND_SERVICE_*` permission with it. Screen share needs `mediaProjection`. A voice call that stays in the background needs `microphone`. A camera that stays on in the background needs `camera`.

Picture-in-Picture is a flag on the call activity, not a permission. See `picture-in-picture.md`.

Runtime prompts go through `FishjamClient.requestCameraPermission()` and `requestMicrophonePermission()`. See `devices.md`. `ForegroundService.start` asks for `POST_NOTIFICATIONS` on Android 13 and later when the user has not been asked yet. If they refuse, the service still runs and the notification is hidden.

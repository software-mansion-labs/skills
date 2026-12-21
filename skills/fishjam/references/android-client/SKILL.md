---
name: fishjam-android-client
description: "Native Android SDK for Fishjam, Maven coordinates io.fishjam:android-client. Use when writing a Kotlin Android app that joins a Fishjam room, renders video, uses the camera or microphone, routes call audio, shares the screen with MediaProjection, keeps a call alive with a foreground service, shows Picture-in-Picture, or places VoIP calls with io.fishjam:android-client-voip. Trigger on: 'io.fishjam.android.client', 'io.fishjam:android-client', 'io.fishjam:android-client-voip', 'FishjamForegroundService', 'ForegroundServiceConfig', 'PictureInPictureController', 'VoIP.attach', 'fishjam android', 'native android fishjam', 'Android FishjamClient', 'MediaProjection fishjam'. A React Native or Expo app uses the react-native-client sub-skill."
license: MIT
---

# Fishjam Android Client

`io.fishjam:android-client` — Fishjam's SDK for a **native Android app** written in Kotlin. Minimum version is Android 7.0 (API 24). The native libraries are `arm64-v8a` and `x86_64`.

> **Read `../platform/SKILL.md` first** for rooms, peers, tracks, and tokens.
>
> This skill is for a Kotlin app. A React Native or Expo app uses `../react-native-client/SKILL.md`. A native Swift app uses `../ios-client/SKILL.md`.

## Minimal app

```kotlin
// settings.gradle.kts
dependencyResolutionManagement {
    repositories {
        google()
        mavenCentral()
        maven { url = uri("https://www.jitpack.io") }
    }
}

// app/build.gradle.kts
dependencies {
    implementation("io.fishjam:android-client:<version>")
}
```

`<version>` is the latest `io.fishjam:android-client` release on Maven Central. This skill does not name a release. JitPack is required. The SDK depends on `com.github.fishjam-cloud:webrtc`. The app module needs Java 17 and `minSdk` 24. `VideoView` is a Compose function, so the app module enables Compose.

```kotlin
val client = FishjamClient(context, fishjamId = fishjamId)

lifecycleScope.launch {
    val peerToken = backend.peerToken(roomName) // your backend, never the management token
    client.joinRoom(peerToken)
    client.initializeDevices()
}
```

Full install, manifest, and permissions: `setup.md`.

## What to call

| What you need | API | Reference |
|---|---|---|
| Install, manifest, permissions | `io.fishjam:android-client` | `setup.md` |
| Join and leave a room | `joinRoom`, `leaveRoom`, `peerStatus`, `events` | `connection.md` |
| Remote peers and video | `roomState`, `VideoView` | `peers-and-video.md` |
| Camera and microphone | `startCamera`, `startMicrophone`, `initializeDevices` | `devices.md` |
| Speaker, earpiece, Bluetooth | `selectAudioOutput`, `availableAudioOutputs` | `devices.md` |
| Screen share (MediaProjection) | `startScreenShare` | `screen-sharing.md` |
| Keep the call alive in the background | `ForegroundService`, `foregroundServiceConfig` | `foreground-service.md` |
| Picture-in-Picture | `PictureInPictureController` | `picture-in-picture.md` |
| VoIP calls (FCM + Telecom) | `VoIP` in `io.fishjam:android-client-voip` | `voip.md` |

## Key rules

- **The management token stays on the backend.** The app receives a peer token and passes it to `joinRoom`.
- **One `FishjamClient` per room.** Construct it with the Fishjam ID. Call `close()` when the screen is done with it. `FishjamClient` is `AutoCloseable`.
- **Reconnection is on.** Pass `ReconnectConfig(enabled = false)` to the constructor to turn it off. A reconnect does not start the foreground service again.
- **`initializeDevices()` runs once.** A later call returns `InitializeDevicesStatus.AlreadyInitialized` and does not start the camera or microphone again.
- **Screen share needs the foreground service first.** `startScreenShare()` throws `IllegalStateException` unless `ForegroundService` was started with `enableScreenSharing = true`.
- **An audio-only room rejects video.** `startCamera()` and `startScreenShare()` throw `TrackTypeError` after the peer is connected to an audio-only room.
- **`leaveRoom()` keeps the camera and microphone on.** They publish again on the next join. Screen share ends. Stop the microphone yourself when a VoIP call ends. See `voip.md`.
- **A VoIP call leaves `foregroundServiceConfig` unset.** `io.fishjam:android-client-voip` runs `VoIPCallService`. See `voip.md`.

## Also on `FishjamClient`

These exist on the same class. This skill does not expand them.

- Data messages: `initializeDataChannel`, `publishData`, `subscribeData`. The channels close on leave, disconnect, and reconnect.
- Your own media: `createCustomVideoTrack`, `createCustomAudioTrack`, `setCustomSource`.
- Livestream: `LivestreamViewer`, `LivestreamStreamer`.

## References

| File | When to read |
|---|---|
| `setup.md` | Gradle and Maven coordinates, JitPack, Java 17, manifest, permissions. |
| `connection.md` | `FishjamClient`, `joinRoom`, `leaveRoom`, `peerStatus`, `events`. |
| `peers-and-video.md` | `roomState`, `PeerWithTracks`, `Track`, `VideoView`. |
| `devices.md` | Camera, microphone, permissions, `selectAudioOutput`. |
| `screen-sharing.md` | MediaProjection consent and `startScreenShare`. |
| `foreground-service.md` | `ForegroundServiceConfig` and background streaming. |
| `picture-in-picture.md` | `PictureInPictureController`, activity flags. |
| `voip.md` | FCM push, Telecom, join-on-answer, `reportConnected`. |

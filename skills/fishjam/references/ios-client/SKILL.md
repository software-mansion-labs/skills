---
name: fishjam-ios-client
description: "Native iOS SDK for Fishjam, Swift package fishjam-ios-client. Use when writing a Swift iOS app that joins a Fishjam room, renders video, uses the camera or microphone, routes call audio, shares the screen with a Broadcast Upload Extension and an App Group, integrates CallKit, places VoIP calls with PushKit, or shows Picture-in-Picture. Trigger on: 'fishjam-cloud/fishjam-ios-client', 'import FishjamClient', 'FishjamClient Swift', 'RTCAppGroupIdentifier', 'RTCScreenSharingExtension', 'Broadcast Upload Extension', 'ScreenCapturePicker', 'presentBroadcastPicker', 'CallKitConfig', 'registerForVoIPPushes', 'VoIP.shared', 'fishjam ios', 'native ios fishjam'. A React Native or Expo app uses the react-native-client sub-skill."
license: MIT
---

# Fishjam iOS Client

`fishjam-ios-client` — Fishjam's SDK for a **native iOS app** written in Swift. Import `FishjamClient`. Minimum version is iOS 15. Install it with Swift Package Manager from `https://github.com/fishjam-cloud/fishjam-ios-client`.

> **Read `../platform/SKILL.md` first** for rooms, peers, tracks, and tokens.
>
> This skill is for a Swift app. A React Native or Expo app uses `../react-native-client/SKILL.md`. A native Kotlin app uses `../android-client/SKILL.md`.

## Minimal app

In Xcode: File → Add Package Dependencies…

1. Paste `https://github.com/fishjam-cloud/fishjam-ios-client`.
2. Dependency rule: Up to Next Major Version, from the latest release.
3. Add the `FishjamClient` product to the app target.

```swift
// Package.swift
.package(url: "https://github.com/fishjam-cloud/fishjam-ios-client", from: "<version>")
```

`<version>` is the latest git tag on that repository. This skill does not name a release. The product you import is `FishjamClient`. The package name is `fishjam-ios-client`.

```swift
import FishjamClient

let client = FishjamClient(fishjamId: fishjamId)
let peerToken = try await backend.peerToken(roomName: roomName)
try await client.joinRoom(peerToken: peerToken)
_ = await client.initializeDevices()
```

Full install, Info.plist, and background modes: `setup.md`.

## What to call

| What you need | API | Reference |
|---|---|---|
| Install, Info.plist, background modes | Swift package `fishjam-ios-client` | `setup.md` |
| Join and leave a room | `joinRoom`, `leaveRoom`, `peerStatus`, `events` | `connection.md` |
| Remote peers and video | `roomState`, `VideoView` | `peers-and-video.md` |
| Camera and microphone | `startCamera`, `startMicrophone`, `initializeDevices` | `devices.md` |
| Speaker, earpiece, Bluetooth, AirPlay | `overrideAudioOutput`, `showAudioRoutePicker` | `devices.md` |
| Screen share | Broadcast Upload Extension, `startScreenShare` | `screen-sharing.md` |
| System call UI for a room you already joined | `callKitConfig`, `CallKit` | `callkit.md` |
| VoIP calls (PushKit + CallKit) | `VoIP.shared` | `voip.md` |
| Picture-in-Picture | `PictureInPictureController` | `picture-in-picture.md` |

## Key rules

- **The management token stays on the backend.** The app receives a peer token and passes it to `joinRoom`.
- **One `FishjamClient` per room.** Construct it with the Fishjam ID. Releasing the client closes the connection. `leaveRoom()` does not release the camera.
- **Reconnection is on.** Pass `ReconnectConfig(enabled: false)` to turn it off.
- **`initializeDevices()` runs once.** A later call returns `.alreadyInitialized` and does not start the camera or microphone again.
- **Screen sharing is a Broadcast Upload Extension plus an App Group.** `startScreenShare()` opens a socket and the system broadcast picker. The extension does not link `FishjamClient`.
- **An audio-only room rejects video.** `startCamera()` and `startScreenShare()` throw `TrackTypeError` after the peer is connected to an audio-only room.
- **`leaveRoom()` keeps the camera and microphone on.** They publish again on the next join. Screen share ends.
- **CallKit and Picture-in-Picture need background modes.** `audio` for both. `voip` for CallKit and for VoIP pushes, and for keeping the camera capturing during PiP.
- **A PushKit call uses `VoIP`, not `callKitConfig`.** Leave `callKitConfig` nil. `VoIP` starts and ends the CallKit session. See `voip.md`.

## Also on `FishjamClient`

These exist on the same class. This skill does not expand them.

- Data messages: `initializeDataChannel`, `publishData`, `subscribeData`. The channels close on leave, disconnect, and reconnect.
- Your own media: `createCustomVideoTrack`, `createCustomAudioTrack`, `setCustomSource`.
- Livestream: `LivestreamViewer`, `LivestreamStreamer`.

## References

| File | When to read |
|---|---|
| `setup.md` | Swift Package Manager, Info.plist privacy keys, background modes. |
| `connection.md` | `FishjamClient`, `joinRoom`, `leaveRoom`, `peerStatus`, `events`. |
| `peers-and-video.md` | `roomState`, `PeerWithTracks`, `Track`, `VideoView`. |
| `devices.md` | Camera, microphone, permissions, audio routing. |
| `screen-sharing.md` | Broadcast Upload Extension, App Group, `startScreenShare`. |
| `callkit.md` | `CallKitConfig`, `CallKit.shared`, background modes. For a room the app already joined. |
| `voip.md` | PushKit, `registerForVoIPPushes`, join-on-answer, `reportConnected`. |
| `picture-in-picture.md` | `PictureInPictureController`, `pictureInPictureSource`. |

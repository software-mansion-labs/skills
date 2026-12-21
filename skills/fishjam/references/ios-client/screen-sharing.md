# Screen sharing (Broadcast Upload Extension)

iOS screen sharing is a Broadcast Upload Extension in the app. The extension writes frames into an App Group socket. `FishjamClient` listens on that socket and publishes a video track. The extension does not link the `FishjamClient` package.

## 1. Extension target

Create a Broadcast Upload Extension target (Swift, no UI). The extension bundle id must start with the app bundle id. Example: app `com.example.myapp`, extension `com.example.myapp.ScreenBroadcast`.

The Swift package contains a `BroadcastExtension/` folder next to its `Package.swift`. It is not a library product. Copy these files into the extension target:

- `SampleHandler.swift`
- `SampleUploader.swift`
- `SocketConnection.swift`
- `DarwinNotificationCenter.swift`
- `Atomic.swift`

Copy `Info.plist` keys and `ScreenBroadcastExtension.entitlements` into the extension target, then replace the placeholders. The extension's `Info.plist` uses `NSExtensionPointIdentifier` = `com.apple.broadcast-services-upload`, `RPBroadcastProcessMode` = `RPBroadcastProcessModeSampleBuffer`, and principal class `$(PRODUCT_MODULE_NAME).SampleHandler`.

## 2. App Group

Enable the App Groups capability on the app target and on the extension target. Use one group id, for example `group.com.example.myapp`.

Set that id in all of these:

- the app entitlements (`com.apple.security.application-groups`)
- the extension entitlements
- the extension Info.plist key `RTCAppGroupIdentifier` (the template ships `group.REPLACE_ME`)
- the app Info.plist key `RTCAppGroupIdentifier`

On the app target only, set `RTCScreenSharingExtension` to the extension bundle id.

Or set both in code and skip the two app Info.plist keys:

```swift
client.screenShareConfig = ScreenShareConfig(
    appGroupId: "group.com.example.myapp",
    extensionBundleId: "com.example.myapp.ScreenBroadcast"
)
```

`ScreenShareConfig.resolve` throws `.missingValues` when either string is empty, and `.missingInfoPlist` when both the property and the Info.plist keys are missing.

The socket file inside the App Group container is named `rtc_SSFD`. The copied `SampleHandler` already uses that name. Keep it.

## 3. Start

```swift
let track = try await client.startScreenShare()
```

`startScreenShare()` opens the socket and presents the system broadcast picker (`presentPicker` defaults to true). The returned track has no frames until the user starts the broadcast. Publishing starts when the first frame arrives. Calling it again while sharing returns the running track.

`startScreenShare(presentPicker: false)` opens the socket and leaves the picker to you. Present it with `presentBroadcastPicker()` or a `ScreenCapturePicker` in SwiftUI. Pass the extension bundle id, or rely on `RTCScreenSharingExtension`.

`isScreenSharing` is true while the SDK is capturing. `screenShareError` is the last failure (`DeviceError`). A missing App Group container surfaces as a screen-share failure.

An audio-only room throws `TrackTypeError` once the peer is connected.

## 4. Show it

Local: `client.roomState.localPeer?.screenShareVideoTrack?.videoTrack`.
Remote: `peer.screenShareVideoTrack?.videoTrack`.

Pass the track to `VideoView` with `mirror: false`.

## 5. Stop

Stop an active broadcast from the system UI. Call `presentBroadcastPicker()` again, or tap a `ScreenCapturePicker`. That opens the system Stop sheet. When the user stops the broadcast, the extension closes the socket and the SDK unpublishes the track.

`stopScreenShare()` unpublishes the track and closes the host socket. If the broadcast is still running, the extension then shows an error because the socket is gone. Prefer the picker for a user-facing stop.

`toggleScreenShare()` starts when sharing is off and stops when it is on. `leaveRoom()` ends screen share.

# Setup

The native iOS SDK is the Swift package `fishjam-ios-client`. Import the `FishjamClient` product. Minimum iOS 15.

## Swift Package Manager

In Xcode: File → Add Package Dependencies…

1. Paste `https://github.com/fishjam-cloud/fishjam-ios-client`.
2. Dependency rule: Up to Next Major Version, from the latest release.
3. Add the `FishjamClient` product to the app target.

In a `Package.swift`:

```swift
dependencies: [
    .package(url: "https://github.com/fishjam-cloud/fishjam-ios-client", from: "<version>"),
],
targets: [
    .target(
        name: "MyApp",
        dependencies: [
            .product(name: "FishjamClient", package: "fishjam-ios-client"),
        ]
    ),
]
```

The product you import is `FishjamClient`. The package name is `fishjam-ios-client`. `<version>` is the latest git tag on `https://github.com/fishjam-cloud/fishjam-ios-client`.

```swift
import FishjamClient
```

The package depends on `https://github.com/fishjam-cloud/webrtc`. Swift Package Manager fetches that for you. You do not add WebRTC yourself.

## CocoaPods

This SDK is published as that Swift package. Add the package in Xcode or in `Package.swift`. There is no `FishjamClient` pod.

## Info.plist privacy strings

The system rejects camera and microphone access when these keys are missing. Add them to the app target:

```xml
<key>NSCameraUsageDescription</key>
<string>The camera is used for the video call.</string>
<key>NSMicrophoneUsageDescription</key>
<string>The microphone is used for the call.</string>
```

Write the sentences your app actually shows. The keys themselves are required.

## Background modes

On the app target, add only the modes the app uses:

| Mode | Add it when |
|---|---|
| `audio` | The call should keep playing audio in the background, or you use Picture-in-Picture. PiP stops showing video in the background without it. |
| `voip` | You use CallKit. Also required to keep the camera capturing during Picture-in-Picture. |

```xml
<key>UIBackgroundModes</key>
<array>
    <string>audio</string>
    <string>voip</string>
</array>
```

Keeping the camera on during PiP also needs iOS 16 or later. On iOS 16 and 17 the app entitlement is `com.apple.developer.avfoundation.multitasking-camera-access`. Set `PipOptions.allowsCameraInBackground` to true. See `picture-in-picture.md`.

Screen sharing does not use these modes. It uses a Broadcast Upload Extension and an App Group. See `screen-sharing.md`.

## Screen-share Info.plist keys

When you add screen sharing, the app Info.plist also has:

```xml
<key>RTCAppGroupIdentifier</key>
<string>group.com.example.myapp</string>
<key>RTCScreenSharingExtension</key>
<string>com.example.myapp.ScreenBroadcast</string>
```

`RTCScreenSharingExtension` is the extension bundle id. The extension bundle id must start with the app bundle id. You can set the same two values in code with `client.screenShareConfig = ScreenShareConfig(appGroupId:extensionBundleId:)` instead of the plist. Empty strings throw `ScreenShareConfigError`.

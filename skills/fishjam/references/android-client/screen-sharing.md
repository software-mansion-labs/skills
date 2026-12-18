# Screen sharing (MediaProjection)

`startScreenShare()` shows the system screen-capture consent dialog, then returns the screen-share video track. The user must be in the app when that dialog opens. Call it from a button, not from a background callback.

## Before the first share

1. Declare `FishjamForegroundService` with `mediaProjection` in the app manifest (`setup.md`).
2. Start `ForegroundService` with `enableScreenSharing = true` (`foreground-service.md`).

`startScreenShare()` throws `IllegalStateException` with the message `Start ForegroundService with enableScreenSharing before screen sharing` when step 2 has not happened. Android 14 refuses the media-projection foreground-service type until the user has consented, so the SDK adds that type after consent. Start the service first anyway. Without the `mediaProjection` type, captured frames stay black.

```kotlin
client.foregroundServiceConfig = ForegroundServiceConfig(
    enableCamera = true,
    enableMicrophone = true,
    enableScreenSharing = true,
    notificationTitle = "Call in progress",
    notificationContent = "Tap to return to the call.",
)

lifecycleScope.launch {
    client.joinRoom(peerToken) // starts the service from foregroundServiceConfig
    val track = client.startScreenShare()
}
```

`joinRoom` starts the service only when `foregroundServiceConfig` is set. To start it yourself, call `ForegroundService.start(context, config)` before `startScreenShare()`. The same `enableScreenSharing = true` rule applies.

Or, while sharing is off, `toggleScreenShare()`.

`startScreenShare()` returns the running track when sharing is already on. The user refusing consent throws `SecurityException` and sets `screenShareError` to `DeviceError.NotAllowed`. `isScreenSharing` is a `StateFlow<Boolean>`.

An audio-only room throws `TrackTypeError` once the peer is connected.

## Show it

Local: `roomState.localPeer.screenShareVideoTrack.videoTrack`.
Remote: `peer.screenShareVideoTrack.videoTrack`.

Pass the track to `VideoView`. `mirror` stays false.

## Stop

```kotlin
client.stopScreenShare()
```

`stopScreenShare()` unpublishes the screen-share track and drops the media-projection service type. `leaveRoom()` also ends screen share. The camera and microphone stay on across `leaveRoom()`.

If the user stops the capture from the system UI, the SDK sets `isScreenSharing` to false and removes the track.

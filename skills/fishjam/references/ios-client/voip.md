# VoIP calls

`VoIP` rings an iOS call with PushKit and CallKit. It does not join the Fishjam room, and it does not tell the other phone that this phone hung up. The app joins with a peer token from its backend, publishes the microphone, and ends the call when the other peer leaves the room.

Leave `FishjamClient.callKitConfig` nil. `VoIP` starts and ends the CallKit session. Setting `callKitConfig` as well starts a second session. `callkit.md` is for a room the app joined on its own.

PushKit does not deliver to the Simulator. Use a device.

## Setup

Info.plist:

```xml
<key>UIBackgroundModes</key>
<array>
    <string>audio</string>
    <string>voip</string>
</array>
<key>NSUserActivityTypes</key>
<array>
    <string>INStartCallIntent</string>
    <string>INStartAudioCallIntent</string>
    <string>INStartVideoCallIntent</string>
</array>
```

The app target needs the Push Notifications capability. The entitlements file has `aps-environment` (`development` or `production`).

Call `VoIP.registerForVoIPPushes()` from `application(_:didFinishLaunchingWithOptions:)`, before the rest of the app is ready. A cold-start push has to report a CallKit call immediately. The call also turns on CallKit Recents. It is safe to call more than once.

Recents and Siri open the app with a user activity. Under the SwiftUI lifecycle, `application(_:continue:restorationHandler:)` is not called. Forward each activity type:

```swift
.onContinueUserActivity("INStartCallIntent") { activity in
    VoIP.handleContinueUserActivity(activity)
}
```

Do the same for `INStartAudioCallIntent` and `INStartVideoCallIntent`. A UIKit app implements `application(_:continue:restorationHandler:)` and calls `VoIP.handleContinueUserActivity`. A handled redial sets `VoIP.shared.pendingCallIntent` and emits `.callIntent`. Start a call to `intent.handle`, then `clearCallIntent()`. An intent that arrives during another call is ignored.

Listen to `VoIP.shared.events` while the app is running. Each access is a new stream, and events are not replayed.

## Push token

`VoIP.shared.token` and `.tokenUpdated` are the PushKit token as a hex string. Send it to your backend whenever it changes. Your backend stores it per user and later sends that device a PushKit VoIP push.

## Incoming push

The push dictionary:

| Key | Required | Meaning |
|---|---|---|
| `roomName` | yes | Fishjam room for this call. |
| `displayName` | no | Name in the CallKit UI. Default `Incoming call`. |
| `handle` | no | Stable id of the caller. Default is `displayName`. |
| `isVideo` | no | Boolean, number, or `"true"` / `"false"`. Default false. |
| `avatarUrl` | no | Present on the payload. CallKit does not show it by itself. |

A push with no `roomName` still reports a short CallKit call (`Incoming call` / `unknown`) so PushKit is satisfied, then that call ends. Every VoIP push must be reported to CallKit.

`callStatus` becomes `.incoming` while it rings.

## The SDK never joins

Drive joining from `callStatus`, not only from `.answered`. An answer that happens before the view subscribes is still visible on `callStatus`. `.answered` is not replayed.

| Status | What the app does |
|---|---|
| `.available` | No call. `stopMicrophone()` if it is on (`leaveRoom` leaves it on), then `leaveRoom()` if the client is connecting or connected. |
| `.incoming` | Ringing. Wait. |
| `.connecting` | Join now. Incoming: the user just answered. Outgoing: `startCall` just returned. |
| `.active` | `reportConnected()` has succeeded. |

`reportConnected()` must finish within 10 seconds of the user answering (`VoIPFulfillAnswerTimeout` in Info.plist, seconds). That window includes fetching the peer token and `joinRoom`. On failure call `reportConnectFailed()`.

Outgoing: `startCall` moves to `.connecting` before the other phone has joined. Join the room, then wait until `roomState.remotePeers` is not empty. If nobody joins, `endCall(reason: .missed)`. The system outgoing timeout is 60 seconds (`VoIPOutgoingCallTimeout`).

```swift
func placeCall(peerId: String, roomName: String, isVideo: Bool) async throws {
    try await VoIP.shared.startCall(to: peerId, roomName: roomName, isVideo: isVideo)
    // Ask your backend to send the VoIP push above to peerId.
    await connect(roomName: roomName, outgoing: true)
}

func onStatus(_ status: VoIPCallStatus) async {
    switch status {
    case .connecting:
        guard let call = VoIP.shared.currentCall, !call.isOutgoing else { return }
        await connect(roomName: call.roomName, outgoing: false)
    case .available:
        if client.isMicrophoneOn { try? await client.stopMicrophone() }
        if client.peerStatus == .connected || client.peerStatus == .connecting {
            client.leaveRoom()
        }
    default:
        break
    }
}

func connect(roomName: String, outgoing: Bool) async {
    do {
        let peerToken = try await backend.peerToken(roomName: roomName)
        try await client.joinRoom(peerToken: peerToken)
        if outgoing {
            let joined = await waitForRemotePeer(seconds: 60)
            if !joined {
                await VoIP.shared.endCall(reason: .missed)
                return
            }
        }
        // CallKit activates call audio inside reportConnected.
        // The microphone recorder stays stopped if it is created before that.
        await VoIP.shared.reportConnected()
        if client.queryMicrophonePermission() != .granted {
            _ = await client.requestMicrophonePermission()
        }
        if client.queryMicrophonePermission() == .granted, !client.isMicrophoneOn {
            try await client.startMicrophone()
        }
        if VoIP.shared.currentCall?.isVideo == true, !client.isCameraOn {
            try await client.startCamera()
        }
    } catch {
        await VoIP.shared.reportConnectFailed()
    }
}
```

`startCall` throws when CallKit refuses the outgoing call, and ends it with `.failed`.

Route audio after the microphone is started. CallKit starts on the earpiece. `overrideAudioOutput(.speaker)` or `showAudioRoutePicker()` are in `devices.md`.

## Hang up

`await VoIP.shared.endCall()` ends the CallKit call. Default reason is `.local`.

The other phone is not told. While status is `.active`, remember that a remote peer was in the room. When `remotePeers` becomes empty after that, `endCall(reason: .remote)`.

`.muteChanged(true)` means the system mute button is on: `stopMicrophone()`. `false`: `startMicrophone()`. Call `setMuted(_:)` when the app mutes, so the system button matches. `.heldChanged` is hold or resume. `setCallHeld(_:)` asks CallKit to hold. Stop sending media while held.

`.waitingCallDeclined` is a second incoming call that was declined because this phone was already in a call.

## Timeouts

Optional Info.plist numbers, in seconds. A missing or non-positive value keeps the default.

| Key | Default |
|---|---|
| `VoIPIncomingCallTimeout` | 45 |
| `VoIPOutgoingCallTimeout` | 60 |
| `VoIPFulfillAnswerTimeout` | 10 |

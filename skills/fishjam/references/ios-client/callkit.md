# CallKit

CallKit shows the Fishjam room as a system call and keeps call audio running in the background. The app Info.plist must include `audio` and `voip` in `UIBackgroundModes` (`setup.md`).

A call that rings from a PushKit push uses `voip.md`. Leave `callKitConfig` nil in that case. `VoIP` owns the CallKit session, and setting `callKitConfig` as well starts a second one.

In the background, iOS pauses the camera, so a video call sends audio only. The camera keeps running only in Picture-in-Picture (`picture-in-picture.md`). On iOS 16 and 17 that also needs the entitlement `com.apple.developer.avfoundation.multitasking-camera-access`.

The CallKit audio session does not activate on the Simulator. Test a CallKit call on a device.

## A call the app starts

Set `callKitConfig` before `joinRoom`. The client starts a CallKit session when the peer connects and ends it when the room ends. Reconnecting keeps the session.

```swift
client.callKitConfig = CallKitConfig(
    displayName: "Ada",
    handle: userId, // stable id of the other party; defaults to displayName
    isVideo: true,
    isDialing: false
)
try await client.joinRoom(peerToken: peerToken)
```

`displayName` must be non-empty. An empty name throws `CallKitError.emptyDisplayName`.

`isDialing: true` means the call is ringing the other side. Call `CallKit.shared.reportOutgoingCallConnected()` once the other peer has joined. With `isDialing: false`, CallKit reports the call as connected right away.

A video call that is still on the earpiece moves to the speaker. A headset or Bluetooth route stays.

To drive CallKit yourself, leave `callKitConfig` nil and call `CallKit.shared.startSession(config)` after the peer is connected and `endSession()` after `leaveRoom()`.

## System UI events

`CallKit.shared.events` is an `AsyncStream<CallKitEvent>`.

| Event | What the app does |
|---|---|
| `.started` | CallKit accepted the call. |
| `.answered(requestId:)` | The user answered an incoming call. Call `fulfillIncomingCallConnected(requestId)` once media is live, within 10 seconds. |
| `.ended(reason)` | The call ended. `.local` is the user tapping End in the system UI. Also `.rejected`, `.missed`, `.remote`, `.answeredElsewhere`, `.failed`. Leave the Fishjam room on `.local`. |
| `.failed(message:)` | CallKit refused to start the call. |
| `.muted(Bool)` | The user muted in the system UI. `true` means muted: `stopMicrophone()`. `false`: `startMicrophone()`. |
| `.held(Bool)` | The call was held or resumed, for example by a phone call. Stop or resume local media to match. |

`CallEndedReason` values: `.local`, `.rejected`, `.missed`, `.remote`, `.answeredElsewhere`, `.failed`.

## Incoming call

`CallKit.shared.reportIncomingCall(displayName:handle:isVideo:)` reports an incoming call. Call it for every VoIP push. PushKit requires a report for each push.

The return value is `IncomingCallSlot`:

| Slot | Meaning |
|---|---|
| `.current` | No call yet. This is the call the app tracks. |
| `.waiting` | Another call is already answered. This one rings as a waiting call. |
| `.rejected` | No slot left. The SDK reports it to CallKit and ends it. |

When the user answers, `.answered(requestId:)` arrives. Join the room, start media, then `CallKit.shared.fulfillIncomingCallConnected(requestId)`. The default deadline is 10 seconds. `enableCallsInRecents()` turns on Recents entries. Call it once when you register for VoIP pushes.

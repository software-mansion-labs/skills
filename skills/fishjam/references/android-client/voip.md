# VoIP calls

`io.fishjam:android-client-voip` rings an Android call with Firebase Cloud Messaging and Telecom. It does not join the Fishjam room, and it does not tell the other phone that this phone hung up. The app joins with a peer token from its backend, publishes the microphone, and ends the call when the other peer leaves the room.

Use the same `<version>` as `io.fishjam:android-client`. The VoIP artifact already depends on `io.fishjam:android-client`.

```kotlin
implementation("io.fishjam:android-client-voip:<version>")
```

Leave `FishjamClient.foregroundServiceConfig` unset. This artifact runs `VoIPCallService` (`foregroundServiceType="phoneCall"`). The media foreground service in `foreground-service.md` is a different service.

Telecom ringing needs Android 8 (API 26). On API 24 and 25 a push only updates `VoIP.callStatus`. It does not show the system call UI.

## Setup

1. Add `google-services.json` and apply the Google services Gradle plugin. `VoIP.attach` logs `Firebase is not initialized` when that file is missing.
2. Call `VoIP.attach(context)` once, from `Application.onCreate` or the main activity, before `startCall`.
3. Collect `VoIP.events` for as long as the process should handle calls. Events are not replayed.

The AAR merges:

- `MANAGE_OWN_CALLS`, `USE_FULL_SCREEN_INTENT`, `VIBRATE`, `FOREGROUND_SERVICE_PHONE_CALL`
- `VoIPMessagingService` (the FCM service)
- `VoIPCallService`
- `IncomingCallActivity` (full-screen incoming UI, shown over the lock screen)
- `firebase_messaging_installation_id_enabled` = true

That flag makes the Firebase installation id the push token and disables `FirebaseMessaging.getToken()`. Read `VoIP.token` instead.

Android delivers every FCM message to one messaging service. `VoIPMessagingService` consumes Fishjam VoIP pushes and forwards everything else. If the app already has a `FirebaseMessagingService`, name it in the app manifest:

```xml
<meta-data
    android:name="VoIPFallbackMessagingService"
    android:value="com.example.myapp.MyMessagingService" />
```

`MyMessagingService` extends `FirebaseMessagingService`. Non-VoIP messages and later token callbacks are forwarded to it.

To own the service yourself, remove `io.fishjam.android.client.voip.VoIPMessagingService` with `tools:node="remove"` and call `VoIPMessagingService.handleVoIPMessage(context, data)` and `VoIPMessagingService.handleNewToken(token)` from the app's service.

## Push token

`VoIP.token` and `VoIPEvent.TokenUpdated` are the Firebase installation id. Send it to your backend whenever it changes. Your backend stores it per user and later addresses the FCM data message to that id.

## Incoming push

Your backend sends a **high-priority data message** (not a notification message). A notification message does not run `onMessageReceived` when the app is backgrounded or killed.

| Key | Required | Meaning |
|---|---|---|
| `fishjam` | yes | The string `voip-incoming`. Any other value is not a Fishjam call and is forwarded to the fallback service. |
| `roomName` | yes | Fishjam room for this call. A push without it is dropped. |
| `displayName` | no | Name in the system UI. Default `Incoming call`. |
| `handle` | no | Stable id of the caller. Default is `displayName`. |
| `isVideo` | no | `true` or `false`. Default false. |
| `avatarUrl` | no | Image URL for the incoming UI. |

`VoIP.callStatus` becomes `Incoming` while it rings. The user answers in the system UI, or the app calls `VoIP.answer()` / `VoIP.decline()` (API 26+).

## The SDK never joins

Watch `VoIP.callStatus`, not only `VoIP.events`. An answer that happens before the screen starts collecting events is still visible on the status flow. `Answered` is not replayed.

| Status | What the app does |
|---|---|
| `Available` | No call. Stop the microphone if it is on (`leaveRoom` leaves it on), then `leaveRoom()` if the client is connecting or connected. |
| `Incoming` | Ringing. Wait. |
| `Connecting` | Join now. Incoming: the user just answered. Outgoing: `startCall` just ran. |
| `Active` | `reportConnected()` has succeeded. Media should already be publishing. |

`reportConnected()` must run within 10 seconds of the user answering (manifest meta-data `VoIPFulfillAnswerTimeout`, in seconds). That window includes fetching the peer token and `joinRoom`. On failure call `reportConnectFailed()`.

Outgoing calls are different. `startCall` moves to `Connecting` before the other phone has joined. Join the room, then wait until `roomState.remotePeers` is not empty. If nobody joins, `endCall(CallEndedReason.Missed)`. The system outgoing timeout is 60 seconds (`VoIPOutgoingCallTimeout`).

```kotlin
fun placeCall(peerId: String, roomName: String, isVideo: Boolean) {
    VoIP.startCall(peerId, roomName, isVideo)
    // Ask your backend to send the data message above to peerId.
    lifecycleScope.launch { connect(client, roomName, outgoing = true) }
}

suspend fun onStatus(client: FishjamClient, status: VoIPCallStatus) {
    when (status) {
        VoIPCallStatus.Connecting -> {
            val call = VoIP.currentCall.value ?: return
            if (!call.isOutgoing) connect(client, call.roomName, outgoing = false)
        }
        VoIPCallStatus.Available -> {
            if (client.isMicrophoneOn.value) client.stopMicrophone()
            val peer = client.peerStatus.value
            if (peer == PeerStatus.Connected || peer == PeerStatus.Connecting) client.leaveRoom()
        }
        else -> Unit
    }
}

suspend fun connect(client: FishjamClient, roomName: String, outgoing: Boolean) {
    try {
        val peerToken = backend.peerToken(roomName)
        client.joinRoom(peerToken)
        if (outgoing) {
            val joined = withTimeoutOrNull(60_000) {
                client.roomState.first { it.remotePeers.isNotEmpty() }
            }
            if (joined == null) {
                VoIP.endCall(CallEndedReason.Missed)
                return
            }
        }
        if (client.queryMicrophonePermission() != PermissionStatus.Granted) {
            client.requestMicrophonePermission()
        }
        if (!client.isMicrophoneOn.value) client.startMicrophone()
        val call = VoIP.currentCall.value
        if (call?.isVideo == true && !client.isCameraOn.value) client.startCamera()
        VoIP.reportConnected()
    } catch (error: Exception) {
        VoIP.reportConnectFailed()
    }
}
```

Start the microphone before `reportConnected()`. `selectAudioOutput` during this call uses Telecom endpoint ids. See `devices.md`.

## Hang up

`VoIP.endCall()` ends the Telecom call. Default reason is `Local`.

The other phone is not told. While status is `Active`, remember that a remote peer was in the room. When `remotePeers` becomes empty after that, call `VoIP.endCall(CallEndedReason.Remote)`.

`MuteChanged` is the system mute button. `muted == true` means stop the microphone. `false` means start it again. `setCallHeld(onHold)` asks Telecom to hold or resume. `HeldChanged` is the result. Stop sending media while held.

`WaitingCallDeclined` is a second incoming call that was declined because this phone was already in a call.

## Timeouts

Optional `<meta-data>` on `<application>`, integer seconds. `0` or a missing key keeps the default.

| Name | Default |
|---|---|
| `VoIPIncomingCallTimeout` | 45 |
| `VoIPOutgoingCallTimeout` | 60 |
| `VoIPFulfillAnswerTimeout` | 10 |

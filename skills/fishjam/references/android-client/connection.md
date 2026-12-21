# Connection

`FishjamClient` connects to one room, publishes local media, and exposes the room.

```kotlin
val client = FishjamClient(
    context = context,
    fishjamId = fishjamId,
    debug = BuildConfig.DEBUG,
    reconnect = ReconnectConfig(),
)
```

`fishjamId` is the Fishjam ID from the dashboard (the same value the other Fishjam clients take). `debug = true` turns on SDK logs.

Reconnection is on by default. `ReconnectConfig` fields: `enabled`, `maxAttempts` (3), `initialDelayMs` (500), `delayMs` (500), `addTracksOnReconnect` (true), `offlineTimeoutMs` (60 seconds). Every field has a default.

## Peer token

`joinRoom` takes a peer token minted by your backend. The management token never ships in the app. A peer token lasts 24 hours from creation. Refresh it on the backend when the peer still has to connect, or has to connect again after that.

```kotlin
lifecycleScope.launch {
    val peerToken = backend.peerToken(roomName)
    client.joinRoom(
        peerToken = peerToken,
        peerMetadata = buildJsonObject { put("displayName", "Ada") },
    )
}
```

`joinRoom` returns when the server accepts the peer. It throws `JoinRoomException`. Read `authReason` (`AuthErrorReason`: missing token, invalid token, expired token, room not found, peer not found) and `joinReason` (`JoinErrorReason`: reached peers limit, room not found, node not found, invalid SDK version, socket closed).

`peerMetadata` is a `JsonObject` the other peers can read. `updatePeerMetadata` replaces it during the call.

## Status

Collect these `StateFlow`s on the main thread. `FishjamClient` updates them there.

| Flow | Values |
|---|---|
| `peerStatus` | `Idle`, `Connecting`, `Connected`, `Error` |
| `reconnectionStatus` | `Idle`, `Reconnecting`, `Error` |
| `roomState` | Local peer and remote peers. See `peers-and-video.md`. |

`PeerStatus.Error` carries `message`, `authReason`, and `joinReason`.

`events` is a `SharedFlow<FishjamEvent>`. A collector sees events from the moment it collects. The buffer keeps the newest 1024 events. Use `roomState` to draw the UI. Use `events` when you need the transition (joined, peer left, track ready, auth failed).

Connection events: `ConnectionStarted`, `AuthSuccess`, `AuthError`, `Joined`, `JoinError`, `ConnectionError`, `Disconnected`. Reconnection: `ReconnectionStarted`, `Reconnected`, `ReconnectionRetriesLimitReached`. `Disconnected` is not sent while a reconnect is still running. `Joined` is sent again after a successful reconnect.

## Leave and close

```kotlin
client.leaveRoom()
client.close()
```

`leaveRoom()` drops the room connection. The camera and microphone stay on and publish again on the next `joinRoom`. Screen share ends. Custom sources stay set and publish again on the next join.

`close()` releases the camera, the peer connection, and the foreground service this client started. Call it when the app is finished with this room. Do not use the client after `close()`.

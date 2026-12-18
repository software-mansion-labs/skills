# Connection

`FishjamClient` connects to one room, publishes local media, and exposes the room. It is an `ObservableObject`. Own it with `@StateObject` in SwiftUI.

```swift
let client = FishjamClient(
    fishjamId: fishjamId,
    debug: false,
    reconnect: ReconnectConfig()
)
```

`fishjamId` is the Fishjam ID from the dashboard (the same value the other Fishjam clients take). `debug: true` turns on SDK logs.

Reconnection is on by default. `ReconnectConfig` fields: `enabled`, `maxAttempts` (3), `initialDelay` (0.5 seconds), `delay` (0.5 seconds), `addTracksOnReconnect` (true), `offlineTimeout` (60 seconds). Every field has a default.

## Peer token

`joinRoom` takes a peer token minted by your backend. The management token never ships in the app. A peer token lasts 24 hours from creation. Refresh it on the backend when the peer still has to connect, or has to connect again after that.

```swift
try await client.joinRoom(
    peerToken: peerToken,
    peerMetadata: ["displayName": .string("Ada")]
)
```

`peerMetadata` is `[String: JSONValue]`. Cases are `.null`, `.bool`, `.number`, `.string`, `.array`, `.object`.

`joinRoom` returns when the server accepts the peer. It throws `JoinRoomError`. Read `message`, `authReason` (`.missingToken`, `.invalidToken`, `.expiredToken`, `.roomNotFound`, `.peerNotFound`), and `joinReason` (`.reachedPeersLimit`, `.roomNotFound`, `.nodeNotFound`, `.invalidSdkVersion`, `.socketClosed`).

`updatePeerMetadata` replaces the metadata during the call. Other peers get an update when it changed.

## Status

These are `@Published`. Observe them on the main thread.

| Property | Values |
|---|---|
| `peerStatus` | `.idle`, `.connecting`, `.connected`, `.error(ConnectionFailure)` |
| `reconnectionStatus` | `.idle`, `.reconnecting`, `.error` |
| `roomState` | Local peer and remote peers. See `peers-and-video.md`. |

`ConnectionFailure` has `message`, `authReason`, and `joinReason`. `peerStatus.failure` is that struct, or nil.

`events` is an `AsyncStream<FishjamEvent>`. Each read of `events` is a new stream that starts at the next event and finishes when the client is released. The stream keeps the newest 1024 events. Use `roomState` to draw the UI. Use `events` when you need the transition.

Connection events: `.connectionStarted`, `.authSuccess`, `.authError`, `.joined`, `.joinError`, `.connectionError`, `.disconnected`. Reconnection: `.reconnectionStarted`, `.reconnected`, `.reconnectionRetriesLimitReached`. `.disconnected` is not sent while a reconnect is still running. `.joined` is sent again after a successful reconnect.

## Leave

```swift
client.leaveRoom()
```

`leaveRoom()` is synchronous and hops to the main queue. It drops the room connection. The camera and microphone stay on and publish again on the next `joinRoom`. Screen share ends. Custom sources stay set and publish again on the next join.

The client closes the peer connection, the camera, and a CallKit session it started when it is deallocated. Keep the client alive for the whole call.

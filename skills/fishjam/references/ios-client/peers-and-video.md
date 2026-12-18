# Peers, tracks, and video

Read the room from `client.roomState`. `FishjamClient` is an `ObservableObject` and `roomState` is `@Published`.

```swift
public struct RoomState {
    public var localPeer: PeerWithTracks?
    public var remotePeers: [PeerWithTracks]
}
```

Before `joinRoom` and after `leaveRoom` there are no remote peers. `localPeer` is the camera preview while the camera is on, otherwise nil. `RoomState.empty` is the starting value.

## `PeerWithTracks`

| Field | Meaning |
|---|---|
| `id` | Peer id. Empty on the local preview before join. |
| `metadata` | `Metadata.peer` (set by that peer) and `Metadata.server` (set by the server). Both are `JSONValue`. |
| `tracks` | Every track. |
| `cameraTrack` | Track whose metadata type is `camera`. |
| `microphoneTrack` | Type `microphone`. |
| `screenShareVideoTrack` | Type `screenShareVideo`. |
| `screenShareAudioTrack` | Type `screenShareAudio`. |
| `customVideoTracks` / `customAudioTracks` | Types `customVideo` and `customAudio`. |

## `Track`

`VideoTrack` is `RTCVideoTrack`. `AudioTrack` is `RTCAudioTrack`.

| Field | Meaning |
|---|---|
| `trackId` | Stable id. Switching cameras keeps the same id (`.localTrackReplaced`). |
| `metadata.type` | `camera`, `microphone`, `screenShareVideo`, `screenShareAudio`, `customVideo`, `customAudio`. |
| `metadata.paused` | The publisher muted this track. A paused camera is not sending frames. |
| `metadata.displayName` | Optional name from the publisher. |
| `videoTrack` | Set once this device can show it. Nil until `.trackReady`. |
| `audioTrack` | Set once it can play. Remote audio plays through the connection. There is no view for it. |
| `vadStatus` | `.speech` or `.silence` on the microphone track. |
| `encoding` | Simulcast layer in use, or nil. |

`client.voiceActivity` is `[peerId: Bool]`. Remote peers follow the server. The local peer follows the microphone.

`.trackAdded` means the track exists and its media is not ready. Render `videoTrack` when it is non-nil, which arrives with `.trackReady`.

## `VideoView`

SwiftUI. Pass a `VideoTrack`.

```swift
struct RemoteCameras: View {
    @ObservedObject var client: FishjamClient

    var body: some View {
        ForEach(client.roomState.remotePeers, id: \.id) { peer in
            if let track = peer.cameraTrack?.videoTrack {
                VideoView(track: track, objectFit: .cover)
                    .aspectRatio(16 / 9, contentMode: .fit)
            }
        }
    }
}
```

```swift
struct LocalPreview: View {
    @ObservedObject var client: FishjamClient

    var body: some View {
        if let track = client.roomState.localPeer?.cameraTrack?.videoTrack {
            VideoView(track: track, mirror: client.currentCamera?.front == true)
        }
    }
}
```

`mirror` flips horizontally. Use it for the front camera. `.cover` fills the space. `.contain` shows the whole frame.

Show `roomState.localPeer?.cameraTrack` for the local preview. `startCamera()` returns the raw camera track. After a camera-track middleware, the raw track is not what the room publishes.

Screen share video is `screenShareVideoTrack?.videoTrack`, same `VideoView`, `mirror: false`.

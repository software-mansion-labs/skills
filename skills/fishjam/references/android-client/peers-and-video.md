# Peers, tracks, and video

Read the room from `client.roomState` (`StateFlow<RoomState>`).

```kotlin
data class RoomState(
    val localPeer: PeerWithTracks?,
    val remotePeers: List<PeerWithTracks>,
)
```

Before `joinRoom` and after `leaveRoom` there are no remote peers. `localPeer` is the camera preview while the camera is on, otherwise null.

## `PeerWithTracks`

| Field | Meaning |
|---|---|
| `id` | Peer id. Empty on the local preview before join. |
| `metadata` | `Metadata.peer` (set by that peer) and `Metadata.server` (set by the server). |
| `tracks` | Every track. |
| `cameraTrack` | Track whose metadata type is `camera`. |
| `microphoneTrack` | Type `microphone`. |
| `screenShareVideoTrack` | Type `screenShareVideo`. |
| `screenShareAudioTrack` | Type `screenShareAudio`. |
| `customVideoTracks` / `customAudioTracks` | Types `customVideo` and `customAudio`. |

## `Track`

| Field | Meaning |
|---|---|
| `trackId` | Stable id. Switching cameras keeps the same id (`LocalTrackReplaced`). |
| `metadata.type` | `camera`, `microphone`, `screenShareVideo`, `screenShareAudio`, `customVideo`, `customAudio`. |
| `metadata.paused` | The publisher muted this track. A paused camera is not sending frames. |
| `metadata.displayName` | Optional name from the publisher. |
| `videoTrack` | `org.webrtc.VideoTrack` once this device can show it. Null until `TrackReady`. |
| `audioTrack` | `org.webrtc.AudioTrack` once it can play. Remote audio plays through the connection. There is no view for it. |
| `vadStatus` | `Speech` or `Silence` on the microphone track. |
| `encoding` | Simulcast layer in use, or null. |

`client.voiceActivity` is `Map<peerId, Boolean>`. Remote peers follow the server. The local peer follows the microphone only after `startLocalVoiceActivity()`.

`TrackAdded` means the track exists and its media is not ready. Render `videoTrack` when it is non-null, which arrives with `TrackReady`.

## `VideoView`

Compose only. The SDK does not publish a `View` subclass for video.

```kotlin
@Composable
fun RemoteCameras(client: FishjamClient) {
    val room by client.roomState.collectAsState()
    Column {
        room.remotePeers.forEach { peer ->
            val track = peer.cameraTrack?.videoTrack ?: return@forEach
            VideoView(
                track = track,
                modifier = Modifier.fillMaxWidth().aspectRatio(16f / 9f),
                objectFit = ObjectFit.Cover,
            )
        }
    }
}
```

```kotlin
@Composable
fun LocalPreview(client: FishjamClient) {
    val room by client.roomState.collectAsState()
    val camera by client.currentCamera.collectAsState()
    val track = room.localPeer?.cameraTrack?.videoTrack ?: return
    VideoView(track = track, mirror = camera?.front == true)
}
```

`mirror` flips horizontally. Use it for the front camera. `ObjectFit.Cover` fills the space. `ObjectFit.Contain` shows the whole frame. `contentDescription` is what accessibility services read. A Compose `semantics` modifier on `VideoView` does not reach the native video surface.

Show `roomState.localPeer.cameraTrack` for the local preview. `startCamera()` returns the raw camera track. After `setCameraTrackMiddleware`, the raw track is not what the room publishes.

Screen share video is `screenShareVideoTrack.videoTrack`, same `VideoView`, `mirror = false`.

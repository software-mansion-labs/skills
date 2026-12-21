# Picture-in-Picture

`PictureInPictureController` draws the call into the system Picture-in-Picture window. The activity looks the same until PiP starts. PiP needs Android 8 (API 26). Create and `close()` the controller on the main thread.

## Activity

On the call activity:

```xml
<activity
    android:name=".CallActivity"
    android:supportsPictureInPicture="true"
    android:configChanges="screenSize|smallestScreenSize|screenLayout|orientation" />
```

`configChanges` keeps Android from recreating the activity when it enters PiP. The activity must be a `ComponentActivity` (an `AppCompatActivity` or `ComponentActivity` is).

## Controller

```kotlin
val pip = PictureInPictureController(
    activity = this,
    client = client,
    options = PipOptions(),
)

pip.startPIP()
pip.stopPIP()
pip.close()
```

`PipOptions`:

| Field | Default | Role |
|---|---|---|
| `enabled` | true | Turn PiP off with false. |
| `startAutomatically` | true | Enter PiP when the user leaves the app, while connected or reconnecting. Android 12 and above. Home outside a call does not open PiP. |
| `stopAutomatically` | true | Present for parity with iOS. Android always ends PiP when the user returns to the app. |
| `allowsCameraInBackground` | false | Present for parity with iOS. Android keeps the camera running while the foreground service runs. |
| `placeholderText` | `No video` | Shown when a tile has no video. |
| `tiles` | local camera, then active speaker | Left to right. |

Default tiles: the local camera on the left (mirrored) and the active speaker on the right. The active speaker is the remote peer speaking now, else the last speaker still in the room, else the first remote peer with camera video. A paused camera shows the placeholder.

Built-in tiles: `PipTile.LocalCamera`, `PipTile.LocalScreenShare`, `PipTile.ActiveSpeaker`, `PipTile.ActiveSpeakerScreenShare`, `PipTile.peerCamera(peerId)`.

```kotlin
PipOptions(
    tiles = listOf(PipTile.LocalCamera, PipTile.ActiveSpeakerScreenShare),
)
```

`isActive` is a `StateFlow<Boolean>`. `stopPIP()` brings the activity back to full screen. Android has no API that exits PiP in place. `close()` turns auto-enter off and removes the listener. Call it from `onDestroy`.

Background camera and microphone still need `foreground-service.md`. PiP does not replace that service.

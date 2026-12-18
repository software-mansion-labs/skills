# Picture-in-Picture

`PictureInPictureController` draws the call into the system Picture-in-Picture window. The app looks the same until PiP starts. PiP starts from a view that stays on screen and has `.pictureInPictureSource(controller)`.

Add `audio` to `UIBackgroundModes` so PiP keeps showing video in the background (`setup.md`).

## Controller

```swift
let pip = PictureInPictureController(client: client, options: PipOptions())

var body: some View {
    LocalPreview(client: client)
        .pictureInPictureSource(pip)
}
```

Put `.pictureInPictureSource` on a view that stays on screen during the call, such as the local camera tile.

```swift
pip.startPIP()
pip.stopPIP()
```

`startPIP()` no-ops until Picture-in-Picture is possible. `isActive` is published.

`PipOptions`:

| Field | Default | Role |
|---|---|---|
| `enabled` | true | Turn PiP off with false. |
| `startAutomatically` | true | Start PiP when the app goes to the background, while connected or reconnecting. Home outside a call does not open PiP. |
| `stopAutomatically` | true | Stop PiP when the app returns to the foreground. |
| `allowsCameraInBackground` | false | Keep the camera capturing during PiP. |
| `placeholderText` | `No video` | Shown when a tile has no video. |
| `tiles` | local camera, then active speaker | Left to right. |

Default tiles: the local camera on the left (mirrored) and the active speaker on the right. The active speaker is the remote peer speaking now, else the last speaker still in the room, else the first remote peer with camera video. A paused camera shows the placeholder.

Built-in tiles: `PipTile.localCamera`, `PipTile.localScreenShare`, `PipTile.activeSpeaker`, `PipTile.activeSpeakerScreenShare`, `PipTile.peerCamera(_:)`.

## Camera while in PiP

`allowsCameraInBackground: true` keeps the camera capturing. Requirements:

- iOS 16 or later
- `voip` in `UIBackgroundModes`
- on iOS 16 and 17, the entitlement `com.apple.developer.avfoundation.multitasking-camera-access`

Without that, iOS pauses the camera in the background and the outgoing video stops. Incoming video in the PiP window still needs the `audio` background mode.

CallKit does not by itself keep the camera running. Pair it with this flag when a video call should keep sending the camera from the PiP window.

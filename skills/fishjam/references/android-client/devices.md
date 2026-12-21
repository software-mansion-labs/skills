# Camera, microphone, and audio routing

Ask for permission, then start the device. `initializeDevices()` does both for the camera and the microphone in one call.

## Permissions

```kotlin
val status = client.requestCameraPermission()
// requestMicrophonePermission() for the microphone
```

`PermissionStatus`:

| Value | Meaning |
|---|---|
| `Granted` | The user allowed it. |
| `Denied` | The user denied it and the system will not ask again. Send them to the app's system settings. |
| `Prompt` | Not asked yet, or the system will ask again. |

`queryCameraPermission()` and `queryMicrophonePermission()` do not show a dialog.

`cameraDevices()` needs the camera permission first. Each `CameraDevice` has `deviceId`, `label`, and `front`.

## Start and stop

```kotlin
val result = client.initializeDevices(enableVideo = true, enableAudio = true)
```

`InitializeDevicesResult.status`:

| Status | Meaning |
|---|---|
| `Initialized` | Every requested device started. `errors` is null. |
| `InitializedWithErrors` | One device started and the other failed. |
| `Failed` | Every requested device failed. |
| `AlreadyInitialized` | This client already finished `initializeDevices`. The call does not start devices again. |

`errors.video` and `errors.audio` are `DeviceError.NotAllowed`, `NotFound`, or `Unknown`, or null when that device started or was not requested.

One device at a time:

```kotlin
val video: VideoTrack = client.startCamera()
client.stopCamera()
client.toggleCamera()

val audio: AudioTrack = client.startMicrophone()
client.stopMicrophone()
client.toggleMicrophone()
```

`startCamera()` and `startMicrophone()` return the running track when that device is already on. `stopCamera()` and `stopMicrophone()` leave the published track in the room, paused, until the next start. `isCameraOn`, `isMicrophoneOn`, `cameraDeviceError`, and `microphoneDeviceError` are `StateFlow`s. A successful start clears the error.

`selectCamera(deviceId)` uses an id from `cameraDevices()`. An open camera keeps the same video track, so the published track id stays. When the camera is off, the next `startCamera()` opens that device. A missing id throws.

`startCamera()` throws `TrackTypeError` when the peer is connected to an audio-only room.

`setCameraTrackMiddleware` replaces the camera track before it is published. `startCamera()` still returns the raw track. Preview `roomState.localPeer.cameraTrack` to show the published picture. Pass null to remove the middleware.

`startLocalVoiceActivity()` polls the local microphone for speaking. Remote speaking state does not need it. `stopLocalVoiceActivity()` reports silence once.

## Audio routing

The client lists outputs and switches them. It puts the audio session in communication mode while `peerStatus` is `Connected`. A reconnect keeps that mode.

```kotlin
val outputs by client.availableAudioOutputs.collectAsState()
val current by client.currentAudioOutput.collectAsState()

client.selectAudioOutput(outputs.first { it.type == AudioDeviceType.Speaker }.id)
```

`selectAudioOutput(deviceId)` completes when the system reports that device as current. `deviceId` comes from `availableAudioOutputs`. `AudioDevice.type` is `Earpiece`, `Speaker`, `Bluetooth`, `WiredHeadset`, `Usb`, `Hdmi`, `AirPlay`, `CarAudio`, `HearingAid`, `LineOut`, or `Unknown`. `name` is the label to show.

It throws `AudioOutputException`:

| `code` | What to do |
|---|---|
| `Select` | The id is wrong, the device is gone, or `AudioManager` failed. |
| `Superseded` | A newer `selectAudioOutput` replaced this one. Ignore it. |
| `Timeout` | The route was not confirmed within 3000 ms. |
| `Cancelled` | Observing stopped before the route changed. |

During a VoIP call from `io.fishjam:android-client-voip`, Telecom owns the route. The listed ids are Telecom endpoints, and `selectAudioOutput` sends the request to Telecom.

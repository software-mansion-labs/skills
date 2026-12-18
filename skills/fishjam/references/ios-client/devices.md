# Camera, microphone, and audio routing

Add `NSCameraUsageDescription` and `NSMicrophoneUsageDescription` before the first prompt (`setup.md`). Then ask for permission and start the device. `initializeDevices()` does both for the camera and the microphone in one call.

## Permissions

```swift
let status = await client.requestCameraPermission()
// requestMicrophonePermission() for the microphone
```

`PermissionStatus`:

| Value | Meaning |
|---|---|
| `.granted` | The user allowed it. |
| `.denied` | The user denied it, or the system restricted it. Send them to the app's Settings page. |
| `.prompt` | Not asked yet, or the system will ask again. |

`queryCameraPermission()` and `queryMicrophonePermission()` do not show a dialog.

`cameraDevices()` needs the camera permission first. Each `CameraDevice` has `deviceId`, `label`, and `front`.

## Start and stop

```swift
let result = await client.initializeDevices(enableVideo: true, enableAudio: true)
```

`InitializeDevicesResult.status`:

| Status | Meaning |
|---|---|
| `.initialized` | Every requested device started. `errors` is nil. |
| `.initializedWithErrors` | One device started and the other failed. |
| `.failed` | Every requested device failed. |
| `.alreadyInitialized` | This client already finished `initializeDevices`. The call does not start devices again. |

`errors?.video` and `errors?.audio` are `.notAllowed`, `.notFound`, or `.unknown`, or nil when that device started or was not requested.

One device at a time:

```swift
let video = try await client.startCamera()
try await client.stopCamera()
try await client.toggleCamera()

let audio = try await client.startMicrophone()
try await client.stopMicrophone()
try await client.toggleMicrophone()
```

`startCamera()` and `startMicrophone()` return the running track when that device is already on. `stopCamera()` and `stopMicrophone()` leave the published track in the room, paused, until the next start.

`isCameraOn`, `isMicrophoneOn`, `currentCamera`, `cameraDeviceError`, `microphoneDeviceError` update the `ObservableObject`. A successful start clears the error.

`selectCamera(deviceId:)` uses an id from `cameraDevices()`. An open camera keeps the same video track, so the published track id stays. When the camera is off, the next `startCamera()` opens that device. A missing id throws.

`startCamera()` throws `TrackTypeError` when the peer is connected to an audio-only room.

## Audio routing

While the peer is connected, call audio uses the communication route. Playback starts on the earpiece. A headset or Bluetooth route stays when it is already connected.

Force the built-in speaker, or return to the earpiece:

```swift
try client.overrideAudioOutput(.speaker)
try client.overrideAudioOutput(.none) // earpiece
```

`.none` is the earpiece, which is the default route. A failure throws `AudioOutputException` with `code == .override`.

A specific Bluetooth or AirPlay device is chosen with the system picker:

```swift
client.showAudioRoutePicker()
```

`currentAudioOutput` is the route in use. `availableAudioOutputs` is the list to display. Passing an id from that list does not switch Bluetooth or AirPlay. `showAudioRoutePicker()` does.

`AudioDevice.type` is `.earpiece`, `.speaker`, `.bluetooth`, `.wiredHeadset`, `.usb`, `.hdmi`, `.airplay`, `.carAudio`, `.hearingAid`, `.lineOut`, or `.unknown`.

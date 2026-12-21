# Foreground service

Android suspends the camera, microphone, and screen capture when the app is backgrounded unless a foreground service is running. `FishjamForegroundService` is that service. The app declares it. See the manifest block in `setup.md`.

## Let the client own it

Set `foregroundServiceConfig` before `joinRoom`. `joinRoom` starts the service while the activity is still visible. The client stops it when neither a room nor a livestream is active, and in `close()`. A reconnect does not start it again.

```kotlin
client.foregroundServiceConfig = ForegroundServiceConfig(
    enableCamera = true,
    enableMicrophone = true,
    enableScreenSharing = true,
)
```

Leave `foregroundServiceConfig` unset for a VoIP call from `io.fishjam:android-client-voip`. That call runs its own phone-call service. See `voip.md`.

## Start it yourself

```kotlin
ForegroundService.start(
    context,
    ForegroundServiceConfig(
        enableCamera = true,
        enableMicrophone = true,
        enableScreenSharing = false,
        channelId = "com.example.myapp.call",
        channelName = "Calls",
        notificationTitle = "Call in progress",
        notificationContent = "Tap to return to the call.",
        statusBarIcon = R.drawable.ic_call,
        importance = ForegroundServiceImportance.Low,
        onlyAlertOnce = true,
    ),
)

ForegroundService.stop(context)
```

`start` replaces the config when the service is already running. The service type is the subset of camera, microphone, and media projection that the config enables and that the app is allowed to use. With nothing left, the service stops.

The media-projection type is added only while screen sharing is actually capturing. `enableScreenSharing = true` allows that. It does not turn the type on by itself. See `screen-sharing.md`.

On Android 13 and later, `start` asks for `POST_NOTIFICATIONS` if the user has not been asked. A refusal hides the notification. The service still runs.

## `ForegroundServiceConfig`

| Field | Default | Role |
|---|---|---|
| `enableCamera` | false | Keep the camera in the background. Needs `CAMERA`. |
| `enableMicrophone` | false | Keep the microphone in the background. Needs `RECORD_AUDIO`. |
| `enableScreenSharing` | false | Allow the media-projection type once screen sharing starts. |
| `channelId` | `com.fishjam.foregroundservice.channel` | Notification channel id. Unique per app. |
| `channelName` | `Fishjam Notifications` | Channel name in system settings. |
| `notificationTitle` | `Your call is ongoing` | First row of the notification. |
| `notificationContent` | `Tap to return to the call.` | Second row. |
| `statusBarIcon` | `0` (system info icon) | Status-bar drawable. Android paints it as a white silhouette, so use a single-color image. |
| `importance` | `High` | `ForegroundServiceImportance.High` or `Low`. |
| `onlyAlertOnce` | false | Sound and vibration only the first time. |
| `contentIntent` | null | Tap action. Null opens the app's launcher activity without finishing the activities above it. |

If `startForegroundService` returns null, `FishjamForegroundService` is missing from the app manifest. The log line is `io.fishjam.android.client.FishjamForegroundService is not declared in AndroidManifest.xml`.

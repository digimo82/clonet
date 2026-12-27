# CLONET Android Gateway

The repository contains a platform-neutral Kotlin core and an Android application module.

## Kotlin core
- Strict Gateway Protocol v1 client-message encoding and server-message decoding.
- HTTPS enrollment configuration derives the one-time consume endpoint and WSS presence endpoint.
- OkHttp WebSocket transport uses the device credential only in the Authorization header.
- Lifecycle-independent reconnect supervisor with bounded exponential backoff, stale-callback fencing and deterministic scheduler tests.

## Android application
- Android 8.0 (API 26) minimum; compile/target SDK 35.
- Setup Activity accepts the HTTPS API origin, one-time owner-issued enrollment token and gateway display name.
- Enrollment calls POST /v1/device-enrollments/consume over HTTPS; redirects and automatic request retries are disabled, response caching is disabled, and token/credential values are never logged or placed in Intents.
- Android 13+ notification permission is requested before the persistent gateway service starts.
- Non-exported connected-device foreground service with persistent notification and explicit Stop action.
- Android Keystore AES-256-GCM key; bearer credential is stored only as authenticated ciphertext in private app storage.
- Credential is never passed through an Intent, URL, notification or log.
- A Start saved Gateway action restarts a previously enrolled device without consuming another one-time token.
- Service owns the reconnect supervisor and reports connection state through the foreground notification.
- App backup is disabled so encrypted preferences cannot be restored without their device-bound Keystore key.

## Current limitations
The app includes an initial setup/enrollment screen and service bootstrap, but has not yet been validated on a physical Android device or against a deployed production API. The service reports all capabilities as unavailable; runtime telephony probes and SMS/voice/data operations are not implemented. Enrollment token issuance still happens in the authenticated account/companion experience, not in this Gateway app.

Start the service from a user-visible or otherwise permitted context under Android foreground-service start rules. A gateway must be enrolled by its owner; the one-time token is short-lived and single-use.

## Verify
From this directory, run gradle test :app:assembleDebug. CI runs JVM tests and builds the Android debug APK with JDK 17 and Android SDK.

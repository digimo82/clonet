# CLONET Android Gateway

The repository contains a platform-neutral Kotlin core and an Android application module.

## Kotlin core
- Strict Gateway Protocol v1 client-message encoding and server-message decoding.
- OkHttp WebSocket transport using the device credential only in the Authorization header.
- Automatic WebSocket pong handling and a 25-second client ping interval.
- Initial capability snapshot, explicit heartbeat and capability-report methods.
- Lifecycle-independent reconnect supervisor with bounded exponential backoff, stale-callback fencing and deterministic scheduler tests.
- MockWebServer transport tests and WSS endpoint validation.

## Android application module
- Android 8.0 (API 26) minimum; compile/target SDK 35.
- Non-exported connected-device foreground service with persistent notification and explicit Stop action.
- Android Keystore AES-256-GCM key; bearer credential is stored only as authenticated ciphertext in private app storage.
- Credential is never passed through an Intent, URL, notification or log.
- GatewayServiceController.provisionAndStart(...) is the provisioning boundary for a future enrollment flow.
- Service owns the reconnect supervisor and reports connection state through the foreground notification.
- App backup is disabled so encrypted preferences cannot be restored without their device-bound Keystore key.

## Current limitations
This is a service-capable app shell, not a finished user-facing enrollment application. API enrollment exchange, UI, Android 13+ notification permission onboarding, runtime capability probes and physical-device validation remain outstanding. The service currently reports all capabilities as unavailable. No SMS, voice or data operations are exposed.

Start the service from a user-visible or otherwise permitted context under Android foreground-service start rules. A future setup Activity must request notification permission where applicable and call the provisioning boundary only after authenticated enrollment.

## Verify
From this directory, run gradle test :app:assembleDebug. CI runs JVM tests and builds the Android debug APK with JDK 17 and Android SDK.

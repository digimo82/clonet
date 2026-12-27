# CLONET Android Gateway

This module starts with a platform-neutral Kotlin core so protocol and transport behavior can be tested on the JVM before Android services and device APIs are introduced.

## Current scope

- Strict Gateway Protocol v1 client-message encoding and server-message decoding.
- OkHttp WebSocket transport using the device credential only in the Authorization header.
- Automatic WebSocket pong handling and a 25-second client ping interval.
- Initial capability snapshot after connection, plus explicit heartbeat and capability-report methods.
- Lifecycle-independent reconnect supervisor with bounded exponential backoff, stale-callback fencing and deterministic scheduler tests.
- WebSocket handshake and message tests using MockWebServer.
- WSS endpoint validation and bounded exponential reconnect-delay policy with deterministic JVM tests.

## Not implemented yet

This is not yet an Android application or a lifecycle-managed Gateway agent. Android foreground service, Android Keystore credential provider, enrollment UX and real device capability probes are subsequent steps. No SMS, voice or data operations are exposed by this module.

## Verify

From this directory, run `gradle test`. CI runs the same Gradle test task with JDK 17.

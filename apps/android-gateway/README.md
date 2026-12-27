# CLONET Android Gateway

This directory starts with a platform-neutral Kotlin core so protocol and retry behavior can be tested on the JVM before Android services and device APIs are introduced.

## Current scope

- Strict Gateway Protocol v1 client-message encoding and server-message decoding.
- WebSocket endpoint and bearer-header validation.
- Bounded exponential reconnect delay with injectable jitter for deterministic tests.

## Not implemented yet

This is not yet an Android application or a connected WebSocket agent. The Android foreground service, actual WebSocket adapter, Android Keystore credential provider, lifecycle integration and device capability probes are subsequent steps. No SMS, voice or data operations are exposed by this core.

## Verify

From this directory, run gradle test. CI runs the same Gradle test task with JDK 17.

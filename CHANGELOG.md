# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
- Add an Android Gateway setup Activity for owner-issued one-time enrollment tokens.
- Add a Start saved Gateway action so an enrolled device can reconnect after the foreground service is stopped without consuming another token.
- Add HTTPS enrollment exchange against POST /v1/device-enrollments/consume; disable redirects and automatic retries, and do not cache or log enrollment secrets.
- Derive the secure WSS presence endpoint from the HTTPS API origin and validate local-only plaintext development endpoints.
- Add JVM tests for enrollment endpoint derivation and rejection of insecure or ambiguous API origins.
- Request Android 13+ notification permission before starting the persistent Gateway foreground service.
- Add an Android application module with a non-exported connected-device foreground service and persistent connection notification.
- Add Android Keystore-backed AES-256-GCM credential storage; device bearer credentials are not passed in Intents, URLs, notifications or logs.
- Add a provisioning boundary that validates secure endpoint configuration, persists the endpoint, stores the credential and starts the Gateway foreground service.
- Add a Stop action to the Gateway notification and disable Android app backup for device-bound credentials.
- Add a lifecycle-independent Gateway reconnect supervisor with bounded exponential backoff, state transitions, stale-callback fencing and deterministic scheduler tests.
- Add an injectable scheduler and transport boundary so reconnect behavior can be tested without Android runtime or real time delays.
- Add an OkHttp WebSocket transport adapter for Gateway Protocol v1 with bearer-header authentication, automatic pong handling, initial capability reporting, and explicit heartbeat/report methods.
- Add MockWebServer integration tests for WebSocket handshake authentication, initial report and heartbeat delivery.
- Start a Kotlin Gateway core with strict Gateway Protocol v1 serialization and decoding.
- Validate secure WebSocket endpoint configuration and keep device credentials exclusively in the Authorization header.
- Add bounded exponential reconnect backoff with injectable jitter and deterministic JVM tests.
- Add a dedicated JDK 17 / Gradle CI job for the Kotlin core and Android application build.
- Publish Gateway WebSocket v1 protocol documentation and JSON Schema for heartbeat and capability availability messages.
- Add authenticated device-bearer WebSocket presence channel with heartbeat and capability availability reporting.
- Persist gateway online/offline state and capability snapshots; fence stale sessions so an old disconnect cannot mark a newer connection offline.
- Add migration 0004 for gateway presence and validated capability report state.
- Add OIDC-protected owner routes to create, list and activate/disable SIM/eSIM line inventory.
- Add owner-authenticated creation and listing of line-scoped capability grants; keep line grants separate from gateway-wide authorization.
- Add PostgreSQL SIM/eSIM line inventory with opaque UUIDs, gateway ownership constraints and active/disabled lifecycle.
- Add line-level capability authorization and owner-facing line inventory routes.
- Add an explicit PostgreSQL migration CLI with transactional migrations, advisory locking and an idempotent migration ledger.
- Add PostgreSQL-backed, owner-authorized gateway sharing grants for independent SMS, voice and data capabilities.
- Initial product specification, architecture, roadmap, security baseline, Go API skeleton and device identity core.

### Notes
- The Android application includes an initial setup/enrollment screen and service bootstrap; physical-device and deployed-API validation remain outstanding.
- Android app backup is disabled because the credential encryption key is device-bound.
- Gateway service currently reports all capabilities as unavailable. SMS, voice and data command handlers are not implemented.
- PostgreSQL schema migrations are applied explicitly with go run ./cmd/migrate; API startup does not run SQL migrations.
- Gateway presence and capability reporting are informational only and do not grant access.
- Line inventory and owner-facing routes are implemented. Companion command-path enforcement remains outstanding.
- SMS, voice, data tunnelling and eSIM provisioning are not implemented.

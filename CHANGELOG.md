# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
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
- Add PostgreSQL SIM/eSIM line inventory with opaque UUIDs, gateway ownership constraints, active/disabled lifecycle and owner-scoped repository operations.
- Add line-level capability authorization that combines gateway-wide grants with line state and fails closed for disabled lines.
- Add PostgreSQL integration coverage for line creation, listing, cross-owner isolation, capability checks and disable behavior.
- Add migration 0003 for line inventory and optional line-scoped grant relation.
- Add an explicit PostgreSQL migration CLI with ordered up-migrations, transactional application, advisory locking and an idempotent migration ledger.
- Add PostgreSQL integration coverage for migration ordering and repeat-run idempotency.
- Add PostgreSQL-backed, owner-authorized gateway sharing grants with independent SMS, voice and data capabilities.
- Initial product specification, architecture, roadmap, security baseline, Go API skeleton and device identity core.

### Notes
- The Android application module is an early service-capable shell; enrollment UI, runtime capability probes and physical-device validation are not implemented.
- Android app backup is disabled because the credential encryption key is device-bound.
- PostgreSQL schema migrations are applied explicitly with go run ./cmd/migrate; API startup does not run SQL migrations.
- Gateway WebSocket presence and capability reporting are implemented; reported availability is informational only and does not grant access.
- Line inventory and owner-facing routes are implemented. Companion command-path enforcement remains outstanding.
- SMS, voice, data tunnelling and eSIM provisioning are not implemented.

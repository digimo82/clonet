# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
- Add an OkHttp WebSocket transport adapter for Gateway Protocol v1 with bearer-header authentication, automatic pong handling, initial capability reporting, and explicit heartbeat/report methods.
- Add MockWebServer integration tests for WebSocket handshake authentication, initial capability snapshot and heartbeat delivery.
- Start a platform-neutral Kotlin Android Gateway core with strict Gateway Protocol v1 serialization and decoding.
- Validate secure WebSocket endpoint configuration and keep device credentials exclusively in the Authorization header.
- Add bounded exponential reconnect backoff with injectable jitter and deterministic JVM tests.
- Add a dedicated JDK 17 / Gradle CI job for Android Gateway core tests.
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
- Add PostgreSQL-backed, owner-authorized gateway sharing grants with independent SMS, voice and data capabilities, listing and revocation.
- Add owner-only HTTP endpoints to create, list and revoke per-gateway access grants.
- Add OIDC-protected owner routes to issue single-use gateway enrollment tokens and list, inspect and revoke owned devices.
- Add public token-consumption endpoint that returns the gateway credential once with Cache-Control: no-store.
- Add separate device-bearer authentication and an authenticated gateway heartbeat endpoint.
- Wire PostgreSQL device persistence into API startup when the complete database/OIDC configuration is present.
- Add PostgreSQL-backed gateway device repository with hashed enrollment tokens and credentials.
- Consume enrollment tokens and create devices in one transaction, preventing replay and concurrent double enrollment.
- Add persistent device authentication, credential rotation, owner-scoped lookup and revocation.
- Add PostgreSQL integration coverage for enrollment expiry, replay, concurrent enrollment, credential rotation and cross-account isolation.
- Run Go integration tests against a disposable PostgreSQL 16 service in GitHub Actions.
- Wire OIDC access-token verification and PostgreSQL account resolution into API startup when database and issuer settings are configured.
- Add protected GET /v1/me endpoint returning the authenticated internal account UUID.
- Require complete database/OIDC settings in production; reject partial authentication configuration.
- Confirm open account registration: verified first OIDC login provisions a CLONET account; gateway and line access remain separately owner-authorized and capability-scoped.
- Initial product specification, architecture, roadmap, security baseline, Go API skeleton and device identity core.

### Notes
- The Android Gateway module is currently a JVM-testable Kotlin core with an OkHttp WebSocket transport adapter, not yet a running Android app or lifecycle-managed agent. Foreground service, reconnect supervisor, Android Keystore integration, enrollment UX and real device capability probes remain outstanding.
- PostgreSQL schema migrations are applied explicitly with go run ./cmd/migrate; API startup does not run SQL migrations.
- Gateway WebSocket presence and capability reporting are implemented; reported availability is informational and does not grant access.
- Line inventory and owner-facing routes are implemented. Line-scoped grant creation/listing is implemented; revocation is available through the owner-scoped grant endpoint. Companion command-path enforcement remains outstanding.
- Enrollment/device and gateway-sharing routes are wired; broader endpoint security tests, request rate limiting and abuse monitoring remain outstanding.
- Gateway-wide grants can authorize active lines; line-scoped grants authorize only the selected active line. A line-scoped grant does not grant gateway-wide access.
- SMS, voice, data tunnelling and eSIM provisioning are not implemented.

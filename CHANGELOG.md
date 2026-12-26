# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
- Initial product specification and MVP scope.
- Proposed technical architecture and service boundaries.
- Phased implementation roadmap and security baseline.
- Monorepo directory layout and GitHub Actions checks.
- Initial Go API service with configuration, health/metadata endpoints, graceful shutdown and unit tests.
- Device registry domain core with hashed single-use enrollment tokens, short expiry, generated device credentials, credential rotation and account-scoped revocation.
- Unit tests for enrollment replay/expiry, invalid input, credential rotation and cross-account access.
- ADR 0001 documenting enrollment security decisions and the in-memory persistence boundary.

### Notes
- Device registry is currently in-memory and is not production durable.
- Authenticated account sessions, PostgreSQL persistence, WebSocket presence, SMS, voice, data tunnelling and eSIM provisioning are not implemented yet.

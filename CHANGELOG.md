# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
- Confirmed open account registration: verified first OIDC login provisions a CLONET account; gateway and line access remain separately owner-authorized and capability-scoped.
- Initial product specification and MVP scope.
- Proposed technical architecture and service boundaries.
- Phased implementation roadmap and security baseline.
- Monorepo directory layout and GitHub Actions checks.
- Initial Go API service with configuration, health/metadata endpoints, graceful shutdown and unit tests.
- Device registry domain core with hashed single-use enrollment tokens, short expiry, generated device credentials, credential rotation and account-scoped revocation.
- Unit tests for enrollment replay/expiry, invalid input, credential rotation, cross-account access and concurrent enrollment attempts.
- ADR 0001 documenting enrollment security decisions and the in-memory persistence boundary.
- ADR 0002 selecting OIDC (Keycloak as self-hosted reference provider) and PostgreSQL as the durable account/device source of truth.
- Initial PostgreSQL schema migration for accounts, OIDC identity links, devices and single-use enrollment records.
- OIDC access-token verifier, fail-closed bearer middleware and PostgreSQL external-identity-to-account resolver with unit tests.

### Notes
- Device registry is currently in-memory and is not production durable.
- PostgreSQL schema and account resolver exist, but device enrollment is not yet backed by PostgreSQL and migrations are not automatically applied.
- OIDC middleware is tested but is not yet wired into public API routes or startup configuration.
- Authenticated WebSocket presence, SMS, voice, data tunnelling and eSIM provisioning are not implemented yet.
